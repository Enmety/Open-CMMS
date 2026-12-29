package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"open-cmms/internal/analytics"
	"open-cmms/internal/auth"
	"open-cmms/internal/config"
	"open-cmms/internal/models"
	"open-cmms/internal/store"
	"open-cmms/internal/tmpl"
	"open-cmms/web"
)

// AppVersion is the user-facing release label printed at startup.
// Override at link time with: -ldflags "-X open-cmms/internal/httpapi.AppVersion=1.4.1"
var AppVersion = "1.5.0"

const cookieName = "cmms_session"

type Server struct {
	Store            *store.Store
	Secure           bool
	DataDir          string
	ImportsDir       string
	EnabledLanguages []string
	HTTPClient       *http.Client
	mux              *http.ServeMux
	limit            *loginLimiter
}

type ctxUser struct {
	User    models.User
	Pending bool
	Token   string
}

func New(st *store.Store, secureCookies bool, dataDir string) *Server {
	if dataDir == "" {
		dataDir = "./data"
	}
	_ = os.MkdirAll(filepath.Join(dataDir, "photos"), 0o755)
	_ = os.MkdirAll(filepath.Join(dataDir, "files"), 0o755)
	_ = os.MkdirAll(filepath.Join(dataDir, "avatars"), 0o755)
	_ = os.MkdirAll(filepath.Join(dataDir, "pid"), 0o755)
	layout, _ := config.EnsureImportsLayout(dataDir, "")
	s := &Server{Store: st, Secure: secureCookies, DataDir: dataDir, ImportsDir: layout.ImportsDir, mux: http.NewServeMux(), limit: newLoginLimiter()}
	s.routes()
	return s
}

func (s *Server) Handler() http.Handler {
	return s.securityHeaders(s.mux)
}

func (s *Server) securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data: blob:; font-src 'self' data: blob: https://fonts.gstatic.com; style-src 'self' 'unsafe-inline' https://fonts.googleapis.com; script-src 'self'")
		next.ServeHTTP(w, r)
	})
}

