package account

import (
	"errors"
	"strings"
	"time"
)

type Role string

const (
	RoleOwner      Role = "owner"
	RoleResident   Role = "resident"
	RoleTechnician Role = "technician"
)

type User struct {
	ID, Email, PasswordHash string
	Disabled                bool
	CreatedAt               time.Time
}
type Home struct {
	ID, Name, TimeZone string
	OwnerID            string
	Version            int64
	CreatedAt          time.Time
}
type Membership struct {
	HomeID, UserID string
	Role           Role
	RevokedAt      *time.Time
}

func NormalizeEmail(v string) string { return strings.ToLower(strings.TrimSpace(v)) }
func ValidateRole(r Role) error {
	if r != RoleOwner && r != RoleResident && r != RoleTechnician {
		return errors.New("unknown role")
	}
	return nil
}
func CanManageDevices(r Role) bool { return r == RoleOwner || r == RoleTechnician }
func CanChangePolicy(r Role) bool  { return r == RoleOwner }
func (h Home) CheckVersion(expected int64) error {
	if h.Version != expected {
		return errors.New("home version conflict")
	}
	return nil
}
