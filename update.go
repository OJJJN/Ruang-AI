package main

// In-app update from GitHub releases. Downloads are checksum-verified
// before the installer is launched; chats, documents and Ollama models
// live outside the install folder and are untouched.

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const appVersion = "0.4.0-beta.3"
const updateRepo = "OJJJN/Ruang-AI"

var updateAPI = "https://api.github.com/repos/" + updateRepo + "/releases?per_page=10"

type updateInfo struct {
	Current   string `json:"current"`
	Latest    string `json:"latest"`
	Available bool   `json:"available"`
	Notes     string `json:"notes,omitempty"`
	URL       string `json:"url,omitempty"`
	zipURL    string
	shaURL    string
	zipName   string
}

func parseVersion(v string) []int {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	var out []int
	for _, part := range strings.FieldsFunc(v, func(r rune) bool { return r == '.' || r == '-' }) {
		n := 0
		for _, c := range part {
			if c >= '0' && c <= '9' {
				n = n*10 + int(c-'0')
			} else {
				break
			}
		}
		out = append(out, n)
	}
	return out
}
func newerVersion(a, b string) bool { // is a newer than b?
	x, y := parseVersion(a), parseVersion(b)
	for i := 0; i < max(len(x), len(y)); i++ {
		var xi, yi int
		if i < len(x) {
			xi = x[i]
		}
		if i < len(y) {
			yi = y[i]
		}
		if xi != yi {
			return xi > yi
		}
	}
	return false
}

func checkUpdate(ctx context.Context) (updateInfo, error) {
	info := updateInfo{Current: appVersion, Latest: appVersion}
	ctx, c := context.WithTimeout(ctx, 15*time.Second)
	defer c()
	req, _ := http.NewRequestWithContext(ctx, "GET", updateAPI, nil)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "RuangAI/"+appVersion)
	res, e := http.DefaultClient.Do(req)
	if e != nil {
		return info, errors.New("Could not check for updates. Check your connection.")
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return info, fmt.Errorf("Update check failed (GitHub %d).", res.StatusCode)
	}
	var releases []struct {
		TagName string `json:"tag_name"`
		Body    string `json:"body"`
		HTMLURL string `json:"html_url"`
		Draft   bool   `json:"draft"`
		Assets  []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if json.NewDecoder(io.LimitReader(res.Body, 2<<20)).Decode(&releases) != nil {
		return info, errors.New("Update check returned unreadable data.")
	}
	for _, r := range releases {
		if r.Draft || !newerVersion(r.TagName, info.Latest) {
			continue
		}
		var zipURL, shaURL, zipName string
		for _, a := range r.Assets {
			if strings.HasPrefix(a.Name, "RuangAI-Windows-") && strings.HasSuffix(a.Name, ".zip") {
				zipURL, zipName = a.URL, a.Name
			}
			if strings.HasSuffix(a.Name, ".zip.sha256") {
				shaURL = a.URL
			}
		}
		if zipURL == "" || shaURL == "" {
			continue
		}
		info.Latest = strings.TrimPrefix(r.TagName, "v")
		info.Available = true
		info.Notes = clipAgent(strings.TrimSpace(r.Body), 600)
		info.URL = r.HTMLURL
		info.zipURL, info.shaURL, info.zipName = zipURL, shaURL, zipName
	}
	return info, nil
}

func download(ctx context.Context, url string, limit int64) ([]byte, error) {
	req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
	req.Header.Set("User-Agent", "RuangAI/"+appVersion)
	res, e := http.DefaultClient.Do(req)
	if e != nil {
		return nil, e
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("download failed (%d)", res.StatusCode)
	}
	return io.ReadAll(io.LimitReader(res.Body, limit))
}

// verifyAndExtract checks the ZIP checksum, then the installer checksum
// inside it, and returns the installer path in a temp folder.
func verifyAndExtract(data, sha []byte) (string, error) {
	return extractUpdate(bytes.NewReader(data), int64(len(data)), sha)
}

const maxPackage int64 = 1024 << 20

