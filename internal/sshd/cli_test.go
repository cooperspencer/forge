package sshd

import "testing"

func TestShortHelpers(t *testing.T) {
	if got := short("", 8); got != "" {
		t.Errorf("short empty = %q", got)
	}
	if got := short("abc", 8); got != "abc" {
		t.Errorf("short(<n) = %q", got)
	}
	if got := short("0123456789abcdef", 8); got != "01234567" {
		t.Errorf("short(>n) = %q", got)
	}
	if got := shortDigest(""); got != "" {
		t.Errorf("shortDigest empty = %q", got)
	}
	if got := shortDigest("sha256:abc"); got != "abc" {
		t.Errorf("shortDigest short = %q", got)
	}
	if got := shortDigest("sha256:0123456789abcdef0123"); got != "0123456789ab" {
		t.Errorf("shortDigest full = %q", got)
	}
	if got := shortDigest("short"); got != "short" {
		t.Errorf("shortDigest without prefix = %q", got)
	}
}

func TestEnvDarkBackground(t *testing.T) {
	cases := []struct {
		name string
		env  sshEnviron
		want bool
	}{
		{"default", nil, true},
		{"frg light", sshEnviron{"FRG_THEME=light"}, false},
		{"legacy light", sshEnviron{"FORGE_THEME=light"}, false},
		{"both light", sshEnviron{"FRG_THEME=light", "FORGE_THEME=light"}, false},
		{"frg light beats legacy dark", sshEnviron{"FORGE_THEME=dark", "FRG_THEME=light"}, false},
		{"frg dark beats legacy light", sshEnviron{"FORGE_THEME=light", "FRG_THEME=dark"}, true},
		{"frg dark beats colorfgbg", sshEnviron{"COLORFGBG=0;15", "FRG_THEME=dark"}, true},
		{"colorfgbg light", sshEnviron{"COLORFGBG=0;15"}, false},
	}
	for _, tc := range cases {
		if got := envDarkBackground(tc.env); got != tc.want {
			t.Errorf("%s: envDarkBackground(%v) = %v, want %v", tc.name, tc.env, got, tc.want)
		}
	}
}
