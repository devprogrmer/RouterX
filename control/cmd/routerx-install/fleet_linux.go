package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"syscall"
	"time"
)

const fleetDir = "/var/lib/routerx-fleet"

var errFleet = errors.New("fleet operation refused")
var fleetAlias = regexp.MustCompile("^[a-z][a-z0-9-]{0,62}$")

// Host is a protected SSH alias. From and To identify the exact installed
// revision and service binary hash, including the approved rollback image.
type fleetMember struct {
	Host, Role, From, To string
}

type fleetPlan struct {
	Epoch uint64
	Waves [][]fleetMember
}

func readPlan(path, digest string) (fleetPlan, error) {
	var plan fleetPlan
	if privateFile(path, false) != nil {
		return plan, errFleet
	}
	raw, err := bounded(path, 128<<10)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != digest || json.Unmarshal(raw, &plan) != nil {
		return plan, errFleet
	}
	canonical, err := json.Marshal(plan)
	if err != nil || !bytes.Equal(bytes.TrimSpace(raw), canonical) || plan.Epoch == 0 ||
		len(plan.Waves) == 0 || len(plan.Waves) > 32 || len(plan.Waves[0]) != 1 {
		return plan, errFleet
	}
	seen := map[string]bool{}
	for _, wave := range plan.Waves {
		if len(wave) == 0 || len(wave) > 32 {
			return plan, errFleet
		}
		for _, m := range wave {
			key := m.Host + "/" + m.Role
			if seen[key] || !fleetAlias.MatchString(m.Host) || roles[m.Role] == nil ||
				!installedVersion.MatchString(m.From) || !installedVersion.MatchString(m.To) ||
				m.From[:40] == m.To[:40] {
				return plan, errFleet
			}
			seen[key] = true
		}
	}
	if len(seen) > 256 {
		return plan, errFleet
	}
	return plan, nil
}

type fleetEvent struct {
	At int64
	Operator, Action string
	Wave, Index int
}

type fleetState struct {
	Epoch uint64
	Digest, Phase string
	Wave, Done int
	Pending bool
	Events []fleetEvent
}

func saveFleet(path string, value any) error {
	raw, err := json.Marshal(value)
	if err != nil || len(raw) > 16<<20 {
		return errFleet
	}
	return atomic(path, raw, 0600)
}

func loadFleet(path string, value any) error {
	if err := privateFile(path, false); err != nil {
		return err
	}
	raw, err := bounded(path, 16<<20)
	if err != nil || json.Unmarshal(raw, value) != nil {
		return errFleet
	}
	canonical, err := json.Marshal(value)
	if err != nil || !bytes.Equal(raw, canonical) {
		return errFleet
	}
	return nil
}

// One protected management host owns a fleet. The journal and audit history
// share a single fsynced rename. A new epoch archives the terminal state.
func runFleet(args []string) error {
	if os.Geteuid() != 0 || len(args) != 3 || !trustedDirectory(fleetDir, 0700) {
		return errFleet
	}
	lock, err := os.Open(fleetDir)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return err
	}
	action, digest := args[0], args[1]
	wave, err := strconv.Atoi(args[2])
	if err != nil || wave < 1 {
		return errFleet
	}
	path := filepath.Join(fleetDir, "state.json")
	var state fleetState
	err = loadFleet(path, &state)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if action == "status" {
		if state.Digest != digest || state.Wave != wave || state.Epoch == 0 {
			return errFleet
		}
		return json.NewEncoder(os.Stdout).Encode(state)
	}
	plan, err := readPlan(filepath.Join(fleetDir, "plan.json"), digest)
	if err != nil || wave > len(plan.Waves) {
		return errFleet
	}
	if plan.Epoch > state.Epoch {
		if action != "advance" || wave != 1 {
			return errFleet
		}
		if state.Epoch != 0 {
			if state.Phase != "complete" && state.Phase != "reverted" {
				return errFleet
			}
			if err := saveFleet(fmt.Sprintf("%s/epoch-%d.json", fleetDir, state.Epoch), state); err != nil {
				return err
			}
		}
		state = fleetState{Epoch: plan.Epoch, Digest: digest, Phase: "ready"}
	}
	if plan.Epoch != state.Epoch || state.Digest != digest {
		return errFleet
	}
	operator := "root"
	if uid, err := strconv.ParseUint(os.Getenv("SUDO_UID"), 10, 32); err == nil {
		operator = strconv.FormatUint(uid, 10)
	}
	record := func(action string, index int) error {
		state.Events = append(state.Events, fleetEvent{time.Now().UnixNano(), operator, action, state.Wave, index})
		if err := saveFleet(path, state); err != nil {
			return err
		}
		fmt.Printf("fleet epoch=%d wave=%d index=%d action=%s\n", state.Epoch, state.Wave, index, action)
		return nil
	}
	return reconcileWave(plan, &state, action, wave, record, func(m fleetMember, verb string) error {
		return dispatch(m, digest, verb)
	})
}

