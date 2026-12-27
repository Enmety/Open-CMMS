package industrial

import (
	"encoding/csv"
	"fmt"
	"regexp"
	"strings"

	"open-cmms/internal/importhub"
)

// TagRecord is a PLC tag / register imported into Assets & Meters.
type TagRecord struct {
	Name       string `json:"name"`
	Address    string `json:"address,omitempty"`
	DataType   string `json:"data_type,omitempty"`
	Unit       string `json:"unit,omitempty"`
	AssetName  string `json:"asset_name,omitempty"`
	ExternalID string `json:"external_id,omitempty"`
	Notes      string `json:"notes,omitempty"`
}

// ParseTagFile parses L5X (XML subset), EDS (key=value), or CSV tag tables.
func ParseTagFile(filename string, raw []byte) ([]TagRecord, error) {
	lower := strings.ToLower(filename)
	switch {
	case strings.HasSuffix(lower, ".l5x") || strings.Contains(string(raw[:min(200, len(raw))]), "<RSLogix5000Content"):
		return parseL5X(raw)
	case strings.HasSuffix(lower, ".eds"):
		return parseEDS(raw)
	default:
		return parseTagCSV(raw)
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func parseTagCSV(raw []byte) ([]TagRecord, error) {
	table, err := importhub.ParseDelimited(raw)
	if err != nil {
		return nil, err
	}
	out := make([]TagRecord, 0, len(table.Rows))
	for _, row := range table.Rows {
		name := firstTag(row, "name", "tag", "tag_name", "symbol", "point")
		if name == "" {
			continue
		}
		out = append(out, TagRecord{
			Name: name,
			Address: firstTag(row, "address", "addr", "register", "offset"),
			DataType: firstTag(row, "data_type", "datatype", "type"),
			Unit: firstTag(row, "unit", "uom", "engineering_unit"),
			AssetName: firstTag(row, "asset", "asset_name", "plc", "device"),
			ExternalID: firstTag(row, "external_id", "id", "tag_id"),
			Notes: firstTag(row, "notes", "description", "comment"),
		})
	}
	return out, nil
}

var (
	l5xTagRe  = regexp.MustCompile(`(?i)<Tag\b[^>]*\bName="([^"]+)"[^>]*>`)
	l5xDataRe = regexp.MustCompile(`(?i)\bDataType="([^"]+)"`)
)

func parseL5X(raw []byte) ([]TagRecord, error) {
	text, _, err := importhub.DecodeBytes(raw)
	if err != nil {
		return nil, err
	}
	matches := l5xTagRe.FindAllStringSubmatchIndex(text, -1)
	out := make([]TagRecord, 0, len(matches))
	for _, idx := range matches {
		if len(idx) < 4 {
			continue
		}
		name := text[idx[2]:idx[3]]
		window := text[idx[0]:min(idx[1]+120, len(text))]
		dt := ""
		if m := l5xDataRe.FindStringSubmatch(window); len(m) > 1 {
			dt = m[1]
		}
		out = append(out, TagRecord{
			Name: name, DataType: dt, AssetName: "Allen-Bradley PLC",
			ExternalID: "l5x-tag-" + sanitizeID(name),
			Notes: "Imported from L5X tag table",
			Unit: "raw",
		})
	}
	if len(out) == 0 {
		// fallback: treat as XML table via importhub
		table, err := importhub.ParseXML(raw)
		if err != nil {
			return nil, fmt.Errorf("l5x: no tags found")
		}
		return parseTagCSVFromTable(table)
	}
	return out, nil
}

func parseTagCSVFromTable(table importhub.ParsedTable) ([]TagRecord, error) {
	var b strings.Builder
	w := csv.NewWriter(&b)
	_ = w.Write(table.Headers)
	for _, row := range table.Rows {
		rec := make([]string, len(table.Headers))
		for i, h := range table.Headers {
			rec[i] = row[h]
		}
		_ = w.Write(rec)
	}
	w.Flush()
	return parseTagCSV([]byte(b.String()))
}

func parseEDS(raw []byte) ([]TagRecord, error) {
	text, _, err := importhub.DecodeBytes(raw)
	if err != nil {
		return nil, err
	}
	out := []TagRecord{}
	vendor, product := "", ""
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "$") || strings.HasPrefix(line, "[") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		k := strings.TrimSpace(parts[0])
		v := strings.Trim(strings.TrimSpace(parts[1]), "\"")
		lk := strings.ToLower(k)
		switch {
		case lk == "vendname" || lk == "vendor":
			vendor = v
		case lk == "prodname" || lk == "product":
			product = v
			out = append(out, TagRecord{
				Name: product, AssetName: product,
				ExternalID: "eds-" + sanitizeID(product),
				Notes: "EDS device: " + vendor + " / " + product,
				DataType: "device",
			})
		case strings.Contains(lk, "param") || strings.HasPrefix(lk, "param"):
			out = append(out, TagRecord{
				Name: v, Address: k, ExternalID: "eds-param-" + sanitizeID(k),
				Notes: "EDS parameter from " + vendor, Unit: "raw",
			})
		}
	}
	if len(out) == 0 && product == "" {
		return nil, fmt.Errorf("eds: no device/params found")
	}
	return out, nil
}

func firstTag(row map[string]string, keys ...string) string {
	for _, k := range keys {
		for rk, rv := range row {
			if strings.EqualFold(strings.ReplaceAll(rk, " ", "_"), k) || strings.EqualFold(rk, k) {
				if strings.TrimSpace(rv) != "" {
					return strings.TrimSpace(rv)
				}
			}
		}
	}
	return ""
}

func sanitizeID(s string) string {
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	return b.String()
}

// DemoTags returns sample PLC tags for testing without an L5X file.
func DemoTags() []TagRecord {
	return []TagRecord{
		{Name: "Motor1_Run", Address: "N7:0", DataType: "BOOL", Unit: "bool", AssetName: "Allen-Bradley ControlLogix PLC", ExternalID: "tag-motor1-run", Notes: "Conveyor run command"},
		{Name: "Motor1_Speed", Address: "F8:1", DataType: "REAL", Unit: "Hz", AssetName: "Allen-Bradley ControlLogix PLC", ExternalID: "tag-motor1-speed", Notes: "Conveyor speed feedback"},
		{Name: "Pump101_Amps", Address: "F8:2", DataType: "REAL", Unit: "A", AssetName: "Modbus TCP VFD — Pump P-101", ExternalID: "tag-pump101-amps"},
		{Name: "AHU1_SAT", Address: "AI:1", DataType: "REAL", Unit: "°F", AssetName: "BACnet/IP AHU-1 Air Handler", ExternalID: "tag-ahu1-sat", Notes: "Supply air temperature"},
	}
}
