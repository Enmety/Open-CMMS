package httpapi

import (
	"net/http"
	"strings"

	"open-cmms/internal/auth"
	"open-cmms/internal/models"
)

func (s *Server) hasModulePerm(u models.User, module, action string) bool {
	if auth.IsAdminRole(u.Role) && strings.TrimSpace(u.PermissionsJSON) == "" {
		return true
	}
	m := u.DetailedPermissions.Modules
	var crud auth.ModuleCRUD
	switch module {
	case "work_orders":
		crud = m.WorkOrders
	case "pm_schedules":
		crud = m.PMSchedules
	case "assets_floorplan":
		crud = m.AssetsFloorplan
	case "inventory_parts":
		crud = m.InventoryParts
	case "users_permissions":
		crud = m.UsersPermissions
	default:
		return false
	}
	switch action {
	case "view":
		return crud.View
	case "add":
		return crud.Add
	case "edit":
		return crud.Edit
	case "delete":
		return crud.Delete
	default:
		return false
	}
}

func (s *Server) hasFeaturePerm(u models.User, feature string) bool {
	if auth.IsAdminRole(u.Role) && strings.TrimSpace(u.PermissionsJSON) == "" {
		return true
	}
	f := u.DetailedPermissions.Features
	switch feature {
	case "enable_login":
		return f.EnableLogin && u.LoginEnabled
	case "submit_wo_requests":
		return f.SubmitWORequests
	case "assign_close_wos":
		return f.AssignCloseWOs
	case "run_share_kpis":
		return f.RunShareKPIs
	case "manage_integrations":
		return f.ManageIntegrations
	case "manage_settings_backups":
		return f.ManageSettingsBackups
	case "receive_team_alerts":
		return f.ReceiveTeamAlerts
	default:
		return false
	}
}

func (s *Server) requireModulePerm(w http.ResponseWriter, cu ctxUser, module, action string) bool {
	if s.hasModulePerm(cu.User, module, action) {
		return true
	}
	writeJSON(w, http.StatusForbidden, map[string]string{"error": "permission denied: " + module + "." + action})
	return false
}

func (s *Server) requireFeaturePerm(w http.ResponseWriter, cu ctxUser, feature string) bool {
	if s.hasFeaturePerm(cu.User, feature) {
		return true
	}
	writeJSON(w, http.StatusForbidden, map[string]string{"error": "permission denied: " + feature})
	return false
}

// changePassword lets any authenticated user change their own password/PIN (>= 4 chars).
// When must_change_password is true, current_password is optional since the user just logged in.
func (s *Server) changePassword(w http.ResponseWriter, r *http.Request) {
	cu, err := s.currentUser(r)
	if err != nil || cu.Pending {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "login required"})
		return
	}
	if !cu.User.LoginEnabled {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Login is disabled for this account. Contact an administrator."})
		return
	}
	var in struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}
	if err := readJSON(r, &in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	if err := auth.ValidatePassword(in.NewPassword); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if !cu.User.MustChangePassword || in.CurrentPassword != "" {
		if !auth.VerifyPassword(in.CurrentPassword, cu.User.PasswordHash) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "current password is incorrect"})
			return
		}
	}
	hash, err := auth.HashPassword(in.NewPassword)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "password hash failed"})
		return
	}
	if err := s.Store.UpdateUserPassword(cu.User.ID, hash, false); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	s.audit(cu, "change_password", "user", cu.User.ID, cu.User.Username)
	updated, err := s.Store.UserByID(cu.User.ID)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "user": publicUser(updated)})
}

// resetUserPassword lets an admin/user-manager set a temporary password and require change on next login.
func (s *Server) resetUserPassword(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.requireModulePerm(w, cu, "users_permissions", "edit") {
		return
	}
	id := pathID(r)
	target, err := s.Store.UserByID(id)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "user not found"})
		return
	}
	var in struct {
		TempPassword string `json:"temp_password"`
	}
	_ = readJSON(r, &in)
	tempPw := in.TempPassword
	autoGen := false
	if tempPw == "" {
		tempPw = auth.GenerateTempPassword()
		autoGen = true
	} else if err := auth.ValidatePassword(tempPw); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	hash, err := auth.HashPassword(tempPw)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "password hash failed"})
		return
	}
	if err := s.Store.UpdateUserPassword(target.ID, hash, true); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	s.audit(cu, "reset_password", "user", target.ID, target.Username)
	updated, _ := s.Store.UserByID(target.ID)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":                   true,
		"temp_password":        tempPw,
		"auto_generated":       autoGen,
		"must_change_password": true,
		"user":                 publicUser(updated),
	})
}

// updateUserPermissions saves Hippo-style module CRUD + feature toggles for a user.
func (s *Server) updateUserPermissions(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.requireModulePerm(w, cu, "users_permissions", "edit") {
		return
	}
	id := pathID(r)
	target, err := s.Store.UserByID(id)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "user not found"})
		return
	}
	var in struct {
		Role     string                  `json:"role"`
		Preset   string                  `json:"preset"`
		Modules  auth.ModulePermissions  `json:"modules"`
		Features auth.FeaturePermissions `json:"features"`
	}
	if err := readJSON(r, &in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	role := strings.TrimSpace(in.Role)
	if role != "" && !auth.ValidRole(role) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid role"})
		return
	}
	detailed := auth.DetailedPermissions{
		Preset:   strings.TrimSpace(in.Preset),
		Modules:  in.Modules,
		Features: in.Features,
	}
	if err := s.Store.UpdateUserDetailedPermissions(target.ID, role, detailed); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	s.audit(cu, "update_permissions", "user", target.ID, target.Username)
	updated, _ := s.Store.UserByID(target.ID)
	writeJSON(w, http.StatusOK, publicUser(updated))
}

func (s *Server) deleteWorkOrder(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.requireModulePerm(w, cu, "work_orders", "delete") {
		return
	}
	id := pathID(r)
	if err := s.Store.DeleteWorkOrder(id); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	s.audit(cu, "delete", "work_order", id, "")
	writeJSON(w, http.StatusOK, map[string]string{"ok": "true"})
}

func (s *Server) deletePart(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.requireModulePerm(w, cu, "inventory_parts", "delete") {
		return
	}
	id := pathID(r)
	if err := s.Store.DeletePart(id); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	s.audit(cu, "delete", "part", id, "")
	writeJSON(w, http.StatusOK, map[string]string{"ok": "true"})
}
