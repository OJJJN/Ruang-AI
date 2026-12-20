package main

import (
	"archive/zip"
	"bytes"
	"strings"
	"testing"
)

func TestOfficeDocx(t *testing.T) {
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	w, _ := z.Create("word/document.xml")
	w.Write([]byte(`<?xml version="1.0"?><w:document xmlns:w="urn:x"><w:body><w:p><w:r><w:t>Hello Ruang AI</w:t></w:r></w:p><w:p><w:r><w:t>Second line</w:t></w:r></w:p></w:body></w:document>`))
	z.Close()
	parts, e := office(buf.Bytes())
	if e != nil || len(parts) != 1 || !strings.Contains(parts[0].Text, "Hello Ruang AI") || !strings.Contains(parts[0].Text, "Second line") {
		t.Fatal(parts, e)
	}
}