func (s *Server) routes() {
	static, _ := fs.Sub(web.FS, "static")
	s.mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(static))))
	s.mux.HandleFunc("GET /{$}", s.serveIndex)
	s.mux.HandleFunc("GET /index.html", s.serveIndex)
	s.mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	s.mux.HandleFunc("GET /api/version", s.getVersion)

	s.mux.HandleFunc("POST /api/auth/login", s.login)
	s.mux.HandleFunc("GET /api/auth/login-hint", s.loginHint)
	s.mux.HandleFunc("POST /api/auth/totp", s.verifyTOTP)
	s.mux.HandleFunc("POST /api/auth/logout", s.logout)
	s.mux.HandleFunc("POST /api/auth/change-password", s.changePassword)
	s.mux.HandleFunc("GET /api/me", s.me)
	s.mux.HandleFunc("POST /api/auth/totp/setup", s.totpSetup)
	s.mux.HandleFunc("POST /api/auth/totp/confirm", s.totpConfirm)
	s.mux.HandleFunc("POST /api/auth/totp/disable", s.totpDisable)

	s.mux.HandleFunc("GET /api/locations", s.auth(s.listLocations))
	s.mux.HandleFunc("POST /api/locations", s.auth(s.createLocation))
	s.mux.HandleFunc("PUT /api/locations/{id}", s.auth(s.updateLocation))
	s.mux.HandleFunc("DELETE /api/locations/{id}", s.auth(s.deleteLocation))
	s.mux.HandleFunc("GET /api/vendors", s.auth(s.listVendors))
	s.mux.HandleFunc("POST /api/vendors", s.auth(s.createVendor))
	s.mux.HandleFunc("PUT /api/vendors/{id}", s.auth(s.updateVendor))
	s.mux.HandleFunc("DELETE /api/vendors/{id}", s.auth(s.deleteVendor))
	s.mux.HandleFunc("GET /api/requests", s.auth(s.listRequests))
	s.mux.HandleFunc("POST /api/requests", s.auth(s.createRequest))
	s.mux.HandleFunc("POST /api/requests/{id}/approve", s.auth(s.approveRequest))
	s.mux.HandleFunc("POST /api/requests/{id}/decline", s.auth(s.declineRequest))
	s.mux.HandleFunc("GET /api/meters", s.auth(s.listMeters))
	s.mux.HandleFunc("POST /api/meters", s.auth(s.createMeter))
	s.mux.HandleFunc("PUT /api/meters/{id}", s.auth(s.updateMeter))
	s.mux.HandleFunc("DELETE /api/meters/{id}", s.auth(s.deleteMeter))
	s.mux.HandleFunc("GET /api/meters/{id}/readings", s.auth(s.listMeterReadings))
	s.mux.HandleFunc("POST /api/meters/{id}/readings", s.auth(s.createMeterReading))
	s.mux.HandleFunc("GET /api/categories", s.auth(s.listCategories))
	s.mux.HandleFunc("POST /api/categories", s.auth(s.createCategory))
	s.mux.HandleFunc("PUT /api/categories/{id}", s.auth(s.updateCategory))
	s.mux.HandleFunc("DELETE /api/categories/{id}", s.auth(s.deleteCategory))
	s.mux.HandleFunc("GET /api/files", s.auth(s.listFiles))
	s.mux.HandleFunc("POST /api/files", s.auth(s.uploadFile))
	s.mux.HandleFunc("GET /api/files/{id}/file", s.auth(s.fileContent))
	s.mux.HandleFunc("DELETE /api/files/{id}", s.auth(s.deleteFile))
	s.mux.HandleFunc("POST /api/users/{id}/avatar", s.auth(s.setUserAvatar))
	s.mux.HandleFunc("GET /api/avatars/{filename}", s.auth(s.serveAvatar))
	s.mux.HandleFunc("GET /api/assets", s.auth(s.listAssets))
	s.mux.HandleFunc("POST /api/assets", s.auth(s.createAsset))
	s.mux.HandleFunc("PUT /api/assets/{id}", s.auth(s.updateAsset))
	s.mux.HandleFunc("DELETE /api/assets/{id}", s.auth(s.deleteAsset))
	s.mux.HandleFunc("GET /api/assets/{id}", s.auth(s.getAsset))
	s.mux.HandleFunc("GET /api/work-orders", s.auth(s.listWorkOrders))
	s.mux.HandleFunc("POST /api/work-orders", s.auth(s.createWorkOrder))
	s.mux.HandleFunc("PUT /api/work-orders/{id}", s.auth(s.updateWorkOrder))
	s.mux.HandleFunc("DELETE /api/work-orders/{id}", s.auth(s.deleteWorkOrder))
	s.mux.HandleFunc("GET /api/pm-schedules", s.auth(s.listPMs))
	s.mux.HandleFunc("POST /api/pm-schedules", s.auth(s.createPM))
	s.mux.HandleFunc("PUT /api/pm-schedules/{id}", s.auth(s.updatePM))
	s.mux.HandleFunc("DELETE /api/pm-schedules/{id}", s.auth(s.deletePM))
	s.mux.HandleFunc("POST /api/pm-schedules/{id}/approve", s.auth(s.approvePM))
	s.mux.HandleFunc("POST /api/pm-schedules/{id}/complete-inspect", s.auth(s.completeInspect))
	s.mux.HandleFunc("GET /api/parts", s.auth(s.listParts))
	s.mux.HandleFunc("POST /api/parts", s.auth(s.createPart))
	s.mux.HandleFunc("PUT /api/parts/{id}", s.auth(s.updatePart))
	s.mux.HandleFunc("DELETE /api/parts/{id}", s.auth(s.deletePart))
	s.mux.HandleFunc("GET /api/part-usages", s.auth(s.listUsages))
	s.mux.HandleFunc("POST /api/part-usages", s.auth(s.createUsage))
	s.mux.HandleFunc("GET /api/custom-fields", s.auth(s.listCustomFields))
	s.mux.HandleFunc("POST /api/custom-fields", s.auth(s.createCustomField))
	s.mux.HandleFunc("PUT /api/custom-fields/{id}", s.auth(s.updateCustomField))
	s.mux.HandleFunc("POST /api/custom-fields/reorder", s.auth(s.reorderCustomFields))
	s.mux.HandleFunc("GET /api/analytics", s.auth(s.getAnalytics))
	s.mux.HandleFunc("GET /api/users", s.auth(s.listUsers))
	s.mux.HandleFunc("POST /api/users", s.auth(s.createUser))
	s.mux.HandleFunc("PUT /api/users/{id}", s.auth(s.updateUser))
	s.mux.HandleFunc("PUT /api/users/{id}/permissions", s.auth(s.updateUserPermissions))
	s.mux.HandleFunc("POST /api/users/{id}/reset-password", s.auth(s.resetUserPassword))
	s.mux.HandleFunc("GET /api/audit", s.auth(s.listAudit))
	s.mux.HandleFunc("GET /api/tokens", s.auth(s.listTokens))
	s.mux.HandleFunc("POST /api/tokens", s.auth(s.createToken))
	s.mux.HandleFunc("DELETE /api/tokens/{id}", s.auth(s.deleteToken))
	s.mux.HandleFunc("GET /api/layout", s.auth(s.getLayout))
	s.mux.HandleFunc("PUT /api/layout", s.auth(s.putLayout))
	s.mux.HandleFunc("GET /api/export/assets.csv", s.auth(s.exportAssets))
	s.mux.HandleFunc("GET /api/export/work-orders.csv", s.auth(s.exportWorkOrders))
	s.mux.HandleFunc("GET /api/export/parts.csv", s.auth(s.exportParts))
	s.mux.HandleFunc("GET /api/templates/export", s.auth(s.exportTemplate))
	s.mux.HandleFunc("GET /api/templates/starter", s.auth(s.starterTemplate))
	s.mux.HandleFunc("POST /api/templates/import", s.auth(s.importTemplate))
	s.mux.HandleFunc("GET /api/templates/homestead", s.auth(s.homesteadTemplate))
	s.mux.HandleFunc("POST /api/templates/homestead/apply", s.auth(s.applyHomesteadTemplate))
	s.mux.HandleFunc("GET /api/locales", s.listLocales)
	s.mux.HandleFunc("GET /api/locales/{file}", s.getLocale)
	s.mux.HandleFunc("GET /api/campus", s.auth(s.getCampus))
	s.mux.HandleFunc("PUT /api/workspace", s.auth(s.putWorkspace))
	s.mux.HandleFunc("POST /api/workspace/reset", s.auth(s.resetWorkspace))
	s.mux.HandleFunc("POST /api/workspace/wizard", s.auth(s.completeWizard))
	s.mux.HandleFunc("GET /api/print/template", s.auth(s.getPrintTemplate))
	s.mux.HandleFunc("PUT /api/print/template", s.auth(s.putPrintTemplate))
	s.mux.HandleFunc("GET /api/print/template/export", s.auth(s.exportPrintTemplate))
	s.mux.HandleFunc("GET /api/print/template/schema", s.auth(s.printTemplateSchema))
	s.mux.HandleFunc("POST /api/print/template/import", s.auth(s.importPrintTemplate))
	s.mux.HandleFunc("GET /api/print/work-orders/{id}", s.auth(s.printWorkOrder))
	s.mux.HandleFunc("GET /api/print/kpis", s.auth(s.printKPIs))
	s.mux.HandleFunc("POST /api/backup/export", s.auth(s.exportBackup))
	s.mux.HandleFunc("POST /api/backup/restore", s.auth(s.restoreBackup))
	s.mux.HandleFunc("GET /api/photos", s.auth(s.listPhotos))
	s.mux.HandleFunc("POST /api/photos", s.auth(s.uploadPhoto))
	s.mux.HandleFunc("PUT /api/photos/{id}", s.auth(s.updatePhoto))
	s.mux.HandleFunc("GET /api/photos/{id}/file", s.auth(s.photoFile))
	s.mux.HandleFunc("GET /api/pid/diagrams", s.auth(s.listPIDDiagrams))
	s.mux.HandleFunc("POST /api/pid/diagrams", s.auth(s.createPIDDiagram))
	s.mux.HandleFunc("GET /api/pid/diagrams/{id}", s.auth(s.getPIDDiagram))
	s.mux.HandleFunc("PUT /api/pid/diagrams/{id}", s.auth(s.updatePIDDiagram))
	s.mux.HandleFunc("DELETE /api/pid/diagrams/{id}", s.auth(s.deletePIDDiagram))
	s.mux.HandleFunc("POST /api/pid/diagrams/{id}/image", s.auth(s.uploadPIDDiagramImage))
	s.mux.HandleFunc("GET /api/pid/diagrams/{id}/image", s.auth(s.servePIDDiagramImage))
	s.mux.HandleFunc("POST /api/pid/diagrams/{id}/components", s.auth(s.createPIDComponent))
	s.mux.HandleFunc("GET /api/pid/components/{id}", s.auth(s.getPIDComponent))
	s.mux.HandleFunc("PUT /api/pid/components/{id}", s.auth(s.updatePIDComponent))
	s.mux.HandleFunc("DELETE /api/pid/components/{id}", s.auth(s.deletePIDComponent))
	s.mux.HandleFunc("POST /api/pid/components/{id}/state-logs", s.auth(s.createPIDStateLog))
	s.mux.HandleFunc("POST /api/pid/components/{id}/work-orders", s.auth(s.linkOrCreatePIDWorkOrder))
	s.mux.HandleFunc("DELETE /api/pid/components/{id}/work-orders/{woId}", s.auth(s.unlinkPIDWorkOrder))
	s.mux.HandleFunc("GET /api/work-orders/{id}/pid-components", s.auth(s.listWorkOrderPIDComponents))
	s.mux.HandleFunc("GET /api/pid/work-order-links", s.auth(s.listAllPIDWorkOrderLinks))

	s.mux.HandleFunc("GET /api/loto/lists", s.auth(s.listLOTOLists))
	s.mux.HandleFunc("POST /api/loto/lists", s.auth(s.createLOTOList))
	s.mux.HandleFunc("GET /api/loto/lists/{id}", s.auth(s.getLOTOList))
	s.mux.HandleFunc("PUT /api/loto/lists/{id}", s.auth(s.updateLOTOList))
	s.mux.HandleFunc("DELETE /api/loto/lists/{id}", s.auth(s.deleteLOTOList))
	s.mux.HandleFunc("POST /api/loto/lists/{id}/points", s.auth(s.addLOTOPoint))
	s.mux.HandleFunc("POST /api/loto/lists/{id}/work-orders", s.auth(s.linkLOTOWorkOrder))
	s.mux.HandleFunc("DELETE /api/loto/lists/{id}/work-orders/{woId}", s.auth(s.unlinkLOTOWorkOrder))
	s.mux.HandleFunc("POST /api/loto/points/{id}/logs", s.auth(s.recordLOTOPointChange))
	s.mux.HandleFunc("DELETE /api/loto/points/{id}", s.auth(s.deleteLOTOPoint))
	s.mux.HandleFunc("GET /api/work-orders/{id}/loto-lists", s.auth(s.listWorkOrderLOTOLists))
	s.mux.HandleFunc("GET /api/loto/work-order-links", s.auth(s.listAllLOTOWorkOrderLinks))

	s.mux.HandleFunc("GET /api/pid/diagrams/{id}/export", s.auth(s.exportPIDDiagram))
	s.mux.HandleFunc("POST /api/pid/import", s.auth(s.importPIDDiagram))

	
	s.mux.HandleFunc("GET /api/storage/info", s.auth(s.getStorageInfo))
	s.mux.HandleFunc("POST /api/storage/open-imports", s.auth(s.openImportsFolder))
	s.mux.HandleFunc("GET /api/assignees", s.auth(s.listAssignees))
	s.mux.HandleFunc("GET /api/integrations/messaging", s.auth(s.getMessagingConfig))
	s.mux.HandleFunc("PUT /api/integrations/messaging", s.auth(s.putMessagingConfig))
	s.mux.HandleFunc("POST /api/integrations/messaging/test", s.auth(s.testMessaging))
	s.mux.HandleFunc("POST /api/integrations/messaging/share-kpi", s.auth(s.shareKPIToMessaging))
	s.mux.HandleFunc("GET /api/integrations/teams", s.auth(s.getMessagingConfig))
	s.mux.HandleFunc("PUT /api/integrations/teams", s.auth(s.putMessagingConfig))
	s.mux.HandleFunc("POST /api/integrations/teams/test", s.auth(s.testMessaging))
	s.mux.HandleFunc("POST /api/integrations/teams/share-kpi", s.auth(s.shareKPIToMessaging))
	s.mux.HandleFunc("GET /api/integrations/unifi", s.auth(s.getUniFiConfig))
	s.mux.HandleFunc("PUT /api/integrations/unifi", s.auth(s.putUniFiConfig))
	s.mux.HandleFunc("POST /api/integrations/unifi/scan", s.auth(s.scanUniFi))
	s.mux.HandleFunc("POST /api/integrations/unifi/demo-scan", s.auth(s.demoScanUniFi))
	s.mux.HandleFunc("POST /api/integrations/unifi/import", s.auth(s.importUniFi))
	s.mux.HandleFunc("POST /api/integrations/unifi/health-check", s.auth(s.healthCheckUniFi))

	// Universal Import Center
	s.mux.HandleFunc("POST /api/import/preview", s.auth(s.importPreview))
	s.mux.HandleFunc("POST /api/import/commit", s.auth(s.importCommit))
	s.mux.HandleFunc("POST /api/import/bulk", s.auth(s.importBulk))
	s.mux.HandleFunc("GET /api/import/template", s.auth(s.importStarterTemplate))

	// Master Directory / HR Sync
	s.mux.HandleFunc("GET /api/directory/settings", s.auth(s.getDirectorySettings))
	s.mux.HandleFunc("PUT /api/directory/settings", s.auth(s.putDirectorySettings))
	s.mux.HandleFunc("POST /api/directory/pull", s.auth(s.directoryPull))
	s.mux.HandleFunc("POST /api/directory/demo", s.auth(s.directoryDemoPull))
	s.mux.HandleFunc("POST /api/directory/sync/preview", s.auth(s.directorySyncPreview))
	s.mux.HandleFunc("POST /api/directory/sync/commit", s.auth(s.directorySyncCommit))

	// SCIM 2.0 provisioning
	s.mux.HandleFunc("GET /scim/v2/ServiceProviderConfig", s.scimAuth(s.scimServiceProviderConfig))
	s.mux.HandleFunc("GET /scim/v2/Schemas", s.scimAuth(s.scimSchemas))
	s.mux.HandleFunc("GET /scim/v2/Users", s.scimAuth(s.scimListUsers))
	s.mux.HandleFunc("POST /scim/v2/Users", s.scimAuth(s.scimCreateUser))
	s.mux.HandleFunc("GET /scim/v2/Users/{id}", s.scimAuth(s.scimGetUser))
	s.mux.HandleFunc("PUT /scim/v2/Users/{id}", s.scimAuth(s.scimReplaceUser))
	s.mux.HandleFunc("DELETE /scim/v2/Users/{id}", s.scimAuth(s.scimDeleteUser))

	s.mux.HandleFunc("GET /api/v1/openapi.yaml", s.openAPI)
	s.mux.HandleFunc("GET /api/v1/locations", s.tokenAuth(s.listLocations))
	s.mux.HandleFunc("GET /api/v1/assets", s.tokenAuth(s.listAssets))
	s.mux.HandleFunc("GET /api/v1/work-orders", s.tokenAuth(s.listWorkOrders))
	s.mux.HandleFunc("GET /api/v1/pm-schedules", s.tokenAuth(s.listPMs))
	s.mux.HandleFunc("GET /api/v1/parts", s.tokenAuth(s.listParts))
	s.mux.HandleFunc("GET /api/v1/analytics", s.tokenAuth(s.getAnalytics))
}

