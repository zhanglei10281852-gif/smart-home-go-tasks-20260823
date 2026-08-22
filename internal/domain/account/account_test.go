package account

import (
	"testing"
	"time"
)

func TestNormalizeAndRoles(t *testing.T) {
	if NormalizeEmail(" A@EXAMPLE.COM ") != "a@example.com" {
		t.Fatal("normalize")
	}
	for _, r := range []Role{RoleOwner, RoleResident, RoleTechnician} {
		if ValidateRole(r) != nil {
			t.Fatal(r)
		}
	}
	if CanManageDevices(RoleResident) {
		t.Fatal("resident")
	}
	if !CanChangePolicy(RoleOwner) {
		t.Fatal("owner policy")
	}
}
func TestSessionLifecycle(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	s := Session{ExpiresAt: now.Add(time.Hour), CreatedAt: now}
	if !s.Active(now) {
		t.Fatal("active")
	}
	s.Revoke(now)
	if s.Active(now) {
		t.Fatal("revoked")
	}
	s = Session{ExpiresAt: now}
	if s.Active(now) {
		t.Fatal("expired")
	}
}
func TestHomeVersion(t *testing.T) {
	h := Home{Version: 4}
	if h.CheckVersion(3) == nil {
		t.Fatal("conflict missing")
	}
	if h.CheckVersion(4) != nil {
		t.Fatal("version")
	}
}
