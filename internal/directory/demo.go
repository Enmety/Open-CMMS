package directory

// DemoPeople returns realistic offline simulation rosters for each provider.
func DemoPeople(source string) []Person {
	switch source {
	case "entra", "graph", "microsoft":
		return demoEntra()
	case "slack":
		return demoSlack()
	case "notion":
		return demoNotion()
	case "unifi", "unifi_access":
		return demoUniFiUsers()
	case "ldap", "ad", "active_directory":
		return demoAD()
	default:
		return demoAD()
	}
}

func demoAD() []Person {
	return []Person{
		{ExternalSource: "ldap", ExternalID: "CN=Alice Admin,OU=Users,DC=plant,DC=local", Username: "alice.admin", Email: "alice.admin@plant.local", DisplayName: "Alice Admin", Department: "IT", JobTitle: "IT Manager", EmployeeID: "AD-1001", Phone: "555-1001", EmploymentStatus: "active", LoginEnabled: true},
		{ExternalSource: "ldap", ExternalID: "CN=Bob Tech,OU=Users,DC=plant,DC=local", Username: "bob.tech", Email: "bob.tech@plant.local", DisplayName: "Bob Tech", Department: "Maintenance", JobTitle: "Technician", EmployeeID: "AD-1002", Phone: "555-1002", Manager: "alice.admin@plant.local", EmploymentStatus: "active", LoginEnabled: true},
		{ExternalSource: "ldap", ExternalID: "CN=Carol Viewer,OU=Users,DC=plant,DC=local", Username: "carol.viewer", Email: "carol.viewer@plant.local", DisplayName: "Carol Viewer", Department: "Operations", JobTitle: "Coordinator", EmployeeID: "AD-1003", Phone: "555-1003", EmploymentStatus: "active", LoginEnabled: true},
		{ExternalSource: "ldap", ExternalID: "CN=Dan Departed,OU=Users,DC=plant,DC=local", Username: "dan.departed", Email: "dan.departed@plant.local", DisplayName: "Dan Departed", Department: "Maintenance", JobTitle: "Technician", EmployeeID: "AD-1004", EmploymentStatus: "terminated", LoginEnabled: false},
	}
}

func demoEntra() []Person {
	return []Person{
		{ExternalSource: "entra", ExternalID: "aaaaaaaa-1111-2222-3333-444444444401", Username: "morgan.lee@contoso.com", Email: "morgan.lee@contoso.com", DisplayName: "Morgan Lee", Department: "Facilities", JobTitle: "Facilities Manager", EmployeeID: "E-2401", Phone: "+1-555-2401", EmploymentStatus: "active", LoginEnabled: true, TeamsEmail: "morgan.lee@contoso.com"},
		{ExternalSource: "entra", ExternalID: "aaaaaaaa-1111-2222-3333-444444444402", Username: "sam.rivera@contoso.com", Email: "sam.rivera@contoso.com", DisplayName: "Sam Rivera", Department: "Facilities", JobTitle: "HVAC Tech", EmployeeID: "E-2402", Phone: "+1-555-2402", Manager: "morgan.lee@contoso.com", EmploymentStatus: "active", LoginEnabled: true, TeamsEmail: "sam.rivera@contoso.com"},
		{ExternalSource: "entra", ExternalID: "aaaaaaaa-1111-2222-3333-444444444403", Username: "jamie.nguyen@contoso.com", Email: "jamie.nguyen@contoso.com", DisplayName: "Jamie Nguyen", Department: "Safety", JobTitle: "EHS Specialist", EmployeeID: "E-2403", EmploymentStatus: "active", LoginEnabled: true, TeamsEmail: "jamie.nguyen@contoso.com"},
		{ExternalSource: "entra", ExternalID: "aaaaaaaa-1111-2222-3333-444444444404", Username: "ex.employee@contoso.com", Email: "ex.employee@contoso.com", DisplayName: "Ex Employee", Department: "Facilities", JobTitle: "Temp Tech", EmployeeID: "E-1999", EmploymentStatus: "terminated", LoginEnabled: false},
	}
}

func demoSlack() []Person {
	return []Person{
		{ExternalSource: "slack", ExternalID: "U01DEMOADMIN", Username: "plant.admin", Email: "plant.admin@example.com", DisplayName: "Plant Admin", Department: "Ops", JobTitle: "Workspace Admin", EmploymentStatus: "active", LoginEnabled: true, SlackHandle: "@plant.admin"},
		{ExternalSource: "slack", ExternalID: "U01DEMOTECH1", Username: "wrench.ready", Email: "wrench.ready@example.com", DisplayName: "Wrench Ready", Department: "Maintenance", JobTitle: "Technician", EmploymentStatus: "active", LoginEnabled: true, SlackHandle: "@wrench.ready"},
		{ExternalSource: "slack", ExternalID: "U01DEMOREQ1", Username: "floor.lead", Email: "floor.lead@example.com", DisplayName: "Floor Lead", Department: "Production", JobTitle: "Lead", EmploymentStatus: "active", LoginEnabled: true, SlackHandle: "@floor.lead"},
		{ExternalSource: "slack", ExternalID: "U01DEMOGONE", Username: "old.contractor", Email: "old.contractor@example.com", DisplayName: "Old Contractor", EmploymentStatus: "terminated", LoginEnabled: false, SlackHandle: "@old.contractor"},
	}
}

func demoNotion() []Person {
	return []Person{
		{ExternalSource: "notion", ExternalID: "notion-user-aaaa", Username: "ops.owner@example.com", Email: "ops.owner@example.com", DisplayName: "Ops Owner", Department: "Operations", JobTitle: "Owner", EmploymentStatus: "active", LoginEnabled: true},
		{ExternalSource: "notion", ExternalID: "notion-user-bbbb", Username: "pm.planner@example.com", Email: "pm.planner@example.com", DisplayName: "PM Planner", Department: "Maintenance", JobTitle: "Planner", EmploymentStatus: "active", LoginEnabled: true},
		{ExternalSource: "notion", ExternalID: "notion-user-cccc", Username: "guest.writer@example.com", Email: "guest.writer@example.com", DisplayName: "Guest Writer", Department: "Docs", JobTitle: "Guest", EmploymentStatus: "active", LoginEnabled: false},
	}
}

func demoUniFiUsers() []Person {
	return []Person{
		{ExternalSource: "unifi_access", ExternalID: "ua-user-pastor", Username: "pastor.office", Email: "pastor@campus.demo", DisplayName: "Pastor Office", Department: "Campus", JobTitle: "Staff", EmployeeID: "UA-01", Phone: "555-4001", EmploymentStatus: "active", LoginEnabled: true},
		{ExternalSource: "unifi_access", ExternalID: "ua-user-studio", Username: "studio.crew", Email: "studio@campus.demo", DisplayName: "Studio Crew", Department: "Production", JobTitle: "Crew Lead", EmployeeID: "UA-02", Phone: "555-4002", EmploymentStatus: "active", LoginEnabled: true},
		{ExternalSource: "unifi_access", ExternalID: "ua-user-security", Username: "security.desk", Email: "security@campus.demo", DisplayName: "Security Desk", Department: "Security", JobTitle: "Guard", EmployeeID: "UA-03", Phone: "555-4003", EmploymentStatus: "active", LoginEnabled: true},
		{ExternalSource: "unifi_access", ExternalID: "ua-user-former", Username: "former.volunteer", Email: "former@campus.demo", DisplayName: "Former Volunteer", Department: "Volunteers", JobTitle: "Volunteer", EmployeeID: "UA-99", EmploymentStatus: "terminated", LoginEnabled: false},
	}
}
