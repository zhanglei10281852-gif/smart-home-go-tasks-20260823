package account

import (
	"testing"
	"time"
)

func TestMembershipRevocation(t *testing.T) {
	m := Membership{Role: RoleResident}
	if m.RevokedAt != nil {
		t.Fatal("initial")
	}
	now := time.Now()
	m.RevokedAt = &now
	if m.RevokedAt == nil {
		t.Fatal("revoked")
	}
}
func TestManagementMatrix(t *testing.T) {
	cases := []struct {
		r              Role
		manage, policy bool
	}{{RoleOwner, true, true}, {RoleResident, false, false}, {RoleTechnician, true, false}}
	for _, c := range cases {
		if CanManageDevices(c.r) != c.manage || CanChangePolicy(c.r) != c.policy {
			t.Fatalf("%v", c.r)
		}
	}
}
