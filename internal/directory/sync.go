package directory

import (
	"fmt"
	"strings"

	"open-cmms/internal/auth"
	"open-cmms/internal/models"
	"open-cmms/internal/store"
)

// BuildDiff compares authoritative master people against local users.
func BuildDiff(st *store.Store, source string, master []Person, deactivateMissing bool) (DiffPreview, error) {
	users, err := st.ListUsers()
	if err != nil {
		return DiffPreview{}, err
	}
	preview := DiffPreview{
		Source: source, Hires: []DiffAction{}, Updates: []DiffAction{},
		Deactivations: []DiffAction{}, ProtectedAdmins: []DiffAction{},
	}
	matchedLocal := map[int64]bool{}
	for _, p := range master {
		normalizePerson(&p)
		u, how := matchLocal(users, p)
		if u == nil {
			preview.Hires = append(preview.Hires, DiffAction{Action: "hire", Person: p, Message: "+ New Hire"})
			preview.HireCount++
			continue
		}
		matchedLocal[u.ID] = true
		if personNeedsUpdate(*u, p) {
			preview.Updates = append(preview.Updates, DiffAction{Action: "update", Person: p, Matched: u.Username, Message: "~ Updated Profile (" + how + ")"})
			preview.UpdateCount++
		}
		// terminated in master → deactivate
		if !p.LoginEnabled || p.EmploymentStatus == "terminated" {
			if auth.IsAdminRole(u.Role) && u.LoginEnabled {
				activeAdmins := countActiveAdmins(users, matchedLocal)
				if activeAdmins <= 1 {
					preview.ProtectedAdmins = append(preview.ProtectedAdmins, DiffAction{
						Action: "protect", Person: p, Matched: u.Username,
						Message: "Protected Admin — refusing to deactivate last active Admin",
					})
					preview.ProtectedCount++
					continue
				}
			}
			if u.LoginEnabled {
				preview.Deactivations = append(preview.Deactivations, DiffAction{
					Action: "deactivate", Person: p, Matched: u.Username, Message: "- Deactivated (Fired/Removed)",
				})
				preview.DeactivateCount++
			}
		}
	}
	if deactivateMissing {
		for i := range users {
			u := &users[i]
			if matchedLocal[u.ID] || !u.LoginEnabled {
				continue
			}
			// only deactivate users previously linked to this source (or any directory source)
			if u.ExternalSource != "" && u.ExternalSource != source && source != "master" {
				continue
			}
			if u.ExternalSource == "" && source != "master" && source != "import" {
				continue
			}
			p := personFromUser(*u)
			if auth.IsAdminRole(u.Role) {
				activeAdmins := 0
				for _, x := range users {
					if x.LoginEnabled && auth.IsAdminRole(x.Role) && !matchedLocal[x.ID] {
						// still counting — protect if this would remove last admin
						activeAdmins++
					}
				}
				// count currently active admins that aren't being deactivated in this pass
				activeAdmins = 0
				for _, x := range users {
					if !x.LoginEnabled || !auth.IsAdminRole(x.Role) {
						continue
					}
					if matchedLocal[x.ID] {
						activeAdmins++
						continue
					}
					// would be deactivated if we continue — skip counting this one after decision
					activeAdmins++
				}
				stillActive := 0
				for _, x := range users {
					if x.LoginEnabled && auth.IsAdminRole(x.Role) {
						if x.ID == u.ID {
							continue
						}
						stillActive++
					}
				}
				if stillActive < 1 {
					preview.ProtectedAdmins = append(preview.ProtectedAdmins, DiffAction{
						Action: "protect", Person: p, Matched: u.Username,
						Message: "Protected Admin — refusing to deactivate last active Admin",
					})
					preview.ProtectedCount++
					continue
				}
			}
			preview.Deactivations = append(preview.Deactivations, DiffAction{
				Action: "deactivate", Person: p, Matched: u.Username, Message: "- Deactivated (missing from master)",
			})
			preview.DeactivateCount++
		}
	}
	return preview, nil
}

// ApplyDiff commits a dry-run preview safely.
func ApplyDiff(st *store.Store, preview DiffPreview, opts SyncOptions) (SyncResult, error) {
	if opts.DefaultRole == "" {
		opts.DefaultRole = "Technician"
	}
	result := SyncResult{Source: preview.Source}
	err := st.WithTx(func(tx *store.Store) error {
		for _, h := range preview.Hires {
			if err := hirePerson(tx, h.Person, opts); err != nil {
				result.Messages = append(result.Messages, "hire "+h.Person.Username+": "+err.Error())
				continue
			}
			result.Hired++
		}
		users, _ := tx.ListUsers()
		for _, u := range preview.Updates {
			local, _ := matchLocal(users, u.Person)
			if local == nil {
				if err := hirePerson(tx, u.Person, opts); err == nil {
					result.Hired++
				}
				continue
			}
			if err := updatePerson(tx, *local, u.Person); err != nil {
				result.Messages = append(result.Messages, "update "+u.Matched+": "+err.Error())
				continue
			}
			result.Updated++
		}
		users, _ = tx.ListUsers()
		for _, d := range preview.Deactivations {
			local, _ := matchLocal(users, d.Person)
			if local == nil {
				for i := range users {
					if users[i].Username == d.Matched {
						local = &users[i]
						break
					}
				}
			}
			if local == nil {
				continue
			}
			if auth.IsAdminRole(local.Role) {
				n, _ := tx.CountActiveAdmins()
				if n <= 1 {
					result.Protected++
					result.Messages = append(result.Messages, "protected last admin "+local.Username)
					continue
				}
			}
			_ = tx.SetLoginEnabled(local.ID, false)
			_ = tx.UpdateUserDirectory(local.ID, local.Email, local.DisplayName, first(local.ExternalSource, preview.Source), local.ExternalID,
				local.Department, local.JobTitle, local.EmployeeID, local.Phone, local.Manager, "terminated")
			result.Deactivated++
		}
		result.Protected += len(preview.ProtectedAdmins)
		return nil
	})
	return result, err
}

