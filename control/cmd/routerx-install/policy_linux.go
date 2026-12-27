package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// Inspect the manager's merged settings, including local drop-ins. The
// generated fragment by itself cannot establish what systemd will start.
func effectivePolicy(service, output string) bool {
	props := make(map[string]string)
	for _, line := range strings.Split(strings.TrimSpace(output), "\n") {
		key, value, ok := strings.Cut(line, "=")
		if _, duplicate := props[key]; !ok || duplicate {
			return false
		}
		props[key] = value
	}
	user, present := props["User"]
	return present && (user == "" || user == strings.TrimSuffix(service, ".service")) &&
		props["DynamicUser"] == "yes" && props["NoNewPrivileges"] == "yes" &&
		props["ProtectSystem"] == "strict" && props["ProtectHome"] == "yes" &&
		props["PrivateDevices"] == "yes"
}

// DynamicUser can imply strict protection even when a drop-in requests
// weaker settings. Reject conflicting declarations as well as unsafe runtime
// values. Keep the manager's unit text private (it can include Environment).
func declaredPolicy(unit string) bool {
	required := map[string]string{
		"DynamicUser": "yes", "NoNewPrivileges": "yes", "ProtectSystem": "strict",
		"ProtectHome": "yes", "PrivateDevices": "yes",
	}
	for _, line := range strings.Split(unit, "\n") {
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		if want, managed := required[key]; key == "User" || (managed && strings.TrimSpace(value) != want) {
			return false
		}
	}
	return true
}

func requirePolicy(service string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "/usr/bin/systemctl", "show", "--all",
		"--property=User,DynamicUser,NoNewPrivileges,ProtectSystem,ProtectHome,PrivateDevices", service).Output()
	if err != nil || !effectivePolicy(service, string(out)) {
		return errors.New("unsafe effective service policy")
	}
	unit, err := exec.CommandContext(ctx, "/usr/bin/systemctl", "--no-pager", "cat", service).Output()
	if err != nil || len(unit) == 0 {
		return errors.New("cannot inspect service declarations")
	}
	if !declaredPolicy(string(unit)) {
		return errors.New("unsafe effective service policy: conflicting unit declaration")
	}
	return nil
}

// Report only fixed labels, never a path, address, credential or file content.
// No lock creation, repair, systemd mutation or database write during planning.
func preview(args []string, base, service, path string) error {
	var supervisor []byte
	binary, addr, err := verify(args, &supervisor)
	if err != nil {
		return err
	}
	role := args[1]
	if _, err := os.Lstat(base + pendingName); !errors.Is(err, os.ErrNotExist) {
		return errors.New("recover pending activation before planning")
	}
	revision, fragment := "install", "create"
	current, err := os.Readlink(base + "/current")
	if err == nil {
		if !installedVersion.MatchString(current) {
			return errors.New("invalid current version")
		}
		revision = "replace"
		if current == fmt.Sprintf("%s-%x", args[3], sha256.Sum256(binary)) {
			revision = "unchanged"
			exe, err := bounded(base+"/"+current+"/routerx-"+role, 128<<20)
			if err != nil || !bytes.Equal(exe, binary) {
				revision = "repair"
			}
			if supervisor != nil {
				manager, err := bounded(base+"/"+current+"/routerx-supervise", 128<<20)
				if err != nil || !bytes.Equal(manager, supervisor) {
					revision = "repair"
				}
			}
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return errors.New("cannot inspect current version")
	}
	before, err := bounded(path, 65536)
	if err == nil {
		if !ownedUnit(before, role, base) {
			return errors.New("foreign service unit")
		}
		fragment = "replace"
		if bytes.Equal(before, unit(role, base, addr, supervisor)) {
			fragment = "unchanged"
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return errors.New("cannot inspect service unit")
	}
	fmt.Println("verified bundle for", service)
	fmt.Printf("routerx-plan %s revision=%s unit=%s\n", service, revision, fragment)
	return nil
}