func (s *Server) serveIndex(w http.ResponseWriter, r *http.Request) {
	b, err := web.FS.ReadFile("static/index.html")
	if err != nil {
		http.Error(w, "ui missing", 500)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(b)
}

func (s *Server) openAPI(w http.ResponseWriter, r *http.Request) {
	b, err := web.FS.ReadFile("openapi.yaml")
	if err != nil {
		http.Error(w, "openapi missing", 500)
		return
	}
	w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
	_, _ = w.Write(b)
}

type authed func(http.ResponseWriter, *http.Request, ctxUser)

func (s *Server) auth(next authed) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cu, err := s.currentUser(r)
		if err != nil || cu.Pending {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "login required"})
			return
		}
		if !cu.User.LoginEnabled || !cu.User.DetailedPermissions.Features.EnableLogin {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "Login is disabled for this account. Contact an administrator."})
			return
		}
		if !cu.User.Permissions.ViewAssets && !auth.IsAdminRole(cu.User.Role) && !s.hasModulePerm(cu.User, "work_orders", "view") && !s.hasModulePerm(cu.User, "assets_floorplan", "view") {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "missing view permission"})
			return
		}
		next(w, r, cu)
	}
}

func (s *Server) tokenAuth(next authed) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		raw := bearer(r)
		if raw == "" {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "api token required"})
			return
		}
		if _, err := s.Store.LookupAPIToken(auth.HashToken(raw)); err != nil {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid api token"})
			return
		}
		next(w, r, ctxUser{})
	}
}

