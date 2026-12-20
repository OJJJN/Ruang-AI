package main

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

var words = regexp.MustCompile(`[\p{L}\p{N}]+`)
var langPattern = regexp.MustCompile("^[a-z][a-z]([a-z])?$")

func language(locale string) string {
	l := strings.ToLower(strings.Split(locale, "-")[0])
	if l == "in" {
		return "id"
	}
	if !langPattern.MatchString(l) {
		return "en"
	}
	return l
}

var searchStop = map[string]bool{"who": true, "what": true, "when": true, "where": true, "why": true, "how": true, "is": true, "are": true, "the": true, "a": true, "an": true, "about": true, "tell": true, "me": true, "please": true, "siapa": true, "apa": true, "kapan": true, "dimana": true, "mengapa": true, "bagaimana": true, "adalah": true, "tentang": true, "tolong": true, "cari": true, "carikan": true, "info": true, "informasi": true, "agent": true}

func searchCore(q string) string {
	q = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(q), "/agent"))
	low := strings.ToLower(q)
	for _, p := range []string{"who is ", "who's ", "what is ", "tell me about ", "siapa itu ", "siapa ", "apa itu ", "cari info tentang ", "carikan info tentang ", "info tentang "} {
		if strings.HasPrefix(low, p) {
			q = strings.TrimSpace(q[len(p):])
			break
		}
	}
	return strings.Trim(strings.TrimSpace(q), "?.! ")
}
func queryTokens(q string) []string {
	seen := map[string]bool{}
	var out []string
	for _, k := range words.FindAllString(strings.ToLower(searchCore(q)), -1) {
		if len(k) > 1 && !searchStop[k] && !seen[k] {
			seen[k] = true
			out = append(out, k)
		}
	}
	return out
}
func personIntent(q string) bool {
	low := strings.ToLower(q)
	return strings.HasPrefix(low, "who is") || strings.HasPrefix(low, "who's") || strings.HasPrefix(low, "siapa") || strings.Contains(low, " profile") || strings.Contains(low, " profil")
}
func queryVariants(q string) []string {
	core := searchCore(q)
	if core == "" {
		return []string{q}
	}
	var out []string
	seen := map[string]bool{}
	add := func(v string) {
		if v != "" && !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	if len(queryTokens(core)) >= 2 {
		add("\"" + core + "\"")
	}
	add(core)
	if personIntent(q) {
		add("\"" + core + "\" profile")
		add(core + " LinkedIn GitHub portfolio")
	}
	return out
}
func academicIntent(q string) bool {
	return regexp.MustCompile(`(?i)\b(paper|papers|journal|jurnal|doi|arxiv|preprint|publication|publikasi|research paper|artikel ilmiah|tesis|thesis)\b`).MatchString(q)
}
func rankSources(q string, rows []Source) []Source {
	type hit struct {
		s     Source
		score int
		host  string
	}
	var hits []hit
	tokens := map[string]bool{}
	for _, k := range queryTokens(q) {
		tokens[k] = true
	}
	seen := map[string]bool{}
	for _, s := range rows {
		u, e := url.Parse(s.Link)
		if e != nil || u.Hostname() == "" || u.User != nil || (u.Scheme != "https" && u.Scheme != "http") || s.Title == "" {
			continue
		}
		u.Fragment = ""
		u.Host = strings.ToLower(u.Host)
		params := u.Query()
		for k := range params {
			if strings.HasPrefix(k, "utm_") || k == "fbclid" || k == "gclid" {
				params.Del(k)
			}
		}
		u.RawQuery = params.Encode()
		s.Link = u.String()
		id := strings.TrimSuffix(s.Link, "/")
		if u.Hostname() == "arxiv.org" && (strings.HasPrefix(u.Path, "/pdf/") || strings.HasPrefix(u.Path, "/abs/")) {
			id = "arxiv:" + strings.TrimSuffix(u.Path[5:], ".pdf")
		}
		if seen[id] {
			continue
		}
		seen[id] = true
		score := 0
		title := strings.Join(words.FindAllString(strings.ToLower(s.Title), -1), " ")
		phrase := strings.Join(queryTokens(q), " ")
		if phrase != "" && strings.Contains(title, phrase) {
			score += 8
			if title == phrase {
				score += 10
			}
			if u.Hostname() == "arxiv.org" || u.Hostname() == "doi.org" || strings.HasPrefix(u.Hostname(), "docs.") {
				score += 14
			}
		}
		for i, str := range []string{s.Snippet, s.Title} {
			counted := map[string]bool{}
			for _, k := range words.FindAllString(strings.ToLower(str), -1) {
				if tokens[k] && !counted[k] {
					score += 1 + 2*i
					counted[k] = true
				}
			}
		}
		// Relevance gate: a source must actually cover the query, not just
		// share one common word (e.g. a surname). Irrelevant hits are dropped
		// instead of being handed to the model as "evidence".
		covered := map[string]bool{}
		for _, k := range words.FindAllString(strings.ToLower(s.Title+" "+s.Snippet), -1) {
			if tokens[k] {
				covered[k] = true
			}
		}
		need := len(tokens)
		if need > 2 {
			need = (len(tokens)*3 + 4) / 5
		}
		if need > 4 {
			need = 4
		}
		if len(tokens) > 0 && len(covered) < need {
			continue
		}
		if phrase != "" && strings.Contains(strings.ToLower(s.Title+" "+s.Snippet), phrase) {
			score += 6
		}
		hits = append(hits, hit{s, score, strings.TrimPrefix(u.Hostname(), "www.")})
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].score > hits[j].score })
	var out []Source
	domains := map[string]int{}
	for _, h := range hits {
		if domains[h.host] >= 2 && h.host != "doi.org" && h.host != "arxiv.org" {
			continue
		}
		domains[h.host]++
		out = append(out, h.s)
		if len(out) == 5 {
			break
		}
	}
	return out
}
func paperSources(ctx context.Context, q string) []Source {
	var data struct {
		Message struct {
			Items []struct {
				Title                    []string
				DOI, Publisher, Abstract string
				Published                struct {
					Dates [][]int `json:"date-parts"`
				}
			}
		}
	}
	var rows []Source
	if fetch(ctx, "https://api.crossref.org/works?rows=8&query.bibliographic="+url.QueryEscape(q), nil, map[string]string{"User-Agent": "RuangAI/0.3 (bibliography)"}, &data) != nil {
		return nil
	}
	for _, p := range data.Message.Items {
		if !strings.HasPrefix(p.DOI, "10.") || !strings.Contains(p.DOI, "/") {
			continue
		}
		year := ""
		if len(p.Published.Dates) > 0 && len(p.Published.Dates[0]) > 0 {
			year = fmt.Sprint(p.Published.Dates[0][0])
		}
		u := url.URL{Scheme: "https", Host: "doi.org", Path: "/" + p.DOI}
		rows = append(rows, Source{cleanText(strings.Join(p.Title, " ")), u.String(), cleanText(p.Publisher + " " + year + " " + p.Abstract)})
	}
	return rows
}
func research(ctx context.Context, q, locale, mode string) []Source {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	rs := []rune(q)
	q = string(rs[:min(200, len(rs))])
	lang := language(locale)
	if mode == "arxiv" {
		return rankSources(q, preprints(ctx, q))
	}
	if mode == "papers" {
		return rankSources(q, paperSources(ctx, q))
	}
	if mode != "grounded-citations" {
		return enrichSources(ctx, q, rankSources(q, webSources(ctx, q, lang, false)))
	}
	// Crossref only for academic intent; a person/general question must not
	// be answered from unrelated papers.
	rows := webSources(ctx, q, lang, true)
	if academicIntent(q) {
		ch := make(chan []Source, 1)
		go func() { ch <- paperSources(ctx, q) }()
		select {
		case papers := <-ch:
			rows = append(rows, papers...)
		case <-ctx.Done():
		}
	}
	return enrichSources(ctx, q, rankSources(q, rows))
}
func search(ctx context.Context, q string) []Source { return research(ctx, q, "id", "") }

