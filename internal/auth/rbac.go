package auth

import "strings"

type Role string

const (
	RoleAdmin  Role = "Admin"
	RoleTech   Role = "Tech"
	RoleViewer Role = "Viewer"
)

type Permissions struct {
	ViewAssets       bool `json:"view_assets"`
	EditCustomFields bool `json:"edit_custom_fields"`
	ManageWorkOrders bool `json:"manage_work_orders"`
	ApprovePMs       bool `json:"approve_pms"`
	ExportReports    bool `json:"export_reports"`
}

func Preset(role Role) Permissions {
	switch strings.ToLower(strings.TrimSpace(string(role))) {
	case "admin", "administrator":
		return Permissions{true, true, true, true, true}
	case "power user", "power_user", "manager", "supervisor":
		return Permissions{true, true, true, true, true}
	case "tech", "technician":
		return Permissions{true, true, true, false, false}
	default:
		return Permissions{ViewAssets: true}
	}
}

func ValidRole(role string) bool {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case "admin", "administrator", "power user", "power_user", "tech", "technician", "viewer", "requester":
		return true
	default:
		return false
	}
}
