package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

type modelFile struct {
	Name        string
	Size        int64
	RemoteModel string `json:"remote_model"`
}

var allowed = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,90}(:[a-zA-Z0-9._-]{1,100})?$`)

func validLocal(m modelFile) bool {
	return m.Size > 0 && m.RemoteModel == "" && !strings.Contains(strings.ToLower(m.Name), "cloud") && !strings.Contains(strings.ToLower(m.Name), "mlx")
}
func isLocal(m string, a State) bool {
	for _, v := range a.Local {
		if v.Name == m && validLocal(v) {
			return true
		}
	}
	return false
}
func activeTag(a State) string {
	if a.Loaded == 5 {
		return a.Extra
	}
	if a.Loaded >= 0 {
		return tags[a.Loaded]
	}
	return ""
}
func catalogPage(ctx context.Context, name, q string) ([]map[string]string, error) {
	u := "https://ollama.com/search?o=newest"
	if q != "" {
		u = "https://ollama.com/search?q=" + url.QueryEscape(q)
	}
	if name != "" {
		if !allowed.MatchString(name) || strings.Contains(name, ":") {
			return nil, errors.New("Nama model tidak valid.")
		}
		u = "https://ollama.com/library/" + name + "/tags"
	}
	res, e := request(ctx, u, nil, nil)
	if e != nil {
		return nil, e
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(res.Body, 6000000))
	re := regexp.MustCompile(`(?s)<a href="/library/([a-zA-Z0-9.::_-]+)"[^>]*>(.*?)</a>`)
	size := regexp.MustCompile(`[0-9.]+[GM]B(?: - [0-9.]+[GM]B)?`)
	seen := map[string]bool{}
	out := []map[string]string{}
	for _, m := range re.FindAllStringSubmatch(string(b), -1) {
		tag := m[1]
		if !allowed.MatchString(tag) || seen[tag] || strings.Contains(tag, "mlx") || strings.Contains(tag, "cloud") || strings.Contains(tag, ":") != (name != "") {
			continue
		}
		st := size.FindString(cleanText(m[2]))
		if name != "" && (!strings.HasPrefix(tag, name+":") || st == "") {
			continue
		}
		seen[tag] = true
		out = append(out, map[string]string{"name": tag, "size": st})
	}
	return out, nil
}
func modelsAPI(w http.ResponseWriter, r *http.Request) {
	var v struct{ Name, Query string }
	json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&v)
	switch r.URL.Path {
	case "/catalog":
		list, e := catalogPage(r.Context(), v.Name, v.Query)
		if e != nil {
			http.Error(w, e.Error(), 502)
			return
		}
		json.NewEncoder(w).Encode(list)
	case "/local":
		if snapshot().Engine {
			refresh()
		}
		json.NewEncoder(w).Encode(snapshot().Local)
	case "/download":
		if !allowed.MatchString(v.Name) || !validLocal(modelFile{Name: v.Name, Size: 1}) {
			http.Error(w, "Gunakan nama model lokal dari pustaka Ollama.", 400)
			return
		}
		mu.Lock()
		if s.Installing || !s.Engine || s.Busy {
			mu.Unlock()
			http.Error(w, "Tunggu sampai mesin siap dan unduhan lain selesai.", 409)
			return
		}
		s.Installing = true
		s.Percent = 0
		s.Downloading = v.Name
		s.Stage = "Menyiapkan unduhan"
		mu.Unlock()
		go func() {
			err := pullName(v.Name)
			refresh()
			mu.Lock()
			defer mu.Unlock()
			s.Installing = false
			s.Downloading = ""
			s.Stage = "Unduhan selesai"
			if err != nil {
				s.Stage = "Unduhan gagal. " + err.Error()
			}
		}()
	}
}
func choose(in Input, q string, a State) (int, string, string) {
	n, why := route(in.Mode, q, a)
	selected := in.Model
	if in.Mode == "auto" {
		tier := 0
		if n == 3 {
			tier = 2
		} else if complexTask.MatchString(q) || len(q) > 350 || in.Evidence != "" || regexp.MustCompile("(?i)kode|coding|python|sql|fungsi|buatkan|rangkum|ringkas|typescript|javascript|api |program").MatchString(q) {
			tier = 1
		}
		selected = in.Mapping[tier]
		why = []string{"Cepat", "Sedang", "Mendalam"}[tier] + " · " + why
		if selected != "" {
			for _, v := range a.Local {
				if v.Name == selected {
					if a.Total == 0 && v.Size > 4200000000 || a.Total > 0 && (v.Size > int64(a.Total-950)*1048576 || a.Loaded < 0 && v.Size > int64(a.Free-750)*1048576) || a.RAM >= 85 || a.GPU >= 80 {
						selected = tags[0]
						why = "Hemat memori · beban PC tinggi"
					}
					break
				}
			}
		}
	}
	if selected != "" {
		for i, t := range tags {
			if strings.EqualFold(selected, t) && a.Ready[i] {
				return i, t, why
			}
		}
		if isLocal(selected, a) {
			return 5, selected, why
		}
		if in.Mode != "auto" {
			return -1, "", "Model belum tersedia. Buka Model lokal."
		}
	}
	if !a.Ready[n] {
		for _, i := range []int{0, 1, 4, 3} {
			if a.Ready[i] && in.Mode == "auto" {
				return i, tags[i], "Model cadangan"
			}
		}
		return -1, "", "Model belum siap. Buka Model AI."
	}
	return n, tags[n], why
}
func modelSync() {
	for root.Err() == nil {
		time.Sleep(30 * time.Second)
		a := snapshot()
		if a.Engine && !a.Installing && !a.Busy {
			refresh()
		}
	}
}
