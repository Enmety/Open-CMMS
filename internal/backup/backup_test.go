package backup

import "testing"

func TestSealOpenRoundTrip(t *testing.T) {
	plain := []byte(`{"org":"Alfred Bakery","assets":1}`)
	blob, err := Seal("bakery-pass-1", plain)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Open("bakery-pass-1", blob)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(plain) {
		t.Fatalf("round trip %s", got)
	}
}

func TestWrongPassphraseRejected(t *testing.T) {
	blob, err := Seal("bakery-pass-1", []byte("secret-workspace"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Open("wrong-pass-9", blob); err != ErrBadPassphrase {
		t.Fatalf("expected rejection, got %v", err)
	}
}