func (s *Server) currentUser(r *http.Request) (ctxUser, error) {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return ctxUser{}, err
	}
	if c.Value == "" {
		return ctxUser{}, http.ErrNoCookie
	}
	u, pending, err := s.Store.SessionUser(auth.HashToken(c.Value))
	if err != nil {
		return ctxUser{}, err
	}
	return ctxUser{User: u, Pending: pending, Token: c.Value}, nil
}

func (s *Server) setSessionCookie(w http.ResponseWriter, token string, hours int) {
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   s.Secure,
		MaxAge:   hours * 3600,
	})
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	if !s.limit.allow(clientIP(r.RemoteAddr)) {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "too many login attempts"})
		return
	}
	var in struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := readJSON(r, &in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	u, err := s.Store.UserByUsername(strings.TrimSpace(in.Username))
	if err != nil || !auth.VerifyPassword(in.Password, u.PasswordHash) {
		_ = s.Store.Audit(nil, in.Username, "login_failed", "session", "", "invalid credentials")
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid credentials"})
		return
	}
	if !u.LoginEnabled || !u.DetailedPermissions.Features.EnableLogin {
		_ = s.Store.Audit(&u.ID, u.Username, "login_blocked", "session", "", "login disabled")
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Login is disabled for this account. Contact an administrator."})
		return
	}
	token, err := auth.RandomToken(32)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "token"})
		return
	}
	pending := u.TOTPEnabled
	if err := s.Store.CreateSession(u.ID, auth.HashToken(token), pending, 12); err != nil {
		writeJSON(w, 500, map[string]string{"error": "session"})
		return
	}
	s.setSessionCookie(w, token, 12)
	if pending {
		writeJSON(w, http.StatusOK, map[string]any{"need_totp": true})
		return
	}
	_ = s.Store.Audit(&u.ID, u.Username, "login", "session", "", "password login")
	writeJSON(w, http.StatusOK, map[string]any{"need_totp": false, "must_change_password": u.MustChangePassword, "user": publicUser(u)})
}

func (s *Server) verifyTOTP(w http.ResponseWriter, r *http.Request) {
	cu, err := s.currentUser(r)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "login required"})
		return
	}
	var in struct {
		Code string `json:"code"`
	}
	if err := readJSON(r, &in); err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid json"})
		return
	}
	if !cu.User.TOTPEnabled || !auth.ValidateTOTP(strings.TrimSpace(in.Code), cu.User.TOTPSecret) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid totp"})
		return
	}
	if err := s.Store.PromoteSession(auth.HashToken(cu.Token)); err != nil {
		writeJSON(w, 500, map[string]string{"error": "session"})
		return
	}
	_ = s.Store.Audit(&cu.User.ID, cu.User.Username, "login", "session", "", "totp verified")
	writeJSON(w, http.StatusOK, map[string]any{"user": publicUser(cu.User)})
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(cookieName); err == nil {
		_ = s.Store.DeleteSession(auth.HashToken(c.Value))
	}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: "", Path: "/", MaxAge: -1, HttpOnly: true})
	writeJSON(w, http.StatusOK, map[string]string{"ok": "true"})
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	cu, err := s.currentUser(r)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "login required"})
		return
	}
	if !cu.User.LoginEnabled || !cu.User.DetailedPermissions.Features.EnableLogin {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Login is disabled for this account. Contact an administrator."})
		return
	}
	if cu.Pending {
		writeJSON(w, http.StatusOK, map[string]any{"need_totp": true})
		return
	}
	locs, _ := s.Store.ListLocations()
	assets, _ := s.Store.ListAssets()
	writeJSON(w, http.StatusOK, map[string]any{
		"user":                 publicUser(cu.User),
		"must_change_password": cu.User.MustChangePassword,
		"org_name":          s.Store.Setting("org_name", "Sample Facility"),
		"theme":             s.Store.Setting("theme", "bright"),
		"wizard_completed":  s.wizardCompleted(),
		"location_count":    len(locs),
		"asset_count":       len(assets),
	})
}

func (s *Server) wizardCompleted() bool {
	if s.Store.Setting("wizard_completed", "") == "1" || s.Store.Setting("sample_cleared", "") == "1" || s.Store.Setting("user_content", "") == "1" {
		return true
	}
	return false
}

func (s *Server) completeWizard(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if err := s.Store.SetSetting("wizard_completed", "1"); err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	s.audit(cu, "update", "workspace", 0, "wizard completed")
	writeJSON(w, 200, map[string]bool{"wizard_completed": true})
}

func (s *Server) markUserContent() {
	_ = s.Store.SetSetting("user_content", "1")
}

func (s *Server) totpSetup(w http.ResponseWriter, r *http.Request) {
	cu, err := s.currentUser(r)
	if err != nil || cu.Pending {
		writeJSON(w, 401, map[string]string{"error": "login required"})
		return
	}
	secret, url, err := auth.NewTOTPSecret("OpenSourceCMMS", cu.User.Username)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "totp"})
		return
	}
	if err := s.Store.SetTOTP(cu.User.ID, secret, false); err != nil {
		writeJSON(w, 500, map[string]string{"error": "save"})
		return
	}
	_ = s.Store.Audit(&cu.User.ID, cu.User.Username, "totp_setup", "user", strconv.FormatInt(cu.User.ID, 10), "secret issued")
	writeJSON(w, 200, map[string]string{"secret": secret, "otpauth_url": url})
}

func (s *Server) totpConfirm(w http.ResponseWriter, r *http.Request) {
	cu, err := s.currentUser(r)
	if err != nil || cu.Pending {
		writeJSON(w, 401, map[string]string{"error": "login required"})
		return
	}
	var in struct {
		Code string `json:"code"`
	}
	_ = readJSON(r, &in)
	u, _ := s.Store.UserByID(cu.User.ID)
	if u.TOTPSecret == "" || !auth.ValidateTOTP(strings.TrimSpace(in.Code), u.TOTPSecret) {
		writeJSON(w, 400, map[string]string{"error": "invalid totp"})
		return
	}
	_ = s.Store.SetTOTP(u.ID, u.TOTPSecret, true)
	_ = s.Store.Audit(&u.ID, u.Username, "totp_enable", "user", strconv.FormatInt(u.ID, 10), "2FA enabled")
	writeJSON(w, 200, map[string]any{"totp_enabled": true})
}

func (s *Server) totpDisable(w http.ResponseWriter, r *http.Request) {
	cu, err := s.currentUser(r)
	if err != nil || cu.Pending {
		writeJSON(w, 401, map[string]string{"error": "login required"})
		return
	}
	_ = s.Store.SetTOTP(cu.User.ID, "", false)
	_ = s.Store.Audit(&cu.User.ID, cu.User.Username, "totp_disable", "user", strconv.FormatInt(cu.User.ID, 10), "2FA disabled")
	writeJSON(w, 200, map[string]any{"totp_enabled": false})
}

