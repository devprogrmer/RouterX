package main

import (
	"strings"
	"testing"
)

func TestDeclaredUnitPolicy(t *testing.T) {
	const base = "[Service]\nDynamicUser=yes\nProtectSystem=strict\n"
	if !declaredPolicy(base + "# /run/systemd/system/example.service.d/local.conf\n[Service]\nEnvironment=MODE=local\n") {
		t.Fatal("rejected unrelated environment setting")
	}
	for _, line := range []string{"ProtectSystem=full", " ProtectSystem = no", "ProtectSystem=", "DynamicUser=no", "PrivateDevices=false", "User=root", "NoNewPrivileges=0", "ProtectHome=read-only"} {
		if declaredPolicy(base + "[Service]\n" + line + "\n") {
			t.Errorf("accepted conflicting declaration %q", line)
		}
	}
}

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
