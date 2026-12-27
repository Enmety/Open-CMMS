package importhub

import (
	"encoding/base64"
	"strings"
)

// ParseLDIF parses RFC 2849 LDIF directory entries into a tabular form.
func ParseLDIF(raw []byte) (ParsedTable, error) {
	text, enc, err := DecodeBytes(raw)
	if err != nil {
		return ParsedTable{}, err
	}
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	lines := strings.Split(text, "\n")
	// unfold
	var unfolded []string
	for _, line := range lines {
		if strings.HasPrefix(line, " ") && len(unfolded) > 0 {
			unfolded[len(unfolded)-1] += line[1:]
			continue
		}
		unfolded = append(unfolded, line)
	}

	var rows []map[string]string
	cur := map[string]string{}
	flush := func() {
		if len(cur) == 0 {
			return
		}
		normalizeLDAPRow(cur)
		rows = append(rows, cur)
		cur = map[string]string{}
	}

	for _, line := range unfolded {
		if strings.HasPrefix(line, "#") || line == "" {
			if line == "" {
				flush()
			}
			continue
		}
		if strings.HasPrefix(strings.ToLower(line), "version:") {
			continue
		}
		attr, value := splitLDIFAttr(line)
		if attr == "" {
			continue
		}
		la := strings.ToLower(attr)
		if existing, ok := cur[la]; ok && existing != "" {
			cur[la] = existing + "; " + value
		} else {
			cur[la] = value
		}
	}
	flush()

	headers := []string{"dn", "cn", "uid", "mail", "sn", "givenname", "telephonenumber", "title", "department", "ou", "samaccountname", "useraccountcontrol", "objectclass"}
	return ParsedTable{
		Format:     "ldif",
		Encoding:   enc,
		Headers:    headers,
		Rows:       rows,
		EntityHint: EntityPeople,
	}, nil
}

func splitLDIFAttr(line string) (attr, value string) {
	// attr: value  or attr:: base64
	idx := strings.Index(line, ":")
	if idx < 0 {
		return "", ""
	}
	attr = strings.TrimSpace(line[:idx])
	rest := line[idx+1:]
	if strings.HasPrefix(rest, ":") {
		// base64
		b, err := base64.StdEncoding.DecodeString(strings.TrimSpace(rest[1:]))
		if err != nil {
			return attr, strings.TrimSpace(rest[1:])
		}
		return attr, string(b)
	}
	if strings.HasPrefix(rest, "<") {
		return attr, strings.TrimSpace(rest)
	}
	return attr, strings.TrimSpace(rest)
}

func normalizeLDAPRow(m map[string]string) {
	if m["mail"] != "" {
		m["email"] = firstValue(m["mail"])
	}
	if m["samaccountname"] != "" {
		m["username"] = firstValue(m["samaccountname"])
	} else if m["uid"] != "" {
		m["username"] = firstValue(m["uid"])
	} else if m["cn"] != "" {
		m["username"] = firstValue(m["cn"])
	}
	if m["cn"] != "" {
		m["display_name"] = firstValue(m["cn"])
		m["name"] = firstValue(m["cn"])
	}
	if m["telephonenumber"] != "" {
		m["phone"] = firstValue(m["telephonenumber"])
	}
	if m["title"] != "" {
		m["job_title"] = firstValue(m["title"])
	}
	if m["department"] != "" {
		m["department"] = firstValue(m["department"])
	} else if m["ou"] != "" {
		m["department"] = firstValue(m["ou"])
	}
	if m["dn"] != "" {
		m["external_id"] = m["dn"]
	}
	// userAccountControl bit 0x0002 = ACCOUNTDISABLE
	if uac := m["useraccountcontrol"]; uac != "" {
		if isAccountDisabled(uac) {
			m["employment_status"] = "terminated"
			m["login_enabled"] = "false"
		} else {
			m["employment_status"] = "active"
			m["login_enabled"] = "true"
		}
	}
}

func firstValue(s string) string {
	parts := strings.Split(s, ";")
	return strings.TrimSpace(parts[0])
}

func isAccountDisabled(uac string) bool {
	uac = strings.TrimSpace(firstValue(uac))
	n := 0
	for _, c := range uac {
		if c < '0' || c > '9' {
			return strings.Contains(strings.ToLower(uac), "disabled")
		}
		n = n*10 + int(c-'0')
	}
	return n&0x0002 != 0
}