func (s *Server) listLocations(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	v, err := s.Store.ListLocations()
	writeList(w, v, err)
}
func (s *Server) createLocation(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.requireAdmin(w, cu) {
		return
	}
	var in models.Location
	if err := readJSON(r, &in); err != nil || strings.TrimSpace(in.Name) == "" {
		writeJSON(w, 400, map[string]string{"error": "name required"})
		return
	}
	out, err := s.Store.CreateLocation(in)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	s.markUserContent()
	s.audit(cu, "create", "location", out.ID, out.Name)
	writeJSON(w, 201, out)
}
func (s *Server) updateLocation(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.requireAdmin(w, cu) {
		return
	}
	var in models.Location
	_ = readJSON(r, &in)
	in.ID = pathID(r)
	if err := s.Store.UpdateLocation(in); err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	s.audit(cu, "update", "location", in.ID, in.Name)
	writeJSON(w, 200, in)
}

func (s *Server) listVendors(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	v, err := s.Store.ListVendors()
	writeList(w, v, err)
}
func (s *Server) createVendor(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.requireAdmin(w, cu) {
		return
	}
	var in models.Vendor
	if err := readJSON(r, &in); err != nil || in.Name == "" {
		writeJSON(w, 400, map[string]string{"error": "name required"})
		return
	}
	out, err := s.Store.CreateVendor(in)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	s.audit(cu, "create", "vendor", out.ID, out.Name)
	writeJSON(w, 201, out)
}

func (s *Server) listAssets(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	v, err := s.Store.ListAssets()
	writeList(w, v, err)
}
func (s *Server) getAsset(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	a, err := s.Store.AssetByID(pathID(r))
	if err != nil {
		writeJSON(w, 404, map[string]string{"error": "not found"})
		return
	}
	wos, _ := s.Store.ListWorkOrders()
	history := []models.WorkOrder{}
	for _, wo := range wos {
		if wo.AssetID != nil && *wo.AssetID == a.ID {
			history = append(history, wo)
		}
	}
	writeJSON(w, 200, map[string]any{"asset": a, "history": history})
}
var validWorkOrderPriorities = map[string]struct{}{
	"low":      {},
	"normal":   {},
	"medium":   {},
	"high":     {},
	"critical": {},
}

func sanitizeWorkOrderPriority(p string) (string, error) {
	p = strings.TrimSpace(strings.ToLower(p))
	if p == "" {
		return "normal", nil
	}
	if _, ok := validWorkOrderPriorities[p]; !ok {
		return "", fmt.Errorf("invalid priority: must be one of low, normal, medium, high, critical")
	}
	return p, nil
}

func friendlyAssetStoreError(err error) string {
	if err == nil {
		return ""
	}
	msg := err.Error()
	if strings.Contains(msg, "FOREIGN KEY constraint failed") {
		return "location not found"
	}
	return msg
}

func (s *Server) createAsset(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.requireModulePerm(w, cu, "assets_floorplan", "add") {
		return
	}
	var in models.Asset
	if err := readJSON(r, &in); err != nil || strings.TrimSpace(in.Name) == "" {
		writeJSON(w, 400, map[string]string{"error": "name required"})
		return
	}
	in.Name = strings.TrimSpace(in.Name)
	out, err := s.Store.CreateAsset(in)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": friendlyAssetStoreError(err)})
		return
	}
	s.markUserContent()
	s.audit(cu, "create", "asset", out.ID, out.Name)
	writeJSON(w, 201, out)
}
func (s *Server) updateAsset(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.requireModulePerm(w, cu, "assets_floorplan", "edit") {
		return
	}
	var in models.Asset
	if err := readJSON(r, &in); err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid json"})
		return
	}
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" {
		writeJSON(w, 400, map[string]string{"error": "name required"})
		return
	}
	in.ID = pathID(r)
	if err := s.Store.UpdateAsset(in); err != nil {
		writeJSON(w, 400, map[string]string{"error": friendlyAssetStoreError(err)})
		return
	}
	s.audit(cu, "update", "asset", in.ID, in.Name)
	writeJSON(w, 200, in)
}

func (s *Server) listWorkOrders(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	v, err := s.Store.ListWorkOrders()
	writeList(w, v, err)
}
func (s *Server) createWorkOrder(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.hasModulePerm(cu.User, "work_orders", "add") && !s.hasFeaturePerm(cu.User, "submit_wo_requests") {
		writeJSON(w, 403, map[string]string{"error": "permission denied: work_orders.add"})
		return
	}
	var in models.WorkOrder
	if err := readJSON(r, &in); err != nil || strings.TrimSpace(in.Title) == "" {
		writeJSON(w, 400, map[string]string{"error": "title required"})
		return
	}
	in.Title = strings.TrimSpace(in.Title)
	prio, err := sanitizeWorkOrderPriority(in.Priority)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	in.Priority = prio
	out, err := s.Store.CreateWorkOrder(in)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	s.audit(cu, "create", "work_order", out.ID, out.Number)
	s.maybePushWorkOrderAsync(r, out, true, nil)
	writeJSON(w, 201, out)
}
func (s *Server) updateWorkOrder(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.hasModulePerm(cu.User, "work_orders", "edit") && !s.hasFeaturePerm(cu.User, "assign_close_wos") {
		writeJSON(w, 403, map[string]string{"error": "permission denied: work_orders.edit"})
		return
	}
	var in models.WorkOrder
	_ = readJSON(r, &in)
	in.ID = pathID(r)
	existing, err := s.Store.WorkOrderByID(in.ID)
	if err != nil {
		writeJSON(w, 404, map[string]string{"error": "not found"})
		return
	}
	if in.Number == "" {
		in.Number = existing.Number
	}
	if strings.TrimSpace(in.Priority) == "" {
		in.Priority = existing.Priority
	} else {
		prio, err := sanitizeWorkOrderPriority(in.Priority)
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		in.Priority = prio
	}
	if err := s.Store.UpdateWorkOrder(in); err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	s.audit(cu, "update", "work_order", in.ID, in.Status)
	s.maybePushWorkOrderAsync(r, in, false, existing.AssigneeID)
	writeJSON(w, 200, in)
}

func (s *Server) listPMs(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	v, err := s.Store.ListPMSchedules()
	writeList(w, v, err)
}
// maxPMIntervalDays keeps next_due inside sane calendar dates (about 100 years).
const maxPMIntervalDays = 36500

