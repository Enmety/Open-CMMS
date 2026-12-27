// Package directory implements Master Directory / HR Sync, provider pulls,
// demo simulations, and SCIM person mapping for Open-CMMS.
// All code in this package is original MIT-licensed work.
package directory

// Person is a normalized directory/HR identity record.
type Person struct {
	ExternalSource   string `json:"external_source"`
	ExternalID       string `json:"external_id"`
	Username         string `json:"username"`
	Email            string `json:"email"`
	DisplayName      string `json:"display_name"`
	Phone            string `json:"phone"`
	Department       string `json:"department"`
	JobTitle         string `json:"job_title"`
	EmployeeID       string `json:"employee_id"`
	Manager          string `json:"manager"`
	EmploymentStatus string `json:"employment_status"` // active | terminated
	LoginEnabled     bool   `json:"login_enabled"`
	TeamsEmail       string `json:"teams_email,omitempty"`
	SlackHandle      string `json:"slack_handle,omitempty"`
}

// DiffAction is one dry-run sync outcome.
type DiffAction struct {
	Action  string `json:"action"` // hire | update | deactivate | protect
	Person  Person `json:"person"`
	Matched string `json:"matched,omitempty"` // username of existing user
	Message string `json:"message,omitempty"`
}

// DiffPreview summarizes Master Sync dry-run.
type DiffPreview struct {
	Source           string       `json:"source"`
	Hires            []DiffAction `json:"hires"`
	Updates          []DiffAction `json:"updates"`
	Deactivations    []DiffAction `json:"deactivations"`
	ProtectedAdmins  []DiffAction `json:"protected_admins"`
	HireCount        int          `json:"hire_count"`
	UpdateCount      int          `json:"update_count"`
	DeactivateCount  int          `json:"deactivate_count"`
	ProtectedCount   int          `json:"protected_count"`
}

// SyncResult summarizes applied Master Sync.
type SyncResult struct {
	Source       string   `json:"source"`
	Hired        int      `json:"hired"`
	Updated      int      `json:"updated"`
	Deactivated  int      `json:"deactivated"`
	Protected    int      `json:"protected"`
	Messages     []string `json:"messages,omitempty"`
}

// SyncOptions configures Master Sync behavior.
type SyncOptions struct {
	Source          string `json:"source"`
	DefaultRole     string `json:"default_role"`
	LoginEnabled    bool   `json:"login_enabled"`
	DeactivateMissing bool `json:"deactivate_missing"`
}
