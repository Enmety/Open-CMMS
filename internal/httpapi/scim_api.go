package httpapi

import (
	"io"
	"net/http"
	"strconv"
	"strings"

	"open-cmms/internal/auth"
	"open-cmms/internal/directory"
	"open-cmms/internal/models"
)

func (s *Server) scimAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := s.Store.Setting("scim_bearer_token", "")
		if token == "" {
			writeJSON(w, http.StatusUnauthorized, directory.SCIMErrorBody("401", "SCIM bearer token not configured"))
			return
		}
		h := r.Header.Get("Authorization")
		if !strings.HasPrefix(strings.ToLower(h), "bearer ") || strings.TrimSpace(h[7:]) != token {
			writeJSON(w, http.StatusUnauthorized, directory.SCIMErrorBody("401", "invalid bearer token"))
			return
		}
		next(w, r)
	}
}

func (s *Server) scimServiceProviderConfig(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"schemas": []string{"urn:ietf:params:scim:schemas:core:2.0:ServiceProviderConfig"},
		"patch":   map[string]any{"supported": false},
		"bulk":    map[string]any{"supported": false},
		"filter":  map[string]any{"supported": true, "maxResults": 200},
		"changePassword": map[string]any{"supported": false},
		"sort":    map[string]any{"supported": false},
		"etag":    map[string]any{"supported": false},
		"authenticationSchemes": []map[string]any{{
			"type": "oauthbearertoken", "name": "OAuth Bearer Token",
			"description": "Authentication via Bearer token configured in Open-CMMS Settings",
			"primary": true,
		}},
	})
}

func (s *Server) scimSchemas(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"schemas": []string{directory.SCIMListSchema},
		"totalResults": 1, "startIndex": 1, "itemsPerPage": 1,
		"Resources": []map[string]any{{
			"id": "urn:ietf:params:scim:schemas:core:2.0:User",
			"name": "User", "description": "User Account",
		}},
	})
}

func (s *Server) scimListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := s.Store.ListUsers()
	if err != nil {
		writeJSON(w, 500, directory.SCIMErrorBody("500", err.Error()))
		return
	}
	filter := r.URL.Query().Get("filter")
	resources := make([]directory.SCIMUser, 0, len(users))
	for _, u := range users {
		p := directoryPersonFromUser(u)
		if filter != "" && !scimFilterMatch(filter, p) {
			continue
		}
		resources = append(resources, directory.SCIMFromPerson(p, "/"))
	}
	writeJSON(w, http.StatusOK, directory.SCIMListResponse{
		Schemas: []string{directory.SCIMListSchema},
		TotalResults: len(resources), StartIndex: 1, ItemsPerPage: len(resources),
		Resources: resources,
	})
}

func (s *Server) scimGetUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	u, err := s.findSCIMUser(id)
	if err != nil {
		writeJSON(w, 404, directory.SCIMErrorBody("404", "User not found"))
		return
	}
	writeJSON(w, http.StatusOK, directory.SCIMFromPerson(directoryPersonFromUser(u), "/"))
}

func (s *Server) scimCreateUser(w http.ResponseWriter, r *http.Request) {
	raw, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeJSON(w, 400, directory.SCIMErrorBody("400", "invalid body"))
		return
	}
	su, err := directory.ParseSCIMUser(raw)
	if err != nil {
		writeJSON(w, 400, directory.SCIMErrorBody("400", err.Error()))
		return
	}
	p := directory.PersonFromSCIM(su)
	p.ExternalSource = "scim"
	role := s.Store.Setting("directory_default_role", "Technician")
	preview, err := directory.BuildDiff(s.Store, "scim", []directory.Person{p}, false)
	if err != nil {
		writeJSON(w, 500, directory.SCIMErrorBody("500", err.Error()))
		return
	}
	_, err = directory.ApplyDiff(s.Store, preview, directory.SyncOptions{
		Source: "scim", DefaultRole: role, LoginEnabled: p.LoginEnabled,
	})
	if err != nil {
		writeJSON(w, 500, directory.SCIMErrorBody("500", err.Error()))
		return
	}
	// reload
	u, err := s.findSCIMUser(firstNonEmpty(p.ExternalID, p.Username, p.Email))
	if err != nil {
		// try username
		u, err = s.Store.UserByUsername(p.Username)
		if err != nil {
			writeJSON(w, 201, directory.SCIMFromPerson(p, "/"))
			return
		}
	}
	out := directory.SCIMFromPerson(directoryPersonFromUser(u), "/")
	w.Header().Set("Location", "/scim/v2/Users/"+firstNonEmpty(u.ExternalID, u.Username))
	writeJSON(w, http.StatusCreated, out)
}