func hirePerson(st *store.Store, p Person, opts SyncOptions) error {
	un := first(p.Username, p.Email, p.EmployeeID, p.ExternalID)
	if un == "" {
		return fmt.Errorf("missing username")
	}
	role := opts.DefaultRole
	if !auth.ValidRole(role) {
		role = "Technician"
	}
	pass := auth.GenerateTempPassword()
	u, err := st.CreateUser(un, pass, role, auth.Preset(auth.Role(role)))
	if err != nil {
		return err
	}
	detailed := auth.DetailedPreset(role)
	detailed.Features.EnableLogin = opts.LoginEnabled && p.LoginEnabled && p.EmploymentStatus != "terminated"
	_ = st.UpdateUserDetailedPermissions(u.ID, role, detailed)
	_ = st.SetMustChangePassword(u.ID, true)
	email := first(p.Email, p.TeamsEmail)
	_ = st.SetUserMessagingHandles(u.ID, email, p.SlackHandle)
	status := p.EmploymentStatus
	if status == "" {
		status = "active"
	}
	return st.UpdateUserDirectory(u.ID, email, p.DisplayName, first(p.ExternalSource, opts.Source), p.ExternalID,
		p.Department, p.JobTitle, p.EmployeeID, p.Phone, p.Manager, status)
}

func updatePerson(st *store.Store, u models.User, p Person) error {
	email := first(p.Email, p.TeamsEmail, u.Email)
	_ = st.SetUserMessagingHandles(u.ID, email, first(p.SlackHandle, u.SlackHandle))
	status := first(p.EmploymentStatus, u.EmploymentStatus, "active")
	return st.UpdateUserDirectory(u.ID, email, first(p.DisplayName, u.DisplayName),
		first(p.ExternalSource, u.ExternalSource), first(p.ExternalID, u.ExternalID),
		first(p.Department, u.Department), first(p.JobTitle, u.JobTitle),
		first(p.EmployeeID, u.EmployeeID), first(p.Phone, u.Phone), first(p.Manager, u.Manager), status)
}

func matchLocal(users []models.User, p Person) (*models.User, string) {
	for i := range users {
		u := &users[i]
		if p.ExternalID != "" && u.ExternalID != "" && strings.EqualFold(u.ExternalID, p.ExternalID) {
			if p.ExternalSource == "" || u.ExternalSource == "" || strings.EqualFold(u.ExternalSource, p.ExternalSource) {
				return u, "external_id"
			}
		}
	}
	for i := range users {
		u := &users[i]
		if p.Email != "" && (strings.EqualFold(u.Email, p.Email) || strings.EqualFold(u.TeamsEmail, p.Email) || strings.EqualFold(u.Username, p.Email)) {
			return u, "email"
		}
	}
	for i := range users {
		u := &users[i]
		if p.Username != "" && strings.EqualFold(u.Username, p.Username) {
			return u, "username"
		}
	}
	return nil, ""
}

func personNeedsUpdate(u models.User, p Person) bool {
	if p.DisplayName != "" && p.DisplayName != u.DisplayName {
		return true
	}
	if p.Email != "" && !strings.EqualFold(p.Email, u.Email) && !strings.EqualFold(p.Email, u.TeamsEmail) {
		return true
	}
	if p.Department != "" && p.Department != u.Department {
		return true
	}
	if p.JobTitle != "" && p.JobTitle != u.JobTitle {
		return true
	}
	if p.Phone != "" && p.Phone != u.Phone {
		return true
	}
	if p.EmployeeID != "" && p.EmployeeID != u.EmployeeID {
		return true
	}
	if p.ExternalID != "" && p.ExternalID != u.ExternalID {
		return true
	}
	return false
}

func normalizePerson(p *Person) {
	p.Username = strings.TrimSpace(p.Username)
	p.Email = strings.TrimSpace(strings.ToLower(p.Email))
	p.DisplayName = strings.TrimSpace(p.DisplayName)
	p.ExternalID = strings.TrimSpace(p.ExternalID)
	p.ExternalSource = strings.TrimSpace(p.ExternalSource)
	if p.EmploymentStatus == "" {
		if p.LoginEnabled {
			p.EmploymentStatus = "active"
		} else {
			p.EmploymentStatus = "terminated"
		}
	}
	if p.Username == "" {
		p.Username = first(p.Email, p.EmployeeID, p.ExternalID)
	}
}

func personFromUser(u models.User) Person {
	return Person{
		ExternalSource: u.ExternalSource, ExternalID: u.ExternalID, Username: u.Username,
		Email: u.Email, DisplayName: u.DisplayName, Phone: u.Phone, Department: u.Department,
		JobTitle: u.JobTitle, EmployeeID: u.EmployeeID, Manager: u.Manager,
		EmploymentStatus: u.EmploymentStatus, LoginEnabled: u.LoginEnabled,
		TeamsEmail: u.TeamsEmail, SlackHandle: u.SlackHandle,
	}
}

func countActiveAdmins(users []models.User, _ map[int64]bool) int {
	n := 0
	for _, u := range users {
		if u.LoginEnabled && auth.IsAdminRole(u.Role) {
			n++
		}
	}
	return n
}

func first(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