func (s *Server) createPM(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.requireModulePerm(w, cu, "pm_schedules", "add") {
		return
	}
	var in models.PMSchedule
	if err := readJSON(r, &in); err != nil || strings.TrimSpace(in.Name) == "" {
		writeJSON(w, 400, map[string]string{"error": "name required"})
		return
	}
	in.Name = strings.TrimSpace(in.Name)
	if in.IntervalDays < 0 {
		writeJSON(w, 400, map[string]string{"error": "interval_days must be positive"})
		return
	}
	if in.IntervalDays > maxPMIntervalDays {
		writeJSON(w, 400, map[string]string{"error": "interval_days must be 36500 or less"})
		return
	}
	in.InspectFirst = true
	out, err := s.Store.CreatePM(in)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	s.audit(cu, "create", "pm_schedule", out.ID, out.Name)
	writeJSON(w, 201, out)
}
func (s *Server) updatePM(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.requireModulePerm(w, cu, "pm_schedules", "edit") {
		return
	}
	var in models.PMSchedule
	_ = readJSON(r, &in)
	in.ID = pathID(r)
	existing, err := s.Store.PMByID(in.ID)
	if err != nil {
		writeJSON(w, 404, map[string]string{"error": "not found"})
		return
	}
	if in.Name == "" {
		in.Name = existing.Name
	}
	if in.IntervalDays < 0 {
		writeJSON(w, 400, map[string]string{"error": "interval_days must be positive"})
		return
	}
	if in.IntervalDays > maxPMIntervalDays {
		writeJSON(w, 400, map[string]string{"error": "interval_days must be 36500 or less"})
		return
	}
	if in.IntervalDays == 0 {
		in.IntervalDays = existing.IntervalDays
	}
	explicitNext := in.NextDue != "" && in.NextDue != existing.NextDue
	if in.IntervalDays != existing.IntervalDays && !explicitNext {
		in.NextDue = time.Now().UTC().AddDate(0, 0, in.IntervalDays).Format("2006-01-02")
	} else if in.NextDue == "" {
		in.NextDue = existing.NextDue
	}
	if in.Checklist == nil {
		in.Checklist = existing.Checklist
	}
	if in.AssetID == nil {
		in.AssetID = existing.AssetID
	}
	if in.LocationID == nil {
		in.LocationID = existing.LocationID
	}
	if in.WearNotes == "" {
		in.WearNotes = existing.WearNotes
	}
	if in.LastInspected == "" {
		in.LastInspected = existing.LastInspected
	}
	in.Approved = existing.Approved || in.Approved
	in.InspectFirst = existing.InspectFirst || in.InspectFirst
	if err := s.Store.UpdatePM(in); err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	out, _ := s.Store.PMByID(in.ID)
	s.audit(cu, "update", "pm_schedule", in.ID, in.Name)
	writeJSON(w, 200, out)
}
func (s *Server) approvePM(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !cu.User.Permissions.ApprovePMs {
		writeJSON(w, 403, map[string]string{"error": "missing approve_pms"})
		return
	}
	p, err := s.Store.PMByID(pathID(r))
	if err != nil {
		writeJSON(w, 404, map[string]string{"error": "not found"})
		return
	}
	p.Approved = true
	_ = s.Store.UpdatePM(p)
	s.audit(cu, "approve", "pm_schedule", p.ID, p.Name)
	writeJSON(w, 200, p)
}
func (s *Server) completeInspect(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !cu.User.Permissions.ManageWorkOrders {
		writeJSON(w, 403, map[string]string{"error": "missing manage_work_orders"})
		return
	}
	p, err := s.Store.PMByID(pathID(r))
	if err != nil {
		writeJSON(w, 404, map[string]string{"error": "not found"})
		return
	}
	var in struct {
		Finding      string `json:"finding"`
		IntervalDays int    `json:"interval_days"`
		Replace      bool   `json:"replace"`
	}
	_ = readJSON(r, &in)
	if in.IntervalDays > maxPMIntervalDays {
		writeJSON(w, 400, map[string]string{"error": "interval_days must be 36500 or less"})
		return
	}
	if in.IntervalDays > 0 {
		p.IntervalDays = in.IntervalDays
	}
	p.WearNotes = in.Finding
	p.LastInspected = time.Now().UTC().Format("2006-01-02")
	p.NextDue = time.Now().UTC().Add(time.Duration(p.IntervalDays) * 24 * time.Hour).Format("2006-01-02")
	_ = s.Store.UpdatePM(p)
	title := "Inspect: " + p.Name
	if in.Replace {
		title = "Replace after inspect: " + p.Name
	}
	wo, _ := s.Store.CreateWorkOrder(models.WorkOrder{
		Title: title, AssetID: p.AssetID, LocationID: p.LocationID, IsPM: true, PMScheduleID: &p.ID,
		InspectFirst: true, Status: "done", InspectionNotes: in.Finding, Description: "Inspect-first PM completion",
	})
	s.audit(cu, "inspect", "pm_schedule", p.ID, in.Finding)
	writeJSON(w, 200, map[string]any{"pm": p, "work_order": wo})
}

func (s *Server) listParts(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	v, err := s.Store.ListParts()
	writeList(w, v, err)
}
func (s *Server) createPart(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !cu.User.Permissions.ManageWorkOrders {
		writeJSON(w, 403, map[string]string{"error": "forbidden"})
		return
	}
	var in models.Part
	if err := readJSON(r, &in); err != nil || in.Name == "" {
		writeJSON(w, 400, map[string]string{"error": "name required"})
		return
	}
	out, err := s.Store.CreatePart(in)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	s.audit(cu, "create", "part", out.ID, out.Name)
	writeJSON(w, 201, out)
}
func (s *Server) updatePart(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !cu.User.Permissions.ManageWorkOrders {
		writeJSON(w, 403, map[string]string{"error": "forbidden"})
		return
	}
	var in models.Part
	_ = readJSON(r, &in)
	in.ID = pathID(r)
	_ = s.Store.UpdatePart(in)
	s.audit(cu, "update", "part", in.ID, in.Name)
	writeJSON(w, 200, in)
}
func (s *Server) listUsages(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	v, err := s.Store.ListPartUsages()
	writeList(w, v, err)
}
func (s *Server) createUsage(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !cu.User.Permissions.ManageWorkOrders {
		writeJSON(w, 403, map[string]string{"error": "forbidden"})
		return
	}
	var in models.PartUsage
	if err := readJSON(r, &in); err != nil || in.PartID == 0 {
		writeJSON(w, 400, map[string]string{"error": "part_id required"})
		return
	}
	out, err := s.Store.CreatePartUsage(in)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	s.audit(cu, "create", "part_usage", out.ID, "")
	writeJSON(w, 201, out)
}

