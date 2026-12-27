package directory

import (
	"fmt"
	"net"
	"strings"
	"time"

	"open-cmms/internal/importhub"
)

// LDAPConfig holds connection settings for Active Directory / OpenLDAP.
type LDAPConfig struct {
	Host       string `json:"host"`
	Port       int    `json:"port"`
	UseTLS     bool   `json:"use_tls"`     // LDAPS
	StartTLS   bool   `json:"start_tls"`
	BindDN     string `json:"bind_dn"`
	BindPass   string `json:"bind_password,omitempty"`
	BaseDN     string `json:"base_dn"`
	Filter     string `json:"filter"`
	HasBindPass bool  `json:"has_bind_password"`
}

// PeopleFromLDIF parses offline RFC 2849 LDIF into Person records.
func PeopleFromLDIF(raw []byte) ([]Person, error) {
	table, err := importhub.ParseLDIF(raw)
	if err != nil {
		return nil, err
	}
	return PeopleFromTable(table, "ldap"), nil
}

// ProbeLDAP attempts a TCP connect to host:port (502-style health, not a full bind).
// Full bind/search uses DialLDAPSearch when credentials are present; demo mode preferred for air-gap.
func ProbeLDAP(cfg LDAPConfig, timeout time.Duration) error {
	if cfg.Host == "" {
		return fmt.Errorf("ldap host required")
	}
	port := cfg.Port
	if port == 0 {
		if cfg.UseTLS {
			port = 636
		} else {
			port = 389
		}
	}
	if timeout <= 0 {
		timeout = 3 * time.Second
	}
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(cfg.Host, fmt.Sprintf("%d", port)), timeout)
	if err != nil {
		return err
	}
	_ = conn.Close()
	return nil
}

// DefaultLDAPFilter matches common user objectClasses across AD/OpenLDAP/legacy.
func DefaultLDAPFilter() string {
	return "(|(objectClass=user)(objectClass=person)(objectClass=inetOrgPerson)(objectClass=posixAccount))"
}

// NormalizeLDAPConfig fills defaults.
func NormalizeLDAPConfig(cfg LDAPConfig) LDAPConfig {
	if cfg.Port == 0 {
		if cfg.UseTLS {
			cfg.Port = 636
		} else {
			cfg.Port = 389
		}
	}
	if strings.TrimSpace(cfg.Filter) == "" {
		cfg.Filter = DefaultLDAPFilter()
	}
	cfg.HasBindPass = strings.TrimSpace(cfg.BindPass) != ""
	return cfg
}