func dispatch(m fleetMember, digest, verb string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	args := []string{"fleet-target", m.Role, m.Host, digest, verb}
	var cmd *exec.Cmd
	if m.Host == "local" {
		cmd = exec.CommandContext(ctx, "/proc/self/exe", args...)
	} else {
		// All remote arguments come from validated aliases, roles, a digest
		// and fixed verbs. Never accept inventory shell fragments or options.
		ssh := []string{"-T", "-oBatchMode=yes", "-oStrictHostKeyChecking=yes", "-oConnectTimeout=8",
			"--", m.Host, "/usr/bin/sudo", "-n", "/usr/local/sbin/routerx-install"}
		cmd = exec.CommandContext(ctx, "/usr/bin/ssh", append(ssh, args...)...)
	}
	cmd.WaitDelay = 2*time.Second
	if err := cmd.Run(); err != nil {
		return errFleet
	}
	return nil
}

// Done is a contiguous prefix. Pending is persisted BEFORE dispatch so a
// lost acknowledgement is reconciled at the target, never assumed successful.
func reconcileWave(plan fleetPlan, s *fleetState, action string, wave int,
	record func(string,int) error, send func(fleetMember,string) error) error {
	if wave < 1 || wave > len(plan.Waves) { return errFleet }
	var members []fleetMember
	for _, group := range plan.Waves[:wave] {
		members = append(members, group...)
	}
	if s.Done < 0 || s.Done > len(members) || s.Pending && s.Done == len(members) {
		return errFleet
	}
	switch action {
	case "advance":
		if s.Phase != "ready" || wave != s.Wave+1 || s.Pending || s.Done != len(members)-len(plan.Waves[wave-1]) {
			return errFleet
		}
		s.Wave = wave
	case "resume":
		if wave != s.Wave || s.Phase != "paused" && s.Phase != "running" {
			return errFleet
		}
	case "rollback":
		if s.Wave != wave || s.Phase == "reverted" {
			return errFleet
		}
		if s.Pending {
			s.Done++
			s.Pending = false
		}
		s.Phase = "reverting"
		if err := record("rollback", s.Done); err != nil { return err }
		for s.Done > 0 {
			i := s.Done-1
			if err := record("restore", i); err != nil { return err }
			if send(members[i], "restore") != nil {
				return errors.Join(errFleet, record("rollback-paused", i))
			}
			s.Done--
			if err := record("restored", i); err != nil { return err }
		}
		s.Phase = "reverted"
		return record("reverted", 0)
	default:
		return errFleet
	}
	s.Phase = "running"
	if err := record(action, s.Done); err != nil { return err }
	pause := func(reason string, index int) error {
		s.Phase = "paused"
		return errors.Join(errFleet, record(reason, index))
	}
	// Recheck earlier waves before expanding and again before committing.
	check := func() error {
		for i, m := range members {
			if s.Pending && i == s.Done { continue }
			verb := "before"
			if i < s.Done { verb = "after" }
			if send(m, verb) != nil { return pause("health-paused", i) }
		}
		return nil
	}
	if err := check(); err != nil { return err }
	for s.Done < len(members) {
		i := s.Done
		s.Pending = true
		if err := record("apply", i); err != nil { return err }
		if send(members[i], "apply") != nil { return pause("activation-paused", i) }
		s.Pending = false
		s.Done++
		if err := record("healthy", i); err != nil { return err }
	}
	if err := check(); err != nil { return err }
	s.Phase = "ready"
	if wave == len(plan.Waves) { s.Phase = "complete" }
	return record(s.Phase, s.Done)
}
