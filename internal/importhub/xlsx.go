package importhub

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"
)

type xcell struct {
	R  string `xml:"r,attr"`
	T  string `xml:"t,attr"`
	V  string `xml:"v"`
	Is struct {
		T string `xml:"t"`
	} `xml:"is"`
}

type xrow struct {
	C []xcell `xml:"c"`
}

// ParseXLSX reads the first worksheet of an Office Open XML workbook (stdlib only).
func ParseXLSX(raw []byte) (ParsedTable, error) {
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return ParsedTable{}, fmt.Errorf("xlsx zip: %w", err)
	}
	shared := readSharedStrings(zr)
	sheetName := ""
	for _, f := range zr.File {
		if strings.HasPrefix(f.Name, "xl/worksheets/sheet") && strings.HasSuffix(f.Name, ".xml") {
			sheetName = f.Name
			break
		}
	}
	if sheetName == "" {
		return ParsedTable{}, fmt.Errorf("xlsx: no worksheet found")
	}
	var sheetFile *zip.File
	for _, f := range zr.File {
		if f.Name == sheetName {
			sheetFile = f
			break
		}
	}
	rc, err := sheetFile.Open()
	if err != nil {
		return ParsedTable{}, err
	}
	defer rc.Close()
	grid, err := parseSheetXML(rc, shared)
	if err != nil {
		return ParsedTable{}, err
	}
	if len(grid) == 0 {
		return ParsedTable{Format: "xlsx", Encoding: "utf-8", Headers: []string{}, Rows: []map[string]string{}}, nil
	}
	headers := normalizeHeaders(grid[0])
	rows := make([]map[string]string, 0, len(grid)-1)
	for _, rec := range grid[1:] {
		if rowEmpty(rec) {
			continue
		}
		m := map[string]string{}
		for i, h := range headers {
			if i < len(rec) {
				m[h] = strings.TrimSpace(rec[i])
			} else {
				m[h] = ""
			}
		}
		rows = append(rows, m)
	}
	return ParsedTable{Format: "xlsx", Encoding: "utf-8", Headers: headers, Rows: rows}, nil
}

func readSharedStrings(zr *zip.Reader) []string {
	var f *zip.File
	for _, zf := range zr.File {
		if zf.Name == "xl/sharedStrings.xml" {
			f = zf
			break
		}
	}
	if f == nil {
		return nil
	}
	rc, err := f.Open()
	if err != nil {
		return nil
	}
	defer rc.Close()
	type si struct {
		T string `xml:"t"`
		R []struct {
			T string `xml:"t"`
		} `xml:"r"`
	}
	type sst struct {
		SI []si `xml:"si"`
	}
	var doc sst
	if err := xml.NewDecoder(rc).Decode(&doc); err != nil {
		return nil
	}
	out := make([]string, len(doc.SI))
	for i, s := range doc.SI {
		if s.T != "" {
			out[i] = s.T
			continue
		}
		var b strings.Builder
		for _, r := range s.R {
			b.WriteString(r.T)
		}
		out[i] = b.String()
	}
	return out
}

func parseSheetXML(r io.Reader, shared []string) ([][]string, error) {
	dec := xml.NewDecoder(r)
	maxCol := 0
	var rows [][]string
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		se, ok := tok.(xml.StartElement)
		if !ok || se.Name.Local != "row" {
			continue
		}
		var rw xrow
		if err := dec.DecodeElement(&rw, &se); err != nil {
			return nil, err
		}
		line := []string{}
		for _, c := range rw.C {
			col := colIndex(c.R)
			for len(line) <= col {
				line = append(line, "")
			}
			line[col] = xcellValue(c, shared)
			if col > maxCol {
				maxCol = col
			}
		}
		rows = append(rows, line)
	}
	for i := range rows {
		for len(rows[i]) <= maxCol {
			rows[i] = append(rows[i], "")
		}
	}
	return rows, nil
}

func xcellValue(c xcell, shared []string) string {
	if c.T == "inlineStr" {
		return c.Is.T
	}
	if c.T == "s" {
		i, err := strconv.Atoi(strings.TrimSpace(c.V))
		if err == nil && i >= 0 && i < len(shared) {
			return shared[i]
		}
	}
	return c.V
}

func colIndex(ref string) int {
	n := 0
	for _, ch := range ref {
		if ch < 'A' || ch > 'Z' {
			break
		}
		n = n*26 + int(ch-'A'+1)
	}
	if n == 0 {
		return 0
	}
	return n - 1
}
