package auth

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"strings"
)

const MinPasswordLength = 4

var ErrPasswordTooShort = errors.New("password or PIN must be at least 4 characters")

func ValidatePassword(pw string) error {
	if len([]rune(pw)) < MinPasswordLength {
		return ErrPasswordTooShort
	}
	return nil
}

// GenerateTempPassword creates a readable temporary password (>= 8 chars).
func GenerateTempPassword() string {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	buf := make([]byte, 6)
	_, _ = rand.Read(buf)
	out := make([]byte, 6)
	for i, b := range buf {
		out[i] = alphabet[int(b)%len(alphabet)]
	}
	return "Tmp-" + string(out)
}

type ModuleCRUD struct {
	View   bool `json:"view"`
	Add    bool `json:"add"`
	Edit   bool `json:"edit"`
	Delete bool `json:"delete"`
}

type ModulePermissions struct {
	WorkOrders       ModuleCRUD `json:"work_orders"`
	PMSchedules      ModuleCRUD `json:"pm_schedules"`
	AssetsFloorplan  ModuleCRUD `json:"assets_floorplan"`
	InventoryParts   ModuleCRUD `json:"inventory_parts"`
	UsersPermissions ModuleCRUD `json:"users_permissions"`
}

type FeaturePermissions struct {
	EnableLogin           bool `json:"enable_login"`
	SubmitWORequests      bool `json:"submit_wo_requests"`
	AssignCloseWOs        bool `json:"assign_close_wos"`
	RunShareKPIs          bool `json:"run_share_kpis"`
	ManageIntegrations    bool `json:"manage_integrations"`
	ManageSettingsBackups bool `json:"manage_settings_backups"`
	ReceiveTeamAlerts     bool `json:"receive_team_alerts"`
}

type DetailedPermissions struct {
	Preset   string             `json:"preset,omitempty"`
	Modules  ModulePermissions  `json:"modules"`
	Features FeaturePermissions `json:"features"`
}

const (
	PresetAdministrator = "Administrator"
	PresetPowerUser     = "Power User"
	PresetTechnician    = "Technician"
	PresetRequester     = "Requester"
)

func DetailedPreset(name string) DetailedPermissions {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "admin", "administrator":
		all := ModuleCRUD{View: true, Add: true, Edit: true, Delete: true}
		return DetailedPermissions{
			Preset: PresetAdministrator,
			Modules: ModulePermissions{
				WorkOrders:       all,
				PMSchedules:      all,
				AssetsFloorplan:  all,
				InventoryParts:   all,
				UsersPermissions: all,
			},
			Features: FeaturePermissions{
				EnableLogin:           true,
				SubmitWORequests:      true,
				AssignCloseWOs:        true,
				RunShareKPIs:          true,
				ManageIntegrations:    true,
				ManageSettingsBackups: true,
				ReceiveTeamAlerts:     true,
			},
		}
	case "power user", "power_user", "manager", "supervisor":
		all := ModuleCRUD{View: true, Add: true, Edit: true, Delete: true}
		return DetailedPermissions{
			Preset: PresetPowerUser,
			Modules: ModulePermissions{
				WorkOrders:       all,
				PMSchedules:      all,
				AssetsFloorplan:  all,
				InventoryParts:   all,
				UsersPermissions: ModuleCRUD{View: true},
			},
			Features: FeaturePermissions{
				EnableLogin:           true,
				SubmitWORequests:      true,
				AssignCloseWOs:        true,
				RunShareKPIs:          true,
				ManageIntegrations:    true,
				ManageSettingsBackups: false,
				ReceiveTeamAlerts:     true,
			},
		}
	case "tech", "technician":
		return DetailedPermissions{
			Preset: PresetTechnician,
			Modules: ModulePermissions{
				WorkOrders:       ModuleCRUD{View: true, Add: true, Edit: true, Delete: false},
				PMSchedules:      ModuleCRUD{View: true, Add: true, Edit: true, Delete: false},
				AssetsFloorplan:  ModuleCRUD{View: true, Add: false, Edit: false, Delete: false},
				InventoryParts:   ModuleCRUD{View: true, Add: false, Edit: false, Delete: false},
				UsersPermissions: ModuleCRUD{},
			},
			Features: FeaturePermissions{
				EnableLogin:           true,
				SubmitWORequests:      true,
				AssignCloseWOs:        true,
				RunShareKPIs:          false,
				ManageIntegrations:    false,
				ManageSettingsBackups: false,
				ReceiveTeamAlerts:     true,
			},
		}
	default:
		// Viewer / Requester
		return DetailedPermissions{
			Preset: PresetRequester,
			Modules: ModulePermissions{
				WorkOrders:       ModuleCRUD{View: true, Add: true, Edit: false, Delete: false},
				PMSchedules:      ModuleCRUD{},
				AssetsFloorplan:  ModuleCRUD{View: true, Add: false, Edit: false, Delete: false},
				InventoryParts:   ModuleCRUD{},
				UsersPermissions: ModuleCRUD{},
			},
			Features: FeaturePermissions{
				EnableLogin:           true,
				SubmitWORequests:      true,
				AssignCloseWOs:        false,
				RunShareKPIs:          false,
				ManageIntegrations:    false,
				ManageSettingsBackups: false,
				ReceiveTeamAlerts:     false,
			},
		}
	}
}

