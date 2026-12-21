package main

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStorageGate(t *testing.T) {
	if checkSpace(-1, 1024) == nil || checkSpace(0, 1024) == nil || checkSpace(1024, 1024) != nil {
		t.Fatal("space check failed")
	}
	if !strings.Contains(checkSpace(1024, 1024+(1<<20)+1).Error(), "2 more MiB") {
		t.Fatal("must round up")
	}
}
func TestStagedRuntime(t *testing.T) {
	dir := t.TempDir()
	for _, bad := range []bool{false, true, false} {
		f, e := os.Create(filepath.Join(dir, "runtime.zip"))
		if e != nil {
			t.Fatal(e)
		}
		z := zip.NewWriter(f)
		paths := []string{".ruang-bundle", "node.exe", "uv.exe", "python/python.exe", "hermes-1.0.8/verified", "core/openai/__init__.py", "helpers/serena/cli.py", "node/node_modules/@playwright/mcp/cli.js"}
		if bad {
			paths = append(paths, "../escape")
		}
		for _, name := range paths {
			w, _ := z.Create(name)
			w.Write([]byte("test"))
		}
		z.Close()
		f.Close()
		e = unpackBundle(dir)
		if (e != nil) != bad || fileExists(filepath.Join(dir, "escape")) || !fileExists(filepath.Join(dir, "runtime", "node.exe")) {
			t.Fatal(e)
		}
	}
}
