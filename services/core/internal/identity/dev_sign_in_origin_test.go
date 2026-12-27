package identity_test

import (
	"testing"

	"github.com/AndriiOpryshko/spilno/services/core/internal/identity"
)

func TestDevSignInServesOnlyThisMachine(t *testing.T) {
	for origin, accepted := range map[string]bool{
		"http://localhost:5180":             true,
		"https://localhost:8443":            true,
		"http://127.0.0.1:1":                true,
		"http://[::1]:5180":                 true,
		"https://osbb.example.com":          false,
		"http://osbb.example.com":           false,
		"http://localhost.example.com":      false,
		"http://localhost@evil.example.com": false,
		"http://127.0.0.1.example.com":      false,
		"http://192.168.1.5:5180":           false,
		"http://0.0.0.0:5180":               false,
		"ftp://localhost":                   false,
		"":                                  false,
		"http://[::1":                       false,
	} {
		if err := identity.CheckDevSignInOrigin(origin); (err == nil) != accepted {
			t.Errorf("CheckDevSignInOrigin(%q) = %v, want accepted %v", origin, err, accepted)
		}
		// The provider refuses the same origins; empty there means a test without a web app.
		if _, err := identity.DevSignInProvider("user@example.test", origin); origin != "" && (err == nil) != accepted {
			t.Errorf("DevSignInProvider(%q) error = %v, want accepted %v", origin, err, accepted)
		}
	}
}
