package private

import (
	"testing"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/account"
)

func TestSmartHomeEmailCanonicalization(t *testing.T) {
	if got := account.NormalizeEmail(" Owner@Example.COM "); got != "owner@example.com" {
		t.Fatalf("email canonicalization drifted: %q", got)
	}
}
