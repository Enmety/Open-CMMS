package httpapi

import (
	"net/http"

	"open-cmms/internal/auth"
	"open-cmms/internal/seed"
)

// loginHint reports whether the login screen should show the seeded default
// admin password. The check compares the stored admin hash with the seeded
// default, so existing databases hide the hint as soon as that password changes.
func (s *Server) loginHint(w http.ResponseWriter, r *http.Request) {
	show := false
	if u, err := s.Store.UserByUsername(seed.DemoAdminUser); err == nil {
		show = auth.VerifyPassword(seed.DemoAdminPass, u.PasswordHash)
	}
	writeJSON(w, http.StatusOK, map[string]any{"show_default_login_hint": show})
}
