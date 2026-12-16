package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
)

const pendingName = "/.activation-pending"

var installedVersion = regexp.MustCompile("^[a-f0-9]{40}-[a-f0-9]{64}$")

// Only changes between two version directories are journaled. The previous
// executable stays in place. Credentials and database contents stay external.
type activation struct {
	Previous string
	Candidate string
	Unit []byte
}

func syncDirectory(path string) error {
	dir, err := os.Open(path)
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.Sync()
}

func durableRename(src, dst string) error {
	if err := os.Rename(src, dst); err != nil {
		return err
	}
	return syncDirectory(filepath.Dir(dst))
}

func privateFile(path string, directory bool) error {
	st, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if st.Sys().(*syscall.Stat_t).Uid != 0 || st.Mode().Perm()&0077 != 0 ||
		(directory && !st.IsDir()) || (!directory && !st.Mode().IsRegular()) {
		return errors.New("expected private root-owned path")
	}
	return nil
}

func (a activation) check(role, base, current string) (netip.AddrPort, error) {
	var zero netip.AddrPort
	bad := errors.New("cannot establish the previous RouterX installation")
	if !installedVersion.MatchString(a.Previous) || !installedVersion.MatchString(a.Candidate) ||
		a.Previous == a.Candidate || (current != a.Previous && current != a.Candidate) ||
		len(a.Unit) > 65536 || !ownedUnit(a.Unit,role,base) {
		return zero, bad
	}
	if role=="relay" && bytes.Contains(a.Unit,[]byte("\nExecStart="+base+"/current/routerx-supervise --supervise ")){
		manager,err:=bounded(filepath.Join(base,a.Previous,"routerx-supervise"),128<<20)
		if err!=nil || !bytes.Contains(a.Unit,[]byte(fmt.Sprintf("\n# Supervisor digest %x\n",sha256.Sum256(manager)))){return zero,bad}
	}
	exe := filepath.Join(base, a.Previous, "routerx-"+role)
	st, err := os.Lstat(exe)
	if err != nil || !st.Mode().IsRegular() || st.Mode().Perm()&0111 == 0 {
		return zero, bad
	}
	b, err := bounded(exe, 128<<20)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != a.Previous[41:] {
		return zero, bad
	}
	if role == "platform" {
		return platformAddress(a.Unit, base)
	}
	return zero, nil
}

func platformAddress(unit []byte, base string) (netip.AddrPort, error) {
	for _, line := range strings.Split(string(unit), "\n") {
		if rest, ok := strings.CutPrefix(line, "ExecStart="+base+"/current/routerx-platform "); ok {
			value, suffix, found := strings.Cut(rest, " ")
			addr, err := netip.ParseAddrPort(value)
			if found && suffix == "%d" && err == nil && addr.Addr().IsLoopback() && addr.Addr().Zone() == "" && addr.Port() > 0 {
				return addr, nil
			}
		}
	}
	return netip.AddrPort{}, errors.New("missing previous platform bind address")
}

func (a activation) begin(role, base string) error {
	if _, err := a.check(role, base, a.Previous); err != nil {
		return err
	}
	b, err := json.Marshal(a)
	if err != nil {
		return err
	}
	return atomic(base+pendingName, b, 0600)
}

func finishActivation(base string) error {
	if err := os.Remove(base+pendingName); err != nil {
		return err
	}
	return syncDirectory(base)
}

// Safe to retry after an interruption during recovery, including after
// switching the symlink back but before systemd has reloaded the old unit.
func recoverActivation(role, base, current string) (bool, error) {
	path := base+pendingName
	if err := privateFile(path, false); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		return false, err
	}
	b, err := bounded(path, 128<<10)
	if err != nil {
		return false, err
	}
	var a activation
	if err := json.Unmarshal(b, &a); err != nil {
		return false, errors.New("invalid activation record")
	}
	addr, err := a.check(role, base, current)
	if err != nil {
		return false, err
	}
	service := "routerx-"+role+".service"
	if err := switchVersion(base, a.Previous); err != nil {
		return false, err
	}
	if err := atomic(filepath.Join(system, service), a.Unit, 0644); err != nil {
		return false, err
	}
	// A failing candidate consumes the start burst of the shared unit.
	// systemd can retain Result=exit-code even after refusing a start for
	// rate limiting. Reset only this unit for the verified old image.
	if err := ctl("reset-failed", service); err != nil {
		return false, err
	}
	if err := activate(service); err != nil {
		return false, err
	}
	if role == "platform" {
		if err := healthy(addr); err != nil {
			return false, err
		}
	}
	if err := finishActivation(base); err != nil {
		return false, err
	}
	fmt.Println("routerx-recovered", service)
	return true, nil
}
