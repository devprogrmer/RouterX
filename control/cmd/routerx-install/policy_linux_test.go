package main

import (
	"strings"
	"testing"
)

func TestEffectiveUnitPolicy(t *testing.T) {
	t.Parallel()
	const good = "DynamicUser=yes\nUser=routerx-control\nNoNewPrivileges=yes\nProtectSystem=strict\nPrivateDevices=yes\nProtectHome=yes\n"
	if !effectivePolicy("routerx-control.service", good) {
		t.Fatal("rejected managed identity")
	}
	for _, change := range []struct{ name, from, to string }{
		{"static", "DynamicUser=yes", "DynamicUser=no"},
		{"root", "User=routerx-control", "User=root"},
		{"privilege", "NoNewPrivileges=yes", "NoNewPrivileges=no"},
		{"filesystem", "ProtectSystem=strict", "ProtectSystem=full"},
		{"devices", "PrivateDevices=yes", "PrivateDevices=no"},
		{"missing", "ProtectHome=yes\n", ""},
		{"duplicate", "ProtectHome=yes", "ProtectHome=no\nProtectHome=yes"},
	} {
		t.Run(change.name, func(t *testing.T) {
			t.Parallel()
			if effectivePolicy("routerx-control.service", strings.Replace(good, change.from, change.to, 1)) {
				t.Errorf("accepted altered property %q", change.from)
			}
		})
	}
}
