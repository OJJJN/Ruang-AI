package main

import (
	"archive/zip"
	"bytes"
	"embed"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path"
	"strconv"
	"strings"
)

//go:embed assets/*.mjs assets/ruang.ico
var assets embed.FS

type part struct{ At, Text string }
type cell struct {
	Ref     string `xml:"r,attr"`
	Type    string `xml:"t,attr"`
	Value   string `xml:"v"`
	Formula string `xml:"f"`
	Inline  rich   `xml:"is"`
}
type rich struct {
	Text string   `xml:"t"`
	Runs []string `xml:"r>t"`
}

func (r rich) text() string { return r.Text + strings.Join(r.Runs, "") }
func office(b []byte) ([]part, error) {
	z, e := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if e != nil {
		return nil, errors.New("Dokumen rusak, terenkripsi, atau format lama. Gunakan DOCX atau XLSX.")
	}
	by := map[string]*zip.File{}
	var size uint64
	for _, f := range z.File {
		if f.UncompressedSize64 > 96<<20 {
			return nil, errors.New("Isi arsip melebihi batas.")
		}
		size += f.UncompressedSize64
		by[f.Name] = f
	}
	if size > 96<<20 || len(z.File) > 5000 {
		return nil, errors.New("Dokumen terlalu kompleks.")
	}
	var out []part
	parse := func(name string, fn func(*xml.Decoder) error) error {
		f := by[name]
		if f == nil {
			return errors.New("Bagian dokumen tidak tersedia: " + name)
		}
		r, e := f.Open()
		if e != nil {
			return e
		}
		defer r.Close()
		return fn(xml.NewDecoder(io.LimitReader(r, 96<<20)))
	}
	each := func(name, tag string, fn func(*xml.Decoder, xml.StartElement) error) error {
		return parse(name, func(d *xml.Decoder) error {
			for {
				tok, e := d.Token()
				if e == io.EOF {
					return nil
				}
				if e != nil {
					return e
				}
				if a, ok := tok.(xml.StartElement); ok && a.Name.Local == tag {
					if e := fn(d, a); e != nil {
						return e
					}
				}
			}
		})
	}
	if by["word/document.xml"] != nil {
		var doc strings.Builder
		e = parse("word/document.xml", func(d *xml.Decoder) error {
			for {
				v, e := d.Token()
				if e == io.EOF {
					return nil
				}
				if e != nil {
					return e
				}
				if t, ok := v.(xml.StartElement); ok {
					switch t.Name.Local {
					case "p", "br", "tr":
						doc.WriteString("\n")
					case "tab", "tc":
						doc.WriteString("\t")
					case "t":
						var x string
						if e = d.DecodeElement(&x, &t); e != nil {
							return e
						}
						doc.WriteString(x)
					}
				}
				if doc.Len() > 5000000 {
					return errors.New("Teks melebihi 5 MB.")
				}
			}
		})
		return []part{{"Dokumen", doc.String()}}, e
	}
	var shared []string
	if by["xl/sharedStrings.xml"] != nil {
		e = each("xl/sharedStrings.xml", "si", func(d *xml.Decoder, t xml.StartElement) error {
			var a rich
			if err := d.DecodeElement(&a, &t); err != nil {
				return err
			}
			shared = append(shared, a.text())
			return nil
		})
		if e != nil {
			return nil, e
		}
	}
	rel := map[string]string{}
	e = each("xl/_rels/workbook.xml.rels", "Relationship", func(d *xml.Decoder, t xml.StartElement) error {
		var id, u string
		for _, a := range t.Attr {
			switch a.Name.Local {
			case "Id":
				id = a.Value
			case "Target":
				u = a.Value
			}
		}
		if strings.HasPrefix(u, "/") {
			u = strings.TrimPrefix(u, "/")
		} else {
			u = path.Join("xl", u)
		}
		rel[id] = u
		return nil
	})
	if e != nil {
		return nil, e
	}
	used := 0
	e = each("xl/workbook.xml", "sheet", func(_ *xml.Decoder, t xml.StartElement) error {
		var id, label string
		for _, a := range t.Attr {
			if a.Name.Local == "state" && a.Value != "visible" {
				return nil
			}
			if a.Name.Local == "id" {
				id = a.Value
			}
			if a.Name.Local == "name" {
				label = a.Value
			}
		}
		if !strings.HasPrefix(rel[id], "xl/worksheets/") {
			return nil
		}
		var block strings.Builder
		start, last := 0, 0
		flush := func() {
			if block.Len() > 0 {
				out = append(out, part{fmt.Sprintf("%s · baris %d–%d", label, start, last), block.String()})
				block.Reset()
				start = 0
			}
		}
		err := each(rel[id], "row", func(d *xml.Decoder, t xml.StartElement) error {
			var row struct {
				N int    `xml:"r,attr"`
				C []cell `xml:"c"`
			}
			if err := d.DecodeElement(&row, &t); err != nil {
				return err
			}
			for _, c := range row.C {
				v := c.Value
				if c.Type == "s" {
					i, err := strconv.Atoi(v)
					if err == nil && i >= 0 && i < len(shared) {
						v = shared[i]
					}
				} else if c.Type == "inlineStr" {
					v = c.Inline.text()
				}
				if v == "" && c.Formula != "" {
					v = "=" + c.Formula
				}
				if v != "" {
					if start == 0 {
						start = row.N
					}
					last = row.N
					used += len(v) + len(c.Ref) + 3
					if used > 5000000 {
						return errors.New("Isi workbook melebihi 5 MB. Pisahkan sheet.")
					}
					block.WriteString(c.Ref + "=" + v + "  ")
				}
			}
			if start != 0 {
				block.WriteByte(10)
			}
			if block.Len() > 700 {
				flush()
			}
			return nil
		})
		flush()
		return err
	})
	return out, e
}
func extractOffice(w http.ResponseWriter, r *http.Request) {
	b, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 25<<20))
	if e != nil {
		http.Error(w, "Batas file 25 MB.", 413)
		return
	}
	v, e := office(b)
	if e != nil {
		http.Error(w, e.Error(), 422)
		return
	}
	json.NewEncoder(w).Encode(v)
}
