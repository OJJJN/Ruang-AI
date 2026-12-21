package main

// Web search used to ground chat answers.

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
)

type Source struct{ Title, Link, Snippet string }

var duckURL = regexp.MustCompile(`(?i)\bhref=["']([^"']+)["']`)
var duckResultPattern = regexp.MustCompile(`(?is)(<a[^>]*class=["']result__a["'][^>]*>)(.*?)</a>.*?class=["']result__snippet["'][^>]*>(.*?)</(?:a|div)>`)
var htmlTagPattern = regexp.MustCompile("<[^>]*>")

func cleanText(x string) string {
	v := []rune(strings.Join(strings.Fields(html.UnescapeString(htmlTagPattern.ReplaceAllString(x, ""))), " "))
	return string(v[:min(len(v), 420)])
}
func webSources(ctx context.Context, q, lang string, supplement bool) []Source {
	ctx, c := context.WithTimeout(ctx, 14*time.Second)
	defer c()
	v := []rune(q)
	q = string(v[:min(200, len(v))])
	get := func(link string) []byte {
		req, _ := http.NewRequestWithContext(ctx, "GET", link, nil)
		req.Header.Set("Accept-Language", lang)
		req.Header.Set("User-Agent", "RuangAI/1.0 (local desktop research)")
		res, e := http.DefaultClient.Do(req)
		if e != nil {
			return nil
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(io.LimitReader(res.Body, 1500000))
		return b
	}
	var out []Source
	for _, variant := range queryVariants(q) {
		for _, x := range duckResultPattern.FindAllStringSubmatch(string(get("https://html.duckduckgo.com/html/?q="+url.QueryEscape(variant))), 12) {
			link := duckURL.FindStringSubmatch(x[1])
			if len(link) < 2 {
				continue
			}
			u, e := url.Parse(html.UnescapeString(link[1]))
			if e != nil {
				continue
			}
			if u.Scheme == "" && u.Host != "" {
				u.Scheme = "https"
			}
			if t := u.Query().Get("uddg"); t != "" {
				u, e = url.Parse(t)
			}
			if e == nil && (u.Scheme == "https" || u.Scheme == "http") {
				out = append(out, Source{cleanText(x[2]), u.String(), cleanText(x[3])})
			}
		}
		if len(rankSources(q, out)) >= 3 {
			break
		}
	}
	// Wikipedia is a supplement only when web results are not already
	// relevant, and its fuzzy matches still have to pass the relevance gate.
	if len(rankSources(q, out)) < 3 {
		var v struct {
			Query struct {
				Search []struct {
					Title, Snippet string
					Pageid         int
				}
			}
		}
		json.Unmarshal(get("https://"+lang+".wikipedia.org/w/api.php?action=query&list=search&format=json&srlimit=4&srsearch="+url.QueryEscape(searchCore(q))), &v)
		for _, x := range v.Query.Search {
			out = append(out, Source{x.Title, fmt.Sprintf("https://"+lang+".wikipedia.org/?curid=%d", x.Pageid), cleanText(x.Snippet)})
		}
	}
	return out
}

var scriptPattern = regexp.MustCompile(`(?is)<(script|style|noscript|svg)[^>]*>.*?</(script|style|noscript|svg)>`)

func publicHost(ctx context.Context, host string) bool {
	if host == "" || host == "localhost" || strings.HasSuffix(host, ".local") {
		return false
	}
	ips, e := net.DefaultResolver.LookupIPAddr(ctx, host)
	if e != nil || len(ips) == 0 {
		return false
	}
	for _, ip := range ips {
		if ip.IP.IsLoopback() || ip.IP.IsPrivate() || ip.IP.IsLinkLocalUnicast() || ip.IP.IsUnspecified() {
			return false
		}
	}
	return true
}

// enrichSources fetches the top relevant pages (Hermes-style web_extract)
// and replaces thin snippets with text around the query terms.
func enrichSources(ctx context.Context, q string, rows []Source) []Source {
	tokens := queryTokens(q)
	if len(rows) == 0 || len(tokens) == 0 {
		return rows
	}
	client := &http.Client{Timeout: 6 * time.Second, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) >= 3 || !publicHost(r.Context(), r.URL.Hostname()) {
			return fmt.Errorf("blocked redirect")
		}
		return nil
	}}
	var wg sync.WaitGroup
	for i := range rows {
		if i >= 3 {
			break
		}
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			u, e := url.Parse(rows[i].Link)
			if e != nil || !publicHost(ctx, u.Hostname()) {
				return
			}
			req, _ := http.NewRequestWithContext(ctx, "GET", rows[i].Link, nil)
			req.Header.Set("User-Agent", "RuangAI/1.0 (local desktop research)")
			res, e := client.Do(req)
			if e != nil {
				return
			}
			defer res.Body.Close()
			if res.StatusCode != 200 || !strings.Contains(res.Header.Get("Content-Type"), "text/html") {
				return
			}
			b, _ := io.ReadAll(io.LimitReader(res.Body, 900000))
			full := strings.Join(strings.Fields(html.UnescapeString(htmlTagPattern.ReplaceAllString(scriptPattern.ReplaceAllString(string(b), " "), " "))), " ")
			if best := excerpt(full, tokens); best != "" {
				rows[i].Snippet = best
			}
		}(i)
	}
	wg.Wait()
	return rows
}

func excerpt(text string, tokens []string) string {
	runes := []rune(text)
	best := ""
	score := 0
	for i := 0; i < len(runes); i += 280 {
		part := string(runes[i:min(i+420, len(runes))])
		low := strings.ToLower(part)
		hits := 0
		for _, t := range tokens {
			if strings.Contains(low, t) {
				hits++
			}
		}
		if hits > score {
			score = hits
			best = part
		}
	}
	return best
}
