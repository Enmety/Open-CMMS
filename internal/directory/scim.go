package directory

import (
	"encoding/json"
	"strings"
)

// SCIMUser is a minimal RFC 7643 User resource representation.
type SCIMUser struct {
	Schemas  []string `json:"schemas"`
	ID       string   `json:"id,omitempty"`
	ExternalID string `json:"externalId,omitempty"`
	UserName string   `json:"userName"`
	Active   *bool    `json:"active,omitempty"`
	DisplayName string `json:"displayName,omitempty"`
	NickName string   `json:"nickName,omitempty"`
	Title    string   `json:"title,omitempty"`
	Emails   []SCIMEmail `json:"emails,omitempty"`
	PhoneNumbers []SCIMPhone `json:"phoneNumbers,omitempty"`
	Addresses []SCIMAddress `json:"addresses,omitempty"`
	Name     *SCIMName `json:"name,omitempty"`
	Enterprise *SCIMEnterprise `json:"urn:ietf:params:scim:schemas:extension:enterprise:2.0:User,omitempty"`
	Meta     *SCIMMeta `json:"meta,omitempty"`
}

type SCIMEmail struct {
	Value   string `json:"value"`
	Type    string `json:"type,omitempty"`
	Primary bool   `json:"primary,omitempty"`
}

type SCIMPhone struct {
	Value string `json:"value"`
	Type  string `json:"type,omitempty"`
}

type SCIMAddress struct {
	Locality string `json:"locality,omitempty"`
}

type SCIMName struct {
	Formatted  string `json:"formatted,omitempty"`
	FamilyName string `json:"familyName,omitempty"`
	GivenName  string `json:"givenName,omitempty"`
}

type SCIMEnterprise struct {
	EmployeeNumber string `json:"employeeNumber,omitempty"`
	Department     string `json:"department,omitempty"`
	Manager        *struct {
		Value string `json:"value,omitempty"`
		DisplayName string `json:"displayName,omitempty"`
	} `json:"manager,omitempty"`
}

type SCIMMeta struct {
	ResourceType string `json:"resourceType,omitempty"`
	Location     string `json:"location,omitempty"`
}

type SCIMListResponse struct {
	Schemas      []string   `json:"schemas"`
	TotalResults int        `json:"totalResults"`
	StartIndex   int        `json:"startIndex"`
	ItemsPerPage int        `json:"itemsPerPage"`
	Resources    []SCIMUser `json:"Resources"`
}

const (
	SCIMUserSchema       = "urn:ietf:params:scim:schemas:core:2.0:User"
	SCIMListSchema       = "urn:ietf:params:scim:api:messages:2.0:ListResponse"
	SCIMEnterpriseSchema = "urn:ietf:params:scim:schemas:extension:enterprise:2.0:User"
	SCIMErrorSchema      = "urn:ietf:params:scim:api:messages:2.0:Error"
)

// PersonFromSCIM maps a SCIM User to a directory Person.
func PersonFromSCIM(u SCIMUser) Person {
	email := ""
	for _, e := range u.Emails {
		if e.Primary || email == "" {
			email = e.Value
		}
	}
	phone := ""
	if len(u.PhoneNumbers) > 0 {
		phone = u.PhoneNumbers[0].Value
	}
	display := u.DisplayName
	if display == "" && u.Name != nil {
		display = first(u.Name.Formatted, strings.TrimSpace(u.Name.GivenName+" "+u.Name.FamilyName))
	}
	dept, empID, manager := "", "", ""
	if u.Enterprise != nil {
		dept = u.Enterprise.Department
		empID = u.Enterprise.EmployeeNumber
		if u.Enterprise.Manager != nil {
			manager = first(u.Enterprise.Manager.DisplayName, u.Enterprise.Manager.Value)
		}
	}
	active := true
	if u.Active != nil {
		active = *u.Active
	}
	status := "active"
	if !active {
		status = "terminated"
	}
	return Person{
		ExternalSource: "scim", ExternalID: first(u.ID, u.ExternalID),
		Username: first(u.UserName, email), Email: email, DisplayName: display,
		Phone: phone, Department: dept, JobTitle: u.Title, EmployeeID: empID, Manager: manager,
		EmploymentStatus: status, LoginEnabled: active,
	}
}

// SCIMFromPerson builds a SCIM User resource from a Person / local fields.
func SCIMFromPerson(p Person, locationBase string) SCIMUser {
	active := p.LoginEnabled && p.EmploymentStatus != "terminated"
	u := SCIMUser{
		Schemas:     []string{SCIMUserSchema, SCIMEnterpriseSchema},
		ID:          p.ExternalID,
		ExternalID:  p.ExternalID,
		UserName:    p.Username,
		Active:      &active,
		DisplayName: p.DisplayName,
		Title:       p.JobTitle,
		Emails:      []SCIMEmail{},
		PhoneNumbers: []SCIMPhone{},
		Enterprise: &SCIMEnterprise{
			EmployeeNumber: p.EmployeeID,
			Department:     p.Department,
		},
		Meta: &SCIMMeta{ResourceType: "User"},
	}
	if p.Email != "" {
		u.Emails = append(u.Emails, SCIMEmail{Value: p.Email, Type: "work", Primary: true})
	}
	if p.Phone != "" {
		u.PhoneNumbers = append(u.PhoneNumbers, SCIMPhone{Value: p.Phone, Type: "work"})
	}
	if p.Manager != "" {
		u.Enterprise.Manager = &struct {
			Value       string `json:"value,omitempty"`
			DisplayName string `json:"displayName,omitempty"`
		}{DisplayName: p.Manager}
	}
	if locationBase != "" && p.ExternalID != "" {
		u.Meta.Location = strings.TrimRight(locationBase, "/") + "/scim/v2/Users/" + p.ExternalID
	}
	return u
}

// ParseSCIMUser decodes a SCIM create/replace payload.
func ParseSCIMUser(raw []byte) (SCIMUser, error) {
	var u SCIMUser
	if err := json.Unmarshal(raw, &u); err != nil {
		return u, err
	}
	return u, nil
}

// SCIMErrorBody builds an RFC 7644 error payload.
func SCIMErrorBody(status, detail string) map[string]any {
	return map[string]any{
		"schemas": []string{SCIMErrorSchema},
		"status":  status,
		"detail":  detail,
	}
}
