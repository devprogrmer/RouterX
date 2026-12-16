package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"syscall"
	"time"

	"github.com/devprogrmer/RouterX/control/internal/fabric"
)

func livePlan(role string) bool {
	if role != "control" && role != "platform" {
		return false
	}
	_, err := os.Lstat(config + "/" + role + "/plans")
	return !errors.Is(err, os.ErrNotExist)
}

func trustedDirectory(dir string, mode os.FileMode) bool {
	st, err := os.Lstat(dir)
	return err == nil && st.IsDir() && st.Mode().Perm() == mode && st.Sys().(*syscall.Stat_t).Uid == 0
}

func checkPublication(role string) error {
	dir := config + "/" + role
	if !trustedDirectory(dir, 0700) || !trustedDirectory(dir+"/plans", 0755) {
		return fabric.Invalid
	}
	key, err := bounded(dir+"/fabric.pub", 32)
	if err != nil {
		return err
	}
	current, err := fabric.ReadSnapshot(dir + "/plans")
	if err != nil {
		return err
	}
	return fabric.ValidatePublication(key, nil, current, time.Now())
}

// Called under the install lock. Only the signed plan is visible through the
// private read-only mount. Its parent on the host is restricted to root.
func publish(role string, input io.Reader) error {
	dir := config + "/" + role
	if (role != "control" && role != "platform") || !trustedDirectory(dir, 0700) {
		return fabric.Invalid
	}
	key, err := bounded(dir+"/fabric.pub", 32)
	if err != nil {
		return err
	}
	next, err := io.ReadAll(io.LimitReader(input, 1<<20+1))
	if err != nil {
		return err
	}
	target := dir + "/plans"
	live := livePlan(role)
	var old []byte
	if live {
		if !trustedDirectory(target, 0755) {
			return fabric.Invalid
		}
		old, err = fabric.ReadSnapshot(target)
	} else {
		// Respect an existing startup credential during migration.
		old, err = fabric.ReadSnapshot(dir)
		if errors.Is(err, os.ErrNotExist) {
			err = nil
		}
	}
	if err != nil || fabric.ValidatePublication(key, old, next, time.Now()) != nil {
		return fabric.Invalid
	}
	if live {
		if bytes.Equal(old, next) {
			return syncDirectory(target)
		}
		if err = atomic(target+"/snapshot.signed", next, 0644); err != nil {
			return err
		}
	} else {
		stage, err := os.MkdirTemp(dir, ".plans-*")
		if err != nil {
			return err
		}
		defer os.Remove(stage)
		defer os.Remove(stage + "/snapshot.signed")
		if err = os.Chmod(stage, 0755); err != nil {
			return err
		}
		if err = atomic(stage+"/snapshot.signed", next, 0644); err != nil {
			return err
		}
		if err = durableRename(stage, target); err != nil {
			return err
		}
	}
	fmt.Println("routerx-published", role)
	return nil
}
