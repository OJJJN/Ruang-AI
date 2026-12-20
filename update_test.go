package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestNewerVersion(t *testing.T) {
	if !newerVersion("v0.3.0-beta.4", "0.3.0-beta.3") || newerVersion("v0.3.0-beta.3", "0.3.0-beta.3") || newerVersion("v0.2.2", "0.3.0-beta.3") {
		t.Fatal("version compare")
	}
}
func TestVerifyAndExtract(t *testing.T) {
	setup := []byte("fake-installer")
	ss := sha256.Sum256(setup)
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	w, _ := z.Create("RuangAI-Setup-0.3.0-beta.4.exe")
	w.Write(setup)
	w, _ = z.Create("SHA256.txt")
	fmt.Fprintf(w, "%s  RuangAI-Setup-0.3.0-beta.4.exe\n", hex.EncodeToString(ss[:]))
	z.Close()
	zs := sha256.Sum256(buf.Bytes())
	path, e := verifyAndExtract(buf.Bytes(), []byte(hex.EncodeToString(zs[:])+"  RuangAI-Windows.zip"))
	if e != nil || !strings.HasSuffix(path, ".exe") {
		t.Fatal(path, e)
	}
	if b, _ := os.ReadFile(path); string(b) != string(setup) {
		t.Fatal("installer bytes")
	}
	if _, e = verifyAndExtract(buf.Bytes(), []byte(strings.Repeat("0", 64))); e == nil {
		t.Fatal("bad checksum accepted")
	}
}