func (s *Server) listCustomFields(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	v, err := s.Store.ListCustomFieldDefs(r.URL.Query().Get("entity"))
	writeList(w, v, err)
}
func (s *Server) createCustomField(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !cu.User.Permissions.EditCustomFields {
		writeJSON(w, 403, map[string]string{"error": "missing edit_custom_fields"})
		return
	}
	var in models.CustomFieldDef
	if err := readJSON(r, &in); err != nil || in.Label == "" || (in.Entity != "asset" && in.Entity != "work_order") {
		writeJSON(w, 400, map[string]string{"error": "entity and label required"})
		return
	}
	out, err := s.Store.CreateCustomFieldDef(in)
	if err != nil {
		if errors.Is(err, store.ErrDuplicateCustomField) {
			writeJSON(w, 409, map[string]string{"error": fmt.Sprintf("A field named %q already exists", in.Label)})
			return
		}
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	s.audit(cu, "create", "custom_field", out.ID, out.Label)
	writeJSON(w, 201, out)
}
func (s *Server) updateCustomField(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !cu.User.Permissions.EditCustomFields {
		writeJSON(w, 403, map[string]string{"error": "missing edit_custom_fields"})
		return
	}
	var in models.CustomFieldDef
	_ = readJSON(r, &in)
	in.ID = pathID(r)
	_ = s.Store.UpdateCustomFieldDef(in)
	s.audit(cu, "update", "custom_field", in.ID, in.Label)
	writeJSON(w, 200, in)
}
func (s *Server) reorderCustomFields(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !cu.User.Permissions.EditCustomFields {
		writeJSON(w, 403, map[string]string{"error": "missing edit_custom_fields"})
		return
	}
	var in struct {
		Entity string  `json:"entity"`
		IDs    []int64 `json:"ids"`
	}
	_ = readJSON(r, &in)
	_ = s.Store.ReorderCustomFields(in.Entity, in.IDs)
	s.audit(cu, "reorder", "custom_field", 0, in.Entity)
	writeJSON(w, 200, map[string]string{"ok": "true"})
}

func (s *Server) getAnalytics(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	v, err := analytics.Compute(s.Store)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, v)
}

func (s *Server) listUsers(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.requireModulePerm(w, cu, "users_permissions", "view") {
		return
	}
	v, err := s.Store.ListUsers()
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	out := make([]map[string]any, 0, len(v))
	for _, u := range v {
		out = append(out, publicUser(u))
	}
	writeJSON(w, 200, out)
}
func (s *Server) createUser(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.requireModulePerm(w, cu, "users_permissions", "add") {
		return
	}
	var in struct {
		Username            string                    `json:"username"`
		Password            string                    `json:"password"`
		Role                string                    `json:"role"`
		Permissions         auth.Permissions          `json:"permissions"`
		DetailedPermissions *auth.DetailedPermissions `json:"detailed_permissions"`
		TeamsEmail          string                    `json:"teams_email"`
		SlackHandle         string                    `json:"slack_handle"`
	}
	if err := readJSON(r, &in); err != nil || strings.TrimSpace(in.Username) == "" || !auth.ValidRole(in.Role) {
		writeJSON(w, 400, map[string]string{"error": "username and valid role required"})
		return
	}
	in.Username = strings.TrimSpace(in.Username)
	autoGen := false
	if in.Password == "" {
		in.Password = auth.GenerateTempPassword()
		autoGen = true
	} else if err := auth.ValidatePassword(in.Password); err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	if in.Permissions == (auth.Permissions{}) {
		in.Permissions = auth.Preset(auth.Role(in.Role))
	}
	u, err := s.Store.CreateUser(in.Username, in.Password, in.Role, in.Permissions)
	if err != nil {
		msg := err.Error()
		if strings.Contains(msg, "UNIQUE constraint failed: users.username") {
			msg = "username already exists"
		}
		writeJSON(w, 400, map[string]string{"error": msg})
		return
	}
	_ = s.Store.SetMustChangePassword(u.ID, true)
	if in.DetailedPermissions != nil {
		_ = s.Store.UpdateUserDetailedPermissions(u.ID, in.Role, *in.DetailedPermissions)
	} else {
		preset := auth.DetailedPreset(in.Role)
		if strings.EqualFold(strings.TrimSpace(in.Role), "viewer") && !in.Permissions.ManageWorkOrders {
			preset.Modules.WorkOrders.Add = false
			preset.Features.SubmitWORequests = false
		}
		_ = s.Store.UpdateUserDetailedPermissions(u.ID, in.Role, preset)
	}
	if strings.TrimSpace(in.TeamsEmail) != "" || strings.TrimSpace(in.SlackHandle) != "" {
		_ = s.Store.SetUserMessagingHandles(u.ID, in.TeamsEmail, in.SlackHandle)
	}
	u, _ = s.Store.UserByID(u.ID)
	s.audit(cu, "create", "user", u.ID, u.Username)
	out := publicUser(u)
	if autoGen {
		out["temp_password"] = in.Password
		out["auto_generated"] = true
	}
	writeJSON(w, 201, out)
}
func (s *Server) updateUser(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.requireModulePerm(w, cu, "users_permissions", "edit") {
		return
	}
	var in struct {
		Role        string           `json:"role"`
		Permissions auth.Permissions `json:"permissions"`
		TeamsEmail  *string          `json:"teams_email"`
		SlackHandle *string          `json:"slack_handle"`
	}
	_ = readJSON(r, &in)
	id := pathID(r)
	if !auth.ValidRole(in.Role) {
		writeJSON(w, 400, map[string]string{"error": "invalid role"})
		return
	}
	_ = s.Store.UpdateUserPerms(id, in.Role, in.Permissions)
	if in.TeamsEmail != nil || in.SlackHandle != nil {
		cur, _ := s.Store.UserByID(id)
		te := cur.TeamsEmail
		sh := cur.SlackHandle
		if in.TeamsEmail != nil {
			te = *in.TeamsEmail
		}
		if in.SlackHandle != nil {
			sh = *in.SlackHandle
		}
		_ = s.Store.SetUserMessagingHandles(id, te, sh)
	}
	s.audit(cu, "update", "user", id, in.Role)
	u, _ := s.Store.UserByID(id)
	writeJSON(w, 200, publicUser(u))
}

func (s *Server) listAudit(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if cu.User.Role != string(auth.RoleAdmin) {
		writeJSON(w, 403, map[string]string{"error": "admin only"})
		return
	}
	v, err := s.Store.ListAudit(300)
	writeList(w, v, err)
}

func (s *Server) listTokens(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if cu.User.Role != string(auth.RoleAdmin) {
		writeJSON(w, 403, map[string]string{"error": "admin only"})
		return
	}
	v, err := s.Store.ListAPITokens()
	writeList(w, v, err)
}
func (s *Server) createToken(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if cu.User.Role != string(auth.RoleAdmin) {
		writeJSON(w, 403, map[string]string{"error": "admin only"})
		return
	}
	var in struct {
		Name string `json:"name"`
	}
	_ = readJSON(r, &in)
	if in.Name == "" {
		in.Name = "read-only"
	}
	raw, err := auth.RandomToken(24)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "token"})
		return
	}
	id, err := s.Store.CreateAPIToken(in.Name, auth.HashToken(raw), auth.TokenPrefix(raw), cu.User.ID)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	s.audit(cu, "create", "api_token", id, in.Name)
	writeJSON(w, 201, models.APIToken{ID: id, Name: in.Name, Prefix: auth.TokenPrefix(raw), Scopes: "read", CreatedAt: time.Now().UTC().Format(time.RFC3339), Token: raw})
}
func (s *Server) deleteToken(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if cu.User.Role != string(auth.RoleAdmin) {
		writeJSON(w, 403, map[string]string{"error": "admin only"})
		return
	}
	id := pathID(r)
	_ = s.Store.DeleteAPIToken(id)
	s.audit(cu, "delete", "api_token", id, "")
	writeJSON(w, 200, map[string]string{"ok": "true"})
}

