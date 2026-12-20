package main

// Web search used to ground chat answers.

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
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
	for _, x := range duckResultPattern.FindAllStringSubmatch(string(get("https://html.duckduckgo.com/html/?q="+url.QueryEscape(q))), 12) {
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
	if len(rankSources(q, out)) == 0 || supplement {
		var v struct {
			Query struct {
				Search []struct {
					Title, Snippet string
					Pageid         int
				}
			}
		}
		json.Unmarshal(get("https://"+lang+".wikipedia.org/w/api.php?action=query&list=search&format=json&srlimit=4&srsearch="+url.QueryEscape(q)), &v)
		for _, x := range v.Query.Search {
			out = append(out, Source{x.Title, fmt.Sprintf("https://"+lang+".wikipedia.org/?curid=%d", x.Pageid), cleanText(x.Snippet)})
		}
	}
	return out
}
