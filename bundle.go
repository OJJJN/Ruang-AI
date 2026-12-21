package main

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// Stage a complete copy on the installation drive before replacing the runtime.
func unpackBundle(dir string) error {
	z, e := zip.OpenReader(filepath.Join(dir, "runtime.zip"))
	if e != nil {
		return e
	}
	defer z.Close()
	tmp, e := os.MkdirTemp(dir, "stage-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(tmp)
	for _, f := range z.File {
		rel := filepath.FromSlash(f.Name)
		if !filepath.IsLocal(rel) || !f.Mode().IsRegular() {
			return errors.New("Unsafe runtime entry")
		}
		path := filepath.Join(tmp, rel)
		if e = os.MkdirAll(filepath.Dir(path), 0755); e != nil {
			return e
		}
		src, e := f.Open()
		if e != nil {
			return e
		}
		dst, e := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_EXCL, f.Mode().Perm()|0600)
		if e != nil {
			src.Close()
			return e
		}
		_, e = io.Copy(dst, src)
		closeErr := dst.Close()
		src.Close()
		if e != nil {
			return e
		}
		if closeErr != nil {
			return closeErr
		}
	}
	for _, file := range []string{".ruang-bundle", "node.exe", "uv.exe", "python/python.exe", "hermes-1.0.8/verified", "core/openai/__init__.py", "helpers/serena/cli.py", "node/node_modules/@playwright/mcp/cli.js"} {
		if !fileExists(filepath.Join(tmp, file)) {
			return fmt.Errorf("Missing runtime file %s", file)
		}
	}
	target := filepath.Join(dir, "runtime")
	backup := tmp + "-old"
	_, e = os.Stat(target)
	prev := e == nil
	if prev {
		if !fileExists(filepath.Join(target, ".ruang-bundle")) {
			return errors.New("Existing unrelated runtime folder")
		}
		if e = os.Rename(target, backup); e != nil {
			return e
		}
	}
	if e = os.Rename(tmp, target); e != nil {
		if prev {
			os.Rename(backup, target)
		}
		return e
	}
	if prev {
		os.RemoveAll(backup)
	}
	return nil
}

func bundleDir() string {
	exe, e := os.Executable()
	if e != nil {
		return ""
	}
	dir := filepath.Join(filepath.Dir(exe), "runtime")
	if fileExists(filepath.Join(dir, ".ruang-bundle")) {
		return dir
	}
	return ""
}
func pyStart(folder string) string {
	if bundleDir() == "" {
		return ""
	}
	return "import sys,site,pathlib;_base=pathlib.Path(sys.executable).parent.parent;site.addsitedir(str(_base/'" + folder + "'));sys.path.insert(0,str(_base/'hermes-1.0.8'/'hermes-agent-1.0.8')) if '" + folder + "'=='core' else None\n"
}
