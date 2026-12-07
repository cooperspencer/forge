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