func (s *Server) scimReplaceUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	raw, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeJSON(w, 400, directory.SCIMErrorBody("400", "invalid body"))
		return
	}
	su, err := directory.ParseSCIMUser(raw)
	if err != nil {
		writeJSON(w, 400, directory.SCIMErrorBody("400", err.Error()))
		return
	}
	existing, err := s.findSCIMUser(id)
	if err != nil {
		writeJSON(w, 404, directory.SCIMErrorBody("404", "User not found"))
		return
	}
	p := directory.PersonFromSCIM(su)
	p.ExternalSource = "scim"
	p.ExternalID = firstNonEmpty(p.ExternalID, existing.ExternalID, id)
	if !p.LoginEnabled || p.EmploymentStatus == "terminated" {
		n, _ := s.Store.CountActiveAdmins()
		if auth.IsAdminRole(existing.Role) && existing.LoginEnabled && n <= 1 {
			writeJSON(w, 400, directory.SCIMErrorBody("400", "refusing to deactivate last active Admin"))
			return
		}
		_ = s.Store.SetLoginEnabled(existing.ID, false)
	}
	_ = s.Store.UpdateUserDirectory(existing.ID, p.Email, p.DisplayName, "scim", p.ExternalID,
		p.Department, p.JobTitle, p.EmployeeID, p.Phone, p.Manager, p.EmploymentStatus)
	_ = s.Store.SetUserMessagingHandles(existing.ID, p.Email, existing.SlackHandle)
	u, _ := s.Store.UserByID(existing.ID)
	writeJSON(w, http.StatusOK, directory.SCIMFromPerson(directoryPersonFromUser(u), "/"))
}

func (s *Server) scimDeleteUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	u, err := s.findSCIMUser(id)
	if err != nil {
		writeJSON(w, 404, directory.SCIMErrorBody("404", "User not found"))
		return
	}
	if auth.IsAdminRole(u.Role) {
		n, _ := s.Store.CountActiveAdmins()
		if n <= 1 {
			writeJSON(w, 400, directory.SCIMErrorBody("400", "refusing to deactivate last active Admin"))
			return
		}
	}
	_ = s.Store.SetLoginEnabled(u.ID, false)
	_ = s.Store.UpdateUserDirectory(u.ID, u.Email, u.DisplayName, u.ExternalSource, u.ExternalID,
		u.Department, u.JobTitle, u.EmployeeID, u.Phone, u.Manager, "terminated")
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) findSCIMUser(id string) (models.User, error) {
	if u, err := s.Store.FindUserByExternal("scim", id); err == nil {
		return u, nil
	}
	users, err := s.Store.ListUsers()
	if err != nil {
		return models.User{}, err
	}
	for _, u := range users {
		if u.ExternalID == id || u.Username == id || strings.EqualFold(u.Email, id) {
			return u, nil
		}
	}
	return models.User{}, errString("not found")
}

func directoryPersonFromUser(u models.User) directory.Person {
	return directory.Person{
		ExternalSource: firstNonEmpty(u.ExternalSource, "local"), ExternalID: firstNonEmpty(u.ExternalID, strconv.FormatInt(u.ID, 10)),
		Username: u.Username, Email: firstNonEmpty(u.Email, u.TeamsEmail), DisplayName: firstNonEmpty(u.DisplayName, u.Username),
		Phone: u.Phone, Department: u.Department, JobTitle: u.JobTitle, EmployeeID: u.EmployeeID, Manager: u.Manager,
		EmploymentStatus: firstNonEmpty(u.EmploymentStatus, "active"), LoginEnabled: u.LoginEnabled,
		TeamsEmail: u.TeamsEmail, SlackHandle: u.SlackHandle,
	}
}

func scimFilterMatch(filter string, p directory.Person) bool {
	f := strings.ToLower(filter)
	if strings.Contains(f, `username eq`) {
		parts := strings.Split(f, `"`)
		if len(parts) >= 2 {
			return strings.EqualFold(p.Username, parts[1])
		}
	}
	if strings.Contains(f, `externalid eq`) {
		parts := strings.Split(f, `"`)
		if len(parts) >= 2 {
			return strings.EqualFold(p.ExternalID, parts[1])
		}
	}
	return true
}

