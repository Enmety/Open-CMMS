package importhub

import (
	"strings"
)

// ParseVCard parses RFC 6350 vCard 4.0 and legacy 2.1 / 3.0 contact cards.
func ParseVCard(raw []byte) (ParsedTable, error) {
	text, enc, err := DecodeBytes(raw)
	if err != nil {
		return ParsedTable{}, err
	}
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	// unfold continued lines (RFC 6350 §3.2)
	lines := strings.Split(text, "\n")
	var unfolded []string
	for _, line := range lines {
		if (strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t")) && len(unfolded) > 0 {
			unfolded[len(unfolded)-1] += strings.TrimLeft(line, " \t")
			continue
		}
		unfolded = append(unfolded, line)
	}

	headers := []string{"fn", "n", "email", "tel", "org", "title", "uid", "note", "version"}
	var rows []map[string]string
	cur := map[string]string{}
	inCard := false
	for _, line := range unfolded {
		upper := strings.ToUpper(strings.TrimSpace(line))
		if upper == "BEGIN:VCARD" {
			inCard = true
			cur = map[string]string{}
			continue
		}
		if upper == "END:VCARD" {
			if inCard && len(cur) > 0 {
				rows = append(rows, cur)
			}
			inCard = false
			continue
		}
		if !inCard || line == "" {
			continue
		}
		name, value := splitVCardLine(line)
		key := strings.ToLower(strings.Split(name, ";")[0])
		key = strings.Split(key, ".")[0] // group.NAME
		switch key {
		case "fn", "n", "email", "tel", "org", "title", "uid", "note", "version", "nickname", "role":
			if existing, ok := cur[key]; ok && existing != "" && value != "" {
				cur[key] = existing + "; " + value
			} else {
				cur[key] = value
			}
		default:
			cur[key] = value
		}
	}
	// alias common people fields
	for i := range rows {
		if rows[i]["email"] != "" && rows[i]["username"] == "" {
			rows[i]["username"] = rows[i]["email"]
		}
		if rows[i]["fn"] != "" {
			rows[i]["display_name"] = rows[i]["fn"]
			rows[i]["name"] = rows[i]["fn"]
		}
		if rows[i]["tel"] != "" {
			rows[i]["phone"] = rows[i]["tel"]
		}
		if rows[i]["org"] != "" {
			rows[i]["department"] = rows[i]["org"]
		}
		if rows[i]["title"] != "" {
			rows[i]["job_title"] = rows[i]["title"]
		}
		if rows[i]["uid"] != "" {
			rows[i]["external_id"] = rows[i]["uid"]
		}
	}
	return ParsedTable{
		Format:     "vcard",
		Encoding:   enc,
		Headers:    headers,
		Rows:       rows,
		EntityHint: EntityPeople,
	}, nil
}

func splitVCardLine(line string) (name, value string) {
	// NAME;PARAM=x:value  — first unescaped colon
	for i := 0; i < len(line); i++ {
		if line[i] == ':' {
			name = line[:i]
			value = unescapeVCard(line[i+1:])
			return
		}
	}
	return line, ""
}

func unescapeVCard(s string) string {
	s = strings.ReplaceAll(s, "\\n", "\n")
	s = strings.ReplaceAll(s, "\\,", ",")
	s = strings.ReplaceAll(s, "\\;", ";")
	s = strings.ReplaceAll(s, "\\\\", "\\")
	return strings.TrimSpace(s)
}
