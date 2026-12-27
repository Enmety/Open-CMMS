package importhub

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// ParseAuto detects format from filename/content and returns a ParsedTable.
func ParseAuto(filename string, raw []byte) (ParsedTable, error) {
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".xlsx":
		return ParseXLSX(raw)
	case ".json":
		return ParseJSON(raw)
	case ".yaml", ".yml":
		return ParseYAML(raw)
	case ".xml":
		return ParseXML(raw)
	case ".vcf", ".vcard":
		return ParseVCard(raw)
	case ".ldif":
		return ParseLDIF(raw)
	case ".csv", ".tsv", ".txt", ".psv":
		return ParseDelimited(raw)
	default:
		// sniff
		trim := bytes.TrimSpace(raw)
		if bytes.HasPrefix(trim, []byte("{")) || bytes.HasPrefix(trim, []byte("[")) {
			return ParseJSON(raw)
		}
		if bytes.HasPrefix(trim, []byte("<?xml")) || bytes.HasPrefix(trim, []byte("<")) {
			return ParseXML(raw)
		}
		if bytes.HasPrefix(trim, []byte("BEGIN:VCARD")) || bytes.Contains(trim, []byte("BEGIN:VCARD")) {
			return ParseVCard(raw)
		}
		if bytes.Contains(trim, []byte("dn:")) || bytes.Contains(trim, []byte("DN:")) {
			return ParseLDIF(raw)
		}
		if len(raw) > 4 && raw[0] == 'P' && raw[1] == 'K' {
			return ParseXLSX(raw)
		}
		return ParseDelimited(raw)
	}
}

// ParseDelimited handles CSV / TSV / pipe / semicolon with encoding detection.
func ParseDelimited(raw []byte) (ParsedTable, error) {
	text, enc, err := DecodeBytes(raw)
	if err != nil {
		return ParsedTable{}, err
	}
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	delim := DetectDelimiter(text)
	r := csv.NewReader(strings.NewReader(text))
	r.Comma = delim
	r.LazyQuotes = true
	r.TrimLeadingSpace = true
	r.FieldsPerRecord = -1
	records, err := r.ReadAll()
	if err != nil {
		return ParsedTable{}, fmt.Errorf("delimited parse: %w", err)
	}
	if len(records) == 0 {
		return ParsedTable{Format: "delimited", Encoding: enc, Delimiter: delimiterLabel(delim), Headers: []string{}, Rows: []map[string]string{}}, nil
	}
	headers := normalizeHeaders(records[0])
	rows := make([]map[string]string, 0, len(records)-1)
	for _, rec := range records[1:] {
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
	return ParsedTable{
		Format:    "delimited",
		Encoding:  enc,
		Delimiter: delimiterLabel(delim),
		Headers:   headers,
		Rows:      rows,
	}, nil
}

func normalizeHeaders(h []string) []string {
	out := make([]string, len(h))
	seen := map[string]int{}
	for i, v := range h {
		v = strings.TrimSpace(v)
		if v == "" {
			v = fmt.Sprintf("column_%d", i+1)
		}
		key := v
		if n, ok := seen[strings.ToLower(key)]; ok {
			seen[strings.ToLower(key)] = n + 1
			key = fmt.Sprintf("%s_%d", v, n+1)
		} else {
			seen[strings.ToLower(key)] = 1
		}
		out[i] = key
	}
	return out
}

func rowEmpty(rec []string) bool {
	for _, c := range rec {
		if strings.TrimSpace(c) != "" {
			return false
		}
	}
	return true
}

// ParseJSON accepts an array of objects or {items|data|users|records|rows: [...]}.
func ParseJSON(raw []byte) (ParsedTable, error) {
	text, enc, err := DecodeBytes(raw)
	if err != nil {
		return ParsedTable{}, err
	}
	var anyVal any
	if err := json.Unmarshal([]byte(text), &anyVal); err != nil {
		return ParsedTable{}, fmt.Errorf("json: %w", err)
	}
	rowsAny := extractArray(anyVal)
	return tableFromMaps(rowsAny, "json", enc)
}

// ParseYAML accepts a list of maps or a document with a list under common keys.
func ParseYAML(raw []byte) (ParsedTable, error) {
	text, enc, err := DecodeBytes(raw)
	if err != nil {
		return ParsedTable{}, err
	}
	var anyVal any
	if err := yaml.Unmarshal([]byte(text), &anyVal); err != nil {
		return ParsedTable{}, fmt.Errorf("yaml: %w", err)
	}
	rowsAny := extractArray(anyVal)
	return tableFromMaps(rowsAny, "yaml", enc)
}

func extractArray(v any) []any {
	switch t := v.(type) {
	case []any:
		return t
	case map[string]any:
		for _, key := range []string{"items", "data", "users", "records", "rows", "people", "assets", "vendors", "parts", "locations"} {
			if arr, ok := t[key].([]any); ok {
				return arr
			}
		}
		// single object → one row
		return []any{t}
	default:
		return nil
	}
}

func tableFromMaps(rowsAny []any, format, enc string) (ParsedTable, error) {
	headerSet := []string{}
	seen := map[string]bool{}
	maps := make([]map[string]string, 0, len(rowsAny))
	for _, row := range rowsAny {
		m, ok := row.(map[string]any)
		if !ok {
			// yaml may use map[any]any
			if ma, ok2 := row.(map[any]any); ok2 {
				m = map[string]any{}
				for k, v := range ma {
					m[fmt.Sprint(k)] = v
				}
			} else {
				continue
			}
		}
		sm := map[string]string{}
		for k, v := range m {
			ks := strings.TrimSpace(fmt.Sprint(k))
			sm[ks] = flattenValue(v)
			if !seen[ks] {
				seen[ks] = true
				headerSet = append(headerSet, ks)
			}
		}
		maps = append(maps, sm)
	}
	return ParsedTable{Format: format, Encoding: enc, Headers: headerSet, Rows: maps}, nil
}

func flattenValue(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return strings.TrimSpace(t)
	case bool:
		if t {
			return "true"
		}
		return "false"
	case float64:
		if t == float64(int64(t)) {
			return fmt.Sprintf("%d", int64(t))
		}
		return fmt.Sprintf("%v", t)
	case int, int64, int32:
		return fmt.Sprintf("%v", t)
	default:
		b, err := json.Marshal(t)
		if err != nil {
			return fmt.Sprint(t)
		}
		return string(b)
	}
}

