package handlers

import "testing"

func TestNormalizePasswordHash(t *testing.T) {
	rawMD5 := "E10ADC3949BA59ABBE56E057F20F883E"
	if got := normalizePasswordHash(rawMD5); got != "e10adc3949ba59abbe56e057f20f883e" {
		t.Errorf("expected lowercase MD5 hex, got %q", got)
	}

	plain := "123456"
	if got := normalizePasswordHash(plain); got != "e10adc3949ba59abbe56e057f20f883e" {
		t.Errorf("expected hashed MD5 for plain text, got %q", got)
	}
}

func TestIsMD5Hex(t *testing.T) {
	if !isMD5Hex("e10adc3949ba59abbe56e057f20f883e") {
		t.Errorf("expected valid 32-char hex to pass")
	}
	if isMD5Hex("short") {
		t.Errorf("expected short string to fail")
	}
	if isMD5Hex("g10adc3949ba59abbe56e057f20f883e") {
		t.Errorf("expected non-hex character to fail")
	}
}

func TestRegisterUserValidation(t *testing.T) {
	cases := []struct {
		name     string
		username string
		password string
	}{
		{"", "user1", "secret"},
		{"Nama", "", "secret"},
		{"Nama", "user1", ""},
		{"Nama", "ab", "secret"},
		{"Nama", "user 1", "secret"},
	}

	for _, tc := range cases {
		if _, _, err := RegisterUser(tc.name, tc.username, tc.password); err == nil {
			t.Errorf("expected validation error for (%q, %q, %q)", tc.name, tc.username, tc.password)
		}
	}
}
