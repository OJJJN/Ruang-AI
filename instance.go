package main

// Single-instance handling across versions.
//
// Closing the Ruang AI window leaves the server running on
// 127.0.0.1:17843. Before beta 6, launching a freshly installed
// version while an older server still held that port simply opened
// the old server's UI, so the user kept seeing the previous
// version's behaviour (for example the pre-modelPicker Coding tools
// banner) even though the installer had updated the files on disk.
//
// Now a launch that cannot bind the port asks the running server
// for its version. The same version just opens the UI; a different
// (or pre-/version) Ruang AI server is asked to exit through its
// own /exit endpoint and the new binary takes over the port.

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"
)

var instanceClient = &http.Client{Timeout: 3 * time.Second}

// runningVersion returns the version reported by the server at
// base, or "" when it predates the /version endpoint. isRuang
// reports whether the server looks like Ruang AI at all, so a
// foreign program holding the port is never asked to exit.
func runningVersion(base string) (version string, isRuang bool) {
	if res, e := instanceClient.Get(base + "/version"); e == nil {
		defer res.Body.Close()
		if res.StatusCode == http.StatusOK {
			var v struct {
				Version string `json:"version"`
			}
			if json.NewDecoder(io.LimitReader(res.Body, 4096)).Decode(&v) == nil && v.Version != "" {
				return v.Version, true
			}
		}
	}
	res, e := instanceClient.Get(base + "/")
	if e != nil {
		return "", false
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	return "", strings.Contains(string(body), "Ruang AI")
}

// takeOverOldInstance asks a different-version Ruang AI server at
// base to exit. It reports whether the caller should retry binding
// the port. The same version, or a foreign server, is left alone.
func takeOverOldInstance(base string) bool {
	version, isRuang := runningVersion(base)
	if !isRuang || version == appVersion {
		return false
	}
	for attempt := 0; attempt < 20; attempt++ {
		req, e := http.NewRequest(http.MethodPost, base+"/exit", nil)
		if e != nil {
			return false
		}
		req.Header.Set("X-Ruang", "1")
		req.Header.Set("Origin", base)
		res, e := instanceClient.Do(req)
		if e != nil {
			return true // server already gone; retry the bind
		}
		io.Copy(io.Discard, io.LimitReader(res.Body, 4096))
		res.Body.Close()
		if res.StatusCode == http.StatusOK {
			return true
		}
		// 409: a response is still generating. Give it a moment,
		// then ask again; the user explicitly launched this version.
		time.Sleep(300 * time.Millisecond)
	}
	return false
}
