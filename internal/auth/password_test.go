package auth

import "testing"

func TestArgon2idHashAndVerify(t *testing.T) {
	hash, err := HashPassword("ChangeMe-Admin-1!")
	if err != nil {
		t.Fatal(err)
	}
	if hash[:10] != "$argon2id$" {
		t.Fatalf("expected argon2id prefix, got %s", hash)
	}
	if !VerifyPassword("ChangeMe-Admin-1!", hash) {
		t.Fatal("expected password to verify")
	}
	if VerifyPassword("wrong-password", hash) {
		t.Fatal("wrong password must not verify")
	}
}

func TestArgon2idUniqueSalts(t *testing.T) {
	a, err := HashPassword("same")
	if err != nil {
		t.Fatal(err)
	}
	b, err := HashPassword("same")
	if err != nil {
		t.Fatal(err)
	}
	if a == b {
		t.Fatal("hashes of the same password must use unique salts")
	}
}

func TestRBACPresets(t *testing.T) {
	admin := Preset(RoleAdmin)
	if !admin.ApprovePMs || !admin.ExportReports {
		t.Fatal("admin preset should include approve and export")
	}
	tech := Preset(RoleTech)
	if !tech.ManageWorkOrders || tech.ApprovePMs {
		t.Fatal("tech preset should manage work orders but not approve PMs")
	}
	viewer := Preset(RoleViewer)
	if !viewer.ViewAssets || viewer.ManageWorkOrders {
		t.Fatal("viewer preset should be read-only")
	}
}

func TestTOTPRoundTrip(t *testing.T) {
	secret, url, err := NewTOTPSecret("OpenSourceCMMS", "admin")
	if err != nil {
		t.Fatal(err)
	}
	if secret == "" || url == "" {
		t.Fatal("expected secret and otpauth url")
	}
	if ValidateTOTP("000000", "not-a-secret") {
		t.Fatal("invalid secret should not validate")
	}
}
