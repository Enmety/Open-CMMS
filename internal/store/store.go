package store

import (
	"database/sql"
	"fmt"
	"strings"

	"open-cmms/internal/auth"
	"open-cmms/internal/models"
)

type queryer interface {
	Exec(query string, args ...any) (sql.Result, error)
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
}

type Store struct {
	DB *sql.DB
	tx *sql.Tx
}

func New(db *sql.DB) *Store { return &Store{DB: db} }

func (s *Store) db() queryer {
	if s.tx != nil {
		return s.tx
	}
	return s.DB
}

// WithTx runs fn inside one SQLite transaction. Nested calls reuse the open transaction.
func (s *Store) WithTx(fn func(*Store) error) error {
	if s.tx != nil {
		return fn(s)
	}
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	child := &Store{DB: s.DB, tx: tx}
	if err := fn(child); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (s *Store) Audit(actorID *int64, actorName, action, entityType, entityID, details string) error {
	_, err := s.db().Exec(
		`INSERT INTO audit_log(actor_id, actor_name, action, entity_type, entity_id, details, created_at) VALUES (?,?,?,?,?,?,?)`,
		nullInt(actorID), actorName, action, entityType, entityID, details, now(),
	)
	return err
}

func (s *Store) ListAudit(limit int) ([]models.AuditEntry, error) {
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	rows, err := s.db().Query(`SELECT id, actor_id, actor_name, action, entity_type, entity_id, details, created_at FROM audit_log ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.AuditEntry
	for rows.Next() {
		var e models.AuditEntry
		var actor sql.NullInt64
		var name, entityID, details sql.NullString
		if err := rows.Scan(&e.ID, &actor, &name, &e.Action, &e.EntityType, &entityID, &details, &e.CreatedAt); err != nil {
			return nil, err
		}
		e.ActorID = scanNullInt(actor)
		e.ActorName = scanNullString(name)
		e.EntityID = scanNullString(entityID)
		e.Details = scanNullString(details)
		out = append(out, e)
	}
	if out == nil {
		out = []models.AuditEntry{}
	}
	return out, rows.Err()
}

func scanUser(scanner interface{ Scan(dest ...any) error }) (models.User, error) {
	var u models.User
	var view, edit, manage, approve, export, totp, mustChange, loginEnabled int
	var secret, teamsEmail, slackHandle, permsJSON, avatarURL, avatarIcon sql.NullString
	var email, displayName, extSrc, extID, dept, jobTitle, empID, phone, manager, empStatus sql.NullString
	err := scanner.Scan(&u.ID, &u.Username, &u.PasswordHash, &u.Role, &view, &edit, &manage, &approve, &export, &secret, &totp, &teamsEmail, &slackHandle, &mustChange, &permsJSON, &loginEnabled, &avatarURL, &avatarIcon, &email, &displayName, &extSrc, &extID, &dept, &jobTitle, &empID, &phone, &manager, &empStatus, &u.CreatedAt)
	if err != nil {
		return u, err
	}
	u.Permissions = auth.Permissions{
		ViewAssets:       asBool(view),
		EditCustomFields: asBool(edit),
		ManageWorkOrders: asBool(manage),
		ApprovePMs:       asBool(approve),
		ExportReports:    asBool(export),
	}
	u.TOTPEnabled = asBool(totp)
	u.TOTPSecret = scanNullString(secret)
	u.TeamsEmail = scanNullString(teamsEmail)
	u.SlackHandle = scanNullString(slackHandle)
	u.MustChangePassword = asBool(mustChange)
	u.PermissionsJSON = scanNullString(permsJSON)
	u.LoginEnabled = asBool(loginEnabled)
	u.AvatarURL = scanNullString(avatarURL)
	u.AvatarIcon = scanNullString(avatarIcon)
	u.Email = scanNullString(email)
	u.DisplayName = scanNullString(displayName)
	u.ExternalSource = scanNullString(extSrc)
	u.ExternalID = scanNullString(extID)
	u.Department = scanNullString(dept)
	u.JobTitle = scanNullString(jobTitle)
	u.EmployeeID = scanNullString(empID)
	u.Phone = scanNullString(phone)
	u.Manager = scanNullString(manager)
	u.EmploymentStatus = scanNullString(empStatus)
	if u.EmploymentStatus == "" {
		u.EmploymentStatus = "active"
	}
	u.DetailedPermissions = auth.ResolveDetailedPermissions(u.Role, u.Permissions, u.PermissionsJSON, u.LoginEnabled)
	return u, nil
}

const userCols = `id, username, password_hash, role, perm_view_assets, perm_edit_custom_fields, perm_manage_work_orders, perm_approve_pms, perm_export_reports, totp_secret, totp_enabled, teams_email, slack_handle, must_change_password, permissions_json, login_enabled, avatar_url, avatar_icon, email, display_name, external_source, external_id, department, job_title, employee_id, phone, manager, employment_status, created_at`

func (s *Store) UserCount() (int, error) {
	var n int
	err := s.db().QueryRow(`SELECT COUNT(*) FROM users`).Scan(&n)
	return n, err
}

func (s *Store) CreateUser(username, password, role string, perms auth.Permissions) (models.User, error) {
	hash, err := auth.HashPassword(password)
	if err != nil {
		return models.User{}, err
	}
	ts := now()
	res, err := s.db().Exec(
		`INSERT INTO users(username, password_hash, role, perm_view_assets, perm_edit_custom_fields, perm_manage_work_orders, perm_approve_pms, perm_export_reports, totp_enabled, created_at, updated_at)
		 VALUES (?,?,?,?,?,?,?,?,0,?,?)`,
		username, hash, auth.NormalizeDBRole(role), boolInt(perms.ViewAssets), boolInt(perms.EditCustomFields), boolInt(perms.ManageWorkOrders), boolInt(perms.ApprovePMs), boolInt(perms.ExportReports), ts, ts,
	)
	if err != nil {
		return models.User{}, err
	}
	id, _ := res.LastInsertId()
	return s.UserByID(id)
}

func (s *Store) UserByID(id int64) (models.User, error) {
	return scanUser(s.db().QueryRow(`SELECT `+userCols+` FROM users WHERE id = ?`, id))
}

func (s *Store) UserByUsername(username string) (models.User, error) {
	return scanUser(s.db().QueryRow(`SELECT `+userCols+` FROM users WHERE username = ?`, username))
}

func (s *Store) ListUsers() ([]models.User, error) {
	rows, err := s.db().Query(`SELECT ` + userCols + ` FROM users ORDER BY username`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.User
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	if out == nil {
		out = []models.User{}
	}
	return out, rows.Err()
}

type BackupUser struct {
	Username     string           `json:"username"`
	PasswordHash string           `json:"password_hash"`
	Role         string           `json:"role"`
	Permissions  auth.Permissions `json:"permissions"`
	TOTPSecret   string           `json:"totp_secret"`
	TOTPEnabled  bool             `json:"totp_enabled"`
}

func (s *Store) UpsertBackupUser(u BackupUser) error {
	if strings.TrimSpace(u.Username) == "" || u.PasswordHash == "" {
		return fmt.Errorf("backup user %q is missing a password hash", u.Username)
	}
	if !auth.ValidRole(u.Role) {
		return fmt.Errorf("backup user %q has an invalid role", u.Username)
	}
	existing, err := s.UserByUsername(u.Username)
	if err == sql.ErrNoRows {
		_, err = s.db().Exec(
			`INSERT INTO users(username, password_hash, role, perm_view_assets, perm_edit_custom_fields, perm_manage_work_orders, perm_approve_pms, perm_export_reports, totp_secret, totp_enabled, created_at, updated_at)
			 VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`,
			u.Username, u.PasswordHash, u.Role, boolInt(u.Permissions.ViewAssets), boolInt(u.Permissions.EditCustomFields), boolInt(u.Permissions.ManageWorkOrders), boolInt(u.Permissions.ApprovePMs), boolInt(u.Permissions.ExportReports), nullIfEmpty(u.TOTPSecret), boolInt(u.TOTPEnabled), now(), now(),
		)
		return err
	}
	if err != nil {
		return err
	}
	_, err = s.db().Exec(
		`UPDATE users SET password_hash=?, role=?, perm_view_assets=?, perm_edit_custom_fields=?, perm_manage_work_orders=?, perm_approve_pms=?, perm_export_reports=?, totp_secret=?, totp_enabled=?, updated_at=? WHERE id=?`,
		u.PasswordHash, u.Role, boolInt(u.Permissions.ViewAssets), boolInt(u.Permissions.EditCustomFields), boolInt(u.Permissions.ManageWorkOrders), boolInt(u.Permissions.ApprovePMs), boolInt(u.Permissions.ExportReports), nullIfEmpty(u.TOTPSecret), boolInt(u.TOTPEnabled), now(), existing.ID,
	)
	return err
}

func (s *Store) UpdateUserPerms(id int64, role string, perms auth.Permissions) error {
	_, err := s.db().Exec(
		`UPDATE users SET role=?, perm_view_assets=?, perm_edit_custom_fields=?, perm_manage_work_orders=?, perm_approve_pms=?, perm_export_reports=?, updated_at=? WHERE id=?`,
		role, boolInt(perms.ViewAssets), boolInt(perms.EditCustomFields), boolInt(perms.ManageWorkOrders), boolInt(perms.ApprovePMs), boolInt(perms.ExportReports), now(), id,
	)
	return err
}

func (s *Store) SetUserMessagingHandles(id int64, teamsEmail, slackHandle string) error {
	_, err := s.db().Exec(`UPDATE users SET teams_email=?, slack_handle=?, updated_at=? WHERE id=?`, strings.TrimSpace(teamsEmail), strings.TrimSpace(slackHandle), now(), id)
	return err
}

// FindUserByExternal looks up a user by directory source + external id.
func (s *Store) FindUserByExternal(source, externalID string) (models.User, error) {
	source = strings.TrimSpace(source)
	externalID = strings.TrimSpace(externalID)
	if source == "" || externalID == "" {
		return models.User{}, sql.ErrNoRows
	}
	return scanUser(s.db().QueryRow(`SELECT `+userCols+` FROM users WHERE external_source=? AND external_id=?`, source, externalID))
}

// FindUserByEmail matches against email or teams_email (case-insensitive).
func (s *Store) FindUserByEmail(email string) (models.User, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" {
		return models.User{}, sql.ErrNoRows
	}
	return scanUser(s.db().QueryRow(`SELECT `+userCols+` FROM users WHERE lower(email)=? OR lower(teams_email)=?`, email, email))
}

// UpdateUserDirectory writes HR/directory profile fields for a user.
func (s *Store) UpdateUserDirectory(id int64, email, displayName, extSrc, extID, dept, jobTitle, empID, phone, manager, empStatus string) error {
	if strings.TrimSpace(empStatus) == "" {
		empStatus = "active"
	}
	_, err := s.db().Exec(`UPDATE users SET email=?, display_name=?, external_source=?, external_id=?, department=?, job_title=?, employee_id=?, phone=?, manager=?, employment_status=?, updated_at=? WHERE id=?`,
		strings.TrimSpace(email), strings.TrimSpace(displayName), strings.TrimSpace(extSrc), strings.TrimSpace(extID),
		strings.TrimSpace(dept), strings.TrimSpace(jobTitle), strings.TrimSpace(empID), strings.TrimSpace(phone),
		strings.TrimSpace(manager), strings.TrimSpace(empStatus), now(), id)
	return err
}

// SetLoginEnabled toggles whether the account may sign in (safe deactivate).
func (s *Store) SetLoginEnabled(id int64, enabled bool) error {
	_, err := s.db().Exec(`UPDATE users SET login_enabled=?, updated_at=? WHERE id=?`, boolInt(enabled), now(), id)
	return err
}

// CountActiveAdmins returns users with Admin/Administrator role and login enabled.
func (s *Store) CountActiveAdmins() (int, error) {
	var n int
	err := s.db().QueryRow(`SELECT COUNT(*) FROM users WHERE login_enabled=1 AND lower(role) IN ('admin','administrator')`).Scan(&n)
	return n, err
}

func (s *Store) SetPasswordHash(id int64, hash string) error {
	_, err := s.db().Exec(`UPDATE users SET password_hash=?, updated_at=? WHERE id=?`, hash, now(), id)
	return err
}

func (s *Store) SetMustChangePassword(id int64, must bool) error {
	_, err := s.db().Exec(`UPDATE users SET must_change_password=?, updated_at=? WHERE id=?`, boolInt(must), now(), id)
	return err
}

func (s *Store) UpdateUserPassword(id int64, hash string, mustChange bool) error {
	_, err := s.db().Exec(`UPDATE users SET password_hash=?, must_change_password=?, updated_at=? WHERE id=?`, hash, boolInt(mustChange), now(), id)
	return err
}

func (s *Store) UpdateUserDetailedPermissions(id int64, role string, detailed auth.DetailedPermissions) error {
	legacy := auth.ToLegacyPermissions(detailed)
	encoded := auth.EncodeDetailedPermissions(detailed)
	if strings.TrimSpace(role) != "" {
		_, err := s.db().Exec(
			`UPDATE users SET role=?, perm_view_assets=?, perm_edit_custom_fields=?, perm_manage_work_orders=?, perm_approve_pms=?, perm_export_reports=?, permissions_json=?, login_enabled=?, updated_at=? WHERE id=?`,
			auth.NormalizeDBRole(role), boolInt(legacy.ViewAssets), boolInt(legacy.EditCustomFields), boolInt(legacy.ManageWorkOrders), boolInt(legacy.ApprovePMs), boolInt(legacy.ExportReports), encoded, boolInt(detailed.Features.EnableLogin), now(), id,
		)
		return err
	}
	_, err := s.db().Exec(
		`UPDATE users SET perm_view_assets=?, perm_edit_custom_fields=?, perm_manage_work_orders=?, perm_approve_pms=?, perm_export_reports=?, permissions_json=?, login_enabled=?, updated_at=? WHERE id=?`,
		boolInt(legacy.ViewAssets), boolInt(legacy.EditCustomFields), boolInt(legacy.ManageWorkOrders), boolInt(legacy.ApprovePMs), boolInt(legacy.ExportReports), encoded, boolInt(detailed.Features.EnableLogin), now(), id,
	)
	return err
}

func (s *Store) SetTOTP(id int64, secret string, enabled bool) error {
	_, err := s.db().Exec(`UPDATE users SET totp_secret=?, totp_enabled=?, updated_at=? WHERE id=?`, secret, boolInt(enabled), now(), id)
	return err
}

func (s *Store) CreateSession(userID int64, tokenHash string, pendingTOTP bool, hours int) error {
	exp := timeAddHours(hours)
	_, err := s.db().Exec(`INSERT INTO sessions(user_id, token_hash, pending_totp, expires_at, created_at) VALUES (?,?,?,?,?)`,
		userID, tokenHash, boolInt(pendingTOTP), exp, now())
	return err
}

func (s *Store) SessionUser(tokenHash string) (models.User, bool, error) {
	var userID int64
	var pending int
	var exp string
	err := s.db().QueryRow(`SELECT user_id, pending_totp, expires_at FROM sessions WHERE token_hash = ?`, tokenHash).Scan(&userID, &pending, &exp)
	if err != nil {
		return models.User{}, false, err
	}
	if exp < now() {
		_, _ = s.db().Exec(`DELETE FROM sessions WHERE token_hash = ?`, tokenHash)
		return models.User{}, false, sql.ErrNoRows
	}
	u, err := s.UserByID(userID)
	return u, asBool(pending), err
}

func (s *Store) PromoteSession(tokenHash string) error {
	_, err := s.db().Exec(`UPDATE sessions SET pending_totp=0 WHERE token_hash=?`, tokenHash)
	return err
}

func (s *Store) DeleteSession(tokenHash string) error {
	_, err := s.db().Exec(`DELETE FROM sessions WHERE token_hash=?`, tokenHash)
	return err
}

func (s *Store) CreateAPIToken(name, hash, prefix string, createdBy int64) (int64, error) {
	res, err := s.db().Exec(`INSERT INTO api_tokens(name, token_hash, token_prefix, scopes, created_by, created_at) VALUES (?,?,?,'read',?,?)`,
		name, hash, prefix, createdBy, now())
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) LookupAPIToken(hash string) (int64, error) {
	var id int64
	var scopes string
	err := s.db().QueryRow(`SELECT id, scopes FROM api_tokens WHERE token_hash=?`, hash).Scan(&id, &scopes)
	if err != nil {
		return 0, err
	}
	if scopes != "read" {
		return 0, fmt.Errorf("token is not read-scoped")
	}
	_, _ = s.db().Exec(`UPDATE api_tokens SET last_used_at=? WHERE id=?`, now(), id)
	return id, nil
}

func (s *Store) ListAPITokens() ([]models.APIToken, error) {
	rows, err := s.db().Query(`SELECT id, name, token_prefix, scopes, created_at, last_used_at FROM api_tokens ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.APIToken
	for rows.Next() {
		var t models.APIToken
		var last sql.NullString
		if err := rows.Scan(&t.ID, &t.Name, &t.Prefix, &t.Scopes, &t.CreatedAt, &last); err != nil {
			return nil, err
		}
		t.LastUsedAt = scanNullString(last)
		out = append(out, t)
	}
	if out == nil {
		out = []models.APIToken{}
	}
	return out, rows.Err()
}

func (s *Store) DeleteAPIToken(id int64) error {
	_, err := s.db().Exec(`DELETE FROM api_tokens WHERE id=?`, id)
	return err
}

func (s *Store) Setting(key, fallback string) string {
	var v string
	if err := s.db().QueryRow(`SELECT value FROM org_settings WHERE key=?`, key).Scan(&v); err != nil {
		return fallback
	}
	return v
}

func (s *Store) SetSetting(key, value string) error {
	_, err := s.db().Exec(`INSERT INTO org_settings(key, value) VALUES(?,?) ON CONFLICT(key) DO UPDATE SET value=excluded.value`, key, value)
	return err
}

func slugKey(label string) string {
	s := strings.ToLower(strings.TrimSpace(label))
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		} else if r == ' ' || r == '-' || r == '_' {
			b.WriteByte('_')
		}
	}
	out := strings.Trim(b.String(), "_")
	if out == "" {
		return "field"
	}
	return out
}