// ParseXML flattens repeating child elements under the document root into rows.
func ParseXML(raw []byte) (ParsedTable, error) {
	text, enc, err := DecodeBytes(raw)
	if err != nil {
		return ParsedTable{}, err
	}
	dec := xml.NewDecoder(strings.NewReader(text))
	type node struct {
		XMLName xml.Name
		Attrs   []xml.Attr `xml:",any,attr"`
		Content string     `xml:",chardata"`
		Nodes   []node     `xml:",any"`
	}
	var root node
	if err := dec.Decode(&root); err != nil {
		return ParsedTable{}, fmt.Errorf("xml: %w", err)
	}
	children := root.Nodes
	if len(children) == 0 {
		// treat root as single row
		children = []node{root}
	}
	headerSet := []string{}
	seen := map[string]bool{}
	rows := make([]map[string]string, 0, len(children))
	for _, child := range children {
		m := map[string]string{}
		for _, a := range child.Attrs {
			k := a.Name.Local
			m[k] = strings.TrimSpace(a.Value)
			if !seen[k] {
				seen[k] = true
				headerSet = append(headerSet, k)
			}
		}
		for _, n := range child.Nodes {
			k := n.XMLName.Local
			val := strings.TrimSpace(n.Content)
			if val == "" && len(n.Nodes) == 0 {
				for _, a := range n.Attrs {
					val = a.Value
					break
				}
			}
			m[k] = val
			if !seen[k] {
				seen[k] = true
				headerSet = append(headerSet, k)
			}
		}
		if len(m) > 0 {
			rows = append(rows, m)
		}
	}
	return ParsedTable{Format: "xml", Encoding: enc, Headers: headerSet, Rows: rows}, nil
}