func (s *Server) getLayout(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	writeJSON(w, 200, map[string]any{
		"theme":  s.Store.Setting("theme", "bright"),
		"layout": jsonRaw(s.Store.Setting("layout", defaultLayout())),
	})
}
func (s *Server) putLayout(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	var in struct {
		Theme  string          `json:"theme"`
		Layout json.RawMessage `json:"layout"`
	}
	if err := readJSON(r, &in); err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid json"})
		return
	}
	if in.Theme != "" {
		_ = s.Store.SetSetting("theme", in.Theme)
	}
	if len(in.Layout) > 0 {
		_ = s.Store.SetSetting("layout", string(in.Layout))
	}
	writeJSON(w, 200, map[string]string{"ok": "true"})
}

func (s *Server) exportAssets(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.requireExport(w, cu) {
		return
	}
	v, _ := s.Store.ListAssets()
	writeCSV(w, "assets.csv", []string{"id", "name", "kind", "parent_asset_id", "location_id", "status", "mac", "ip", "serial", "license_info", "notes"}, assetsCSV(v))
}
func (s *Server) exportWorkOrders(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.requireExport(w, cu) {
		return
	}
	v, _ := s.Store.ListWorkOrders()
	writeCSV(w, "work-orders.csv", []string{"number", "title", "status", "priority", "asset_id", "location_id", "is_pm", "labor_hours", "cost", "created_at"}, workOrdersCSV(v))
}
func (s *Server) exportParts(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.requireExport(w, cu) {
		return
	}
	v, _ := s.Store.ListParts()
	writeCSV(w, "parts.csv", []string{"id", "name", "sku", "vendor_id", "qty_on_hand", "unit_cost", "manufacturer_life_days"}, partsCSV(v))
}
func (s *Server) exportTemplate(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.requireExport(w, cu) {
		return
	}
	pack, err := tmpl.Export(s.Store, r.URL.Query().Get("include_work_orders") == "1")
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	if r.URL.Query().Get("format") == "yaml" {
		w.Header().Set("Content-Type", "application/yaml")
		w.Header().Set("Content-Disposition", `attachment; filename="cmms-template.yaml"`)
		b, err := marshalYAML(pack)
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		_, _ = w.Write(b)
		return
	}
	w.Header().Set("Content-Disposition", `attachment; filename="cmms-template.json"`)
	writeJSON(w, 200, pack)
}
func (s *Server) starterTemplate(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	b, err := web.FS.ReadFile("templates/starter-media-studio-shop.yaml")
	if err != nil {
		http.Error(w, "missing starter", 500)
		return
	}
	w.Header().Set("Content-Type", "application/yaml")
	w.Header().Set("Content-Disposition", `attachment; filename="starter-media-studio-shop.yaml"`)
	_, _ = w.Write(b)
}
func (s *Server) importTemplate(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if cu.User.Role != string(auth.RoleAdmin) {
		writeJSON(w, 403, map[string]string{"error": "admin only"})
		return
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, 2<<20))
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": "read"})
		return
	}
	pack, err := tmpl.Parse(raw)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	if err := tmpl.Import(s.Store, pack); err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	s.markUserContent()
	s.audit(cu, "import", "template", 0, pack.Name)
	writeJSON(w, 200, map[string]string{"ok": "true", "name": pack.Name})
}

func (s *Server) requireAdmin(w http.ResponseWriter, cu ctxUser) bool {
	if !auth.IsAdminRole(cu.User.Role) && !s.hasFeaturePerm(cu.User, "manage_settings_backups") {
		writeJSON(w, 403, map[string]string{"error": "admin only"})
		return false
	}
	return true
}
func (s *Server) requireExport(w http.ResponseWriter, cu ctxUser) bool {
	if !cu.User.Permissions.ExportReports && !s.hasFeaturePerm(cu.User, "run_share_kpis") {
		writeJSON(w, 403, map[string]string{"error": "missing export_reports"})
		return false
	}
	return true
}
func (s *Server) audit(cu ctxUser, action, entity string, id int64, details string) {
	_ = s.Store.Audit(&cu.User.ID, cu.User.Username, action, entity, strconv.FormatInt(id, 10), details)
}

func publicUser(u models.User) map[string]any {
	perms := map[string]any{
		"view_assets":        u.Permissions.ViewAssets,
		"edit_custom_fields": u.Permissions.EditCustomFields,
		"manage_work_orders": u.Permissions.ManageWorkOrders,
		"approve_pms":        u.Permissions.ApprovePMs,
		"export_reports":     u.Permissions.ExportReports,
		"preset":             u.DetailedPermissions.Preset,
		"modules":            u.DetailedPermissions.Modules,
		"features":           u.DetailedPermissions.Features,
	}
	return map[string]any{
		"id":                   u.ID,
		"username":             u.Username,
		"role":                 u.Role,
		"permissions":          perms,
		"must_change_password": u.MustChangePassword,
		"login_enabled":        u.LoginEnabled,
		"totp_enabled":         u.TOTPEnabled,
		"teams_email":          u.TeamsEmail,
		"slack_handle":         u.SlackHandle,
		"avatar_url":           u.AvatarURL,
		"avatar_icon":          u.AvatarIcon,
		"email":                u.Email,
		"display_name":         u.DisplayName,
		"external_source":      u.ExternalSource,
		"external_id":          u.ExternalID,
		"department":           u.Department,
		"job_title":            u.JobTitle,
		"employee_id":          u.EmployeeID,
		"phone":                u.Phone,
		"manager":              u.Manager,
		"employment_status":    u.EmploymentStatus,
		"created_at":           u.CreatedAt,
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func writeList(w http.ResponseWriter, v any, err error) {
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, v)
}
func readJSON(r *http.Request, dest any) error {
	defer r.Body.Close()
	return json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(dest)
}
func pathID(r *http.Request) int64 {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id
}
func bearer(r *http.Request) string {
	h := r.Header.Get("Authorization")
	if strings.HasPrefix(strings.ToLower(h), "bearer ") {
		return strings.TrimSpace(h[7:])
	}
	return ""
}
func defaultLayout() string {
	return `{"panels":{"kpis":true,"trends":true,"failing":true,"burn":true,"life":true}}`
}
func jsonRaw(s string) any {
	var v any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		return map[string]any{}
	}
	return v
}

// clientIP strips the ephemeral port from RemoteAddr so the login limiter
// counts attempts per client, not per TCP connection.
func clientIP(remote string) string {
	if host, _, err := net.SplitHostPort(remote); err == nil {
		return host
	}
	return remote
}

type loginLimiter struct {
	mu   sync.Mutex
	hits map[string][]time.Time
}

func newLoginLimiter() *loginLimiter { return &loginLimiter{hits: map[string][]time.Time{}} }

func (l *loginLimiter) allow(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	cut := time.Now().Add(-10 * time.Minute)
	kept := l.hits[ip][:0]
	for _, t := range l.hits[ip] {
		if t.After(cut) {
			kept = append(kept, t)
		}
	}
	if len(kept) >= 20 {
		l.hits[ip] = kept
		return false
	}
	l.hits[ip] = append(kept, time.Now())
	return true
}