func ResolveDetailedPermissions(role string, legacy Permissions, permsJSON string, loginEnabled bool) DetailedPermissions {
	if strings.TrimSpace(permsJSON) != "" {
		var d DetailedPermissions
		if err := json.Unmarshal([]byte(permsJSON), &d); err == nil {
			d.Features.EnableLogin = loginEnabled
			return d
		}
	}
	d := DetailedPreset(role)
	d.Features.EnableLogin = loginEnabled
	// Legacy "Viewer" role (with empty permissions_json) stays strictly read-only until edited.
	if strings.EqualFold(strings.TrimSpace(role), "viewer") && !legacy.ManageWorkOrders {
		d.Modules.WorkOrders.Add = false
		d.Features.SubmitWORequests = false
	}
	// Respect legacy toggles for non-admin users when permissions_json has not yet been saved.
	if !IsAdminRole(role) {
		if legacy.ApprovePMs {
			d.Modules.PMSchedules.View = true
			d.Modules.PMSchedules.Edit = true
			d.Modules.PMSchedules.Delete = true
		}
		if legacy.ExportReports {
			d.Features.RunShareKPIs = true
		}
		if legacy.EditCustomFields {
			d.Modules.AssetsFloorplan.Edit = true
		}
	}
	return d
}

func EncodeDetailedPermissions(d DetailedPermissions) string {
	b, err := json.Marshal(d)
	if err != nil {
		return ""
	}
	return string(b)
}

func ToLegacyPermissions(d DetailedPermissions) Permissions {
	return Permissions{
		ViewAssets:       d.Modules.AssetsFloorplan.View || d.Modules.WorkOrders.View || d.Modules.PMSchedules.View || d.Modules.InventoryParts.View,
		EditCustomFields: d.Modules.AssetsFloorplan.Edit,
		ManageWorkOrders: d.Modules.WorkOrders.Add || d.Modules.WorkOrders.Edit || d.Features.AssignCloseWOs,
		ApprovePMs:       d.Modules.PMSchedules.Delete,
		ExportReports:    d.Features.RunShareKPIs,
	}
}

func IsAdminRole(role string) bool {
	r := strings.ToLower(strings.TrimSpace(role))
	return r == "admin" || r == "administrator"
}

// NormalizeDBRole maps preset/display role names to the v1 SQLite CHECK constraint ('Admin','Tech','Viewer').
func NormalizeDBRole(role string) string {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case "admin", "administrator":
		return string(RoleAdmin)
	case "power user", "power_user", "manager", "supervisor", "tech", "technician":
		return string(RoleTech)
	default:
		return string(RoleViewer)
	}
}