var preprintLock sync.Mutex
var lastPreprint time.Time
var preprintID = regexp.MustCompile(`^https?://arxiv\.org/abs/([A-Za-z0-9./_-]+)$`)

func preprints(ctx context.Context, q string) []Source {
	preprintLock.Lock()
	defer preprintLock.Unlock()
	if gap := 3*time.Second - time.Since(lastPreprint); gap > 0 {
		select {
		case <-time.After(gap):
		case <-ctx.Done():
			return nil
		}
	}
	lastPreprint = time.Now()
	link := "https://export.arxiv.org/api/query?search_query=" + url.QueryEscape(arxivQuery(q)) + "&start=0&max_results=8"
	r, e := request(ctx, link, nil, map[string]string{"User-Agent": "RuangAI/0.3 (local research)"})
	if e != nil {
		return nil
	}
	defer r.Body.Close()
	var feed struct {
		Entries []struct {
			ID      string `xml:"id"`
			Title   string `xml:"title"`
			Summary string `xml:"summary"`
			Date    string `xml:"published"`
		} `xml:"entry"`
	}
	if xml.NewDecoder(io.LimitReader(r.Body, 1500000)).Decode(&feed) != nil {
		return nil
	}
	var out []Source
	for _, v := range feed.Entries {
		id := preprintID.FindStringSubmatch(v.ID)
		if len(id) == 2 && !strings.Contains(id[1], "..") {
			out = append(out, Source{cleanText(v.Title), "https://arxiv.org/abs/" + id[1], cleanText("Preprint " + v.Date + " " + v.Summary)})
		}
	}
	return out
}

func arxivQuery(q string) string {
	fields := words.FindAllString(strings.ToLower(q), -1)
	if len(fields) == 0 {
		return "all:" + q
	}
	qs := []string{}
	if len(fields) > 1 {
		qs = append(qs, `ti:"`+strings.Join(fields, " ")+`"`)
	}
	var and []string
	for _, w := range fields[:min(len(fields), 8)] {
		and = append(and, "all:"+w)
	}
	return strings.Join(append(qs, "("+strings.Join(and, " AND ")+")"), " OR ")
}