func extractUpdate(file io.ReaderAt, size int64, sha []byte) (string, error) {
	want := strings.Fields(string(sha))
	h := sha256.New()
	if _, err := io.Copy(h, io.NewSectionReader(file, 0, size)); err != nil {
		return "", err
	}
	if len(want) == 0 || !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), want[0]) {
		return "", errors.New("Update checksum mismatch")
	}
	z, e := zip.NewReader(file, size)
	if e != nil {
		return "", e
	}
	var setup *zip.File
	var hashes []string
	for _, f := range z.File {
		if !filepath.IsLocal(f.Name) || strings.ContainsAny(f.Name, "/\\:") {
			return "", errors.New("Unsafe path")
		}
		if strings.HasPrefix(f.Name, "RuangAI-Setup-") && strings.HasSuffix(f.Name, ".exe") {
			if setup != nil || f.UncompressedSize64 > uint64(maxPackage) {
				return "", errors.New("Invalid installer")
			}
			setup = f
		}
		if f.Name == "SHA256.txt" {
			r, err := f.Open()
			if err != nil {
				return "", err
			}
			data, err := io.ReadAll(io.LimitReader(r, 4096))
			r.Close()
			if err != nil {
				return "", err
			}
			hashes = strings.Fields(string(data))
		}
	}
	if setup == nil || len(hashes) == 0 {
		return "", errors.New("Incomplete package")
	}
	if e = checkSpace(diskAt(os.TempDir()), int64(setup.UncompressedSize64)+(128<<20)); e != nil {
		return "", e
	}
	dir, e := os.MkdirTemp("", "ruang-ai-update-")
	if e != nil {
		return "", e
	}
	path := filepath.Join(dir, setup.Name)
	good := false
	defer func() {
		if !good {
			os.RemoveAll(dir)
		}
	}()
	src, e := setup.Open()
	if e != nil {
		return "", e
	}
	defer src.Close()
	dst, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0755)
	if e != nil {
		return "", e
	}
	h.Reset()
	_, e = io.Copy(io.MultiWriter(dst, h), src)
	closeErr := dst.Close()
	if e != nil {
		return "", e
	}
	if closeErr != nil {
		return "", closeErr
	}
	if !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), hashes[0]) {
		return "", errors.New("Installer checksum mismatch")
	}
	good = true
	return path, nil
}
func fetchUpdate(ctx context.Context, url string, sha []byte) (string, error) {
	req, e := http.NewRequestWithContext(ctx, "GET", url, nil)
	if e != nil {
		return "", e
	}
	res, e := http.DefaultClient.Do(req)
	if e != nil {
		return "", e
	}
	defer res.Body.Close()
	if res.StatusCode != 200 || res.ContentLength > maxPackage {
		return "", errors.New("Update download failed")
	}
	n := res.ContentLength
	if n < 0 {
		n = maxPackage
	}
	if e = checkSpace(diskAt(os.TempDir()), n*2+(128<<20)); e != nil {
		return "", e
	}
	f, e := os.CreateTemp("", "ruang-release-*.zip")
	if e != nil {
		return "", e
	}
	defer os.Remove(f.Name())
	defer f.Close()
	n, e = io.Copy(f, io.LimitReader(res.Body, maxPackage+1))
	if e != nil {
		return "", e
	}
	if n > maxPackage {
		return "", errors.New("Oversized update")
	}
	return extractUpdate(f, n, sha)
}
func updateAPIHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/update/check" {
		info, e := checkUpdate(r.Context())
		if e != nil {
			http.Error(w, e.Error(), 502)
			return
		}
		json.NewEncoder(w).Encode(info)
		return
	}
	// /update/install
	if !gen.TryLock() {
		http.Error(w, "Stop the current response first, then update.", 409)
		return
	}
	defer gen.Unlock()
	info, e := checkUpdate(r.Context())
	if e != nil {
		http.Error(w, e.Error(), 502)
		return
	}
	if !info.Available {
		http.Error(w, "Ruang AI "+appVersion+" is already the latest version.", 409)
		return
	}
	ctx, c := context.WithTimeout(r.Context(), 20*time.Minute)
	defer c()
	shaBytes, e := download(ctx, info.shaURL, 4096)
	if e != nil {
		http.Error(w, "Update checksum download failed. Nothing was installed.", 502)
		return
	}
	installer, e := fetchUpdate(ctx, info.zipURL, shaBytes)
	if e != nil {
		http.Error(w, e.Error(), 422)
		return
	}
	if e = launchInstaller(installer); e != nil {
		http.Error(w, e.Error()+" Verified installer saved at "+installer, 500)
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"status": "installer-started", "latest": info.Latest})
	// The installer replaces the app in place; quit so files are free.
	// Chats/documents (browser profile) and models (Ollama) stay put.
	time.AfterFunc(800*time.Millisecond, quit)
}
