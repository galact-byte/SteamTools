package credential

import "testing"

func TestProtectWithPasswordRoundTrip(t *testing.T) {
	salt, err := NewBackupSalt()
	if err != nil {
		t.Fatal(err)
	}
	const key = "0123456789ABCDEF0123456789ABCDEF"
	enc, err := ProtectWithPassword(key, "secret-pass", salt, 10000)
	if err != nil {
		t.Fatal(err)
	}
	if enc == "" || enc == key {
		t.Fatalf("expected ciphertext, got %q", enc)
	}
	got, err := UnprotectWithPassword(enc, "secret-pass", salt, 10000)
	if err != nil {
		t.Fatal(err)
	}
	if got != key {
		t.Fatalf("got %q want %q", got, key)
	}
	if _, err := UnprotectWithPassword(enc, "wrong", salt, 10000); err == nil {
		t.Fatal("wrong password should fail")
	}
}
