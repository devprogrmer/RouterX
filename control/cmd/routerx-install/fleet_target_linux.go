package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/devprogrmer/RouterX/control/internal/join"
)

const stages = "/var/lib/routerx-deploy"

type targetFence struct {
	Epoch uint64
	Digest string
	Restoring bool
}

func fleetBundle(role, version string) []string {
	return []string{"install",role,filepath.Join(stages,version[:40]),version[:40]}
}

// Called under the same exclusive lock as install, publish and recover.
// The local approver pins the plan and the SSH alias for this service.
func fleetTarget(args []string, base string) error {
	if len(args) != 5 { return errFleet }
	role, host, digest, op := args[1], args[2], args[3], args[4]
	dir := filepath.Join(config, role)
	if !trustedDirectory(dir,0700) || privateFile(dir+"/fleet.host",false) != nil { return errFleet }
	id, err := bounded(dir+"/fleet.host", 64)
	if err != nil || strings.TrimSpace(string(id)) != host { return errFleet }
	plan, err := readPlan(dir+"/fleet.json",digest)
	if err != nil { return err }
	var m fleetMember
	for _, wave := range plan.Waves {
		for _, member := range wave {
			if member.Role == role && member.Host == host { m = member }
		}
	}
	if m.Role == "" || !trustedDirectory(stages,0700) { return errFleet }
	path := base+"/.fleet-fence"
	var fence targetFence
	if err := loadFleet(path, &fence); err != nil && !errors.Is(err, os.ErrNotExist) { return err }
	same := fence.Epoch == plan.Epoch
	if fence.Epoch > plan.Epoch || same && (fence.Digest != digest || fence.Restoring && op != "restore") {
		return errFleet
	}
	current, err := os.Readlink(base+"/current")
	if err != nil || current != m.From && (!same || current != m.To) { return errFleet }
	want := m.From
	switch op {
	case "before":
		if current != m.From { return errFleet }
	case "after":
		if !same || current != m.To { return errFleet }
		want = m.To
	case "apply":
		want = m.To
	case "restore":
	default:
		return errFleet
	}
	// The rollback must remain usable even if the candidate is corrupt.
	versions := []string{m.From}
	if op != "restore" { versions = append(versions,m.To) }
	var addr netip.AddrPort
	var manager []byte
	for _, version := range versions {
		bundle := fleetBundle(role,version)
		if !trustedDirectory(bundle[2],0700) { return errFleet }
		var supervisor []byte
		binary, bind, err := verify(bundle, &supervisor)
		if err != nil || fmt.Sprintf("%x",sha256.Sum256(binary)) != version[41:] { return errFleet }
		if op == "apply" && current == m.From && version == m.From {
			if _, e := os.Lstat(base+pendingName); errors.Is(e, os.ErrNotExist) {
				if err := fleetHealthy(role,base,current,bind,supervisor); err != nil { return err }
			}
		}
		if want == version { addr, manager = bind, supervisor }
	}
	_, pending := os.Lstat(base+pendingName)
	if op == "before" || op == "after" {
		if !errors.Is(pending, os.ErrNotExist) { return errFleet }
	} else {
		if pending == nil {
			var a activation
			if !same || loadFleet(base+pendingName,&a) != nil ||
				!(a.Previous == m.From && a.Candidate == m.To || a.Previous == m.To && a.Candidate == m.From) {
				return errFleet
			}
		} else if !errors.Is(pending,os.ErrNotExist) { return pending }
		// Once rollback starts, even a delayed forward request is refused.
		if err := saveFleet(path,targetFence{plan.Epoch,digest,op=="restore"}); err != nil { return err }
		if pending == nil {
			if _, err := recoverActivation(role,base,current); err != nil { return err }
			current, err = os.Readlink(base+"/current")
			if err != nil { return err }
		}
		if current != want || op == "restore" {
			service := "routerx-"+role+".service"
			if err := runLocked(fleetBundle(role,want),role,base,service,filepath.Join(system,service),false,false); err != nil {
				return err
			}
		}
	}
	return fleetHealthy(role,base,want,addr,manager)
}

// Check the running inode as well as the symlink. A process left running
// from the previous release cannot attest to a newly selected candidate.
func fleetHealthy(role,base,want string, addr netip.AddrPort, manager []byte) error {
	service := "routerx-"+role+".service"
	current, err := os.Readlink(base+"/current")
	if err != nil || current != want { return errFleet }
	image := filepath.Join(base,want,"routerx-"+role)
	contents, err := bounded(image,128<<20)
	if err != nil || fmt.Sprintf("%x",sha256.Sum256(contents)) != want[41:] { return errFleet }
	if manager != nil {
		image = filepath.Join(base,want,"routerx-supervise")
		actual, err := bounded(image,128<<20)
		if err != nil || !bytes.Equal(manager,actual) { return errFleet }
	}
	expected, err := os.Stat(image)
	if err != nil || !expected.Mode().IsRegular() { return errFleet }
	installed, err := bounded(filepath.Join(system,service),65536)
	if err != nil || !bytes.Equal(installed,unit(role,base,addr,manager)) { return errFleet }
	if ctl("is-enabled","--quiet",service) != nil { return errFleet }
	pid := func() int {
		out, err := exec.Command("/usr/bin/systemctl","show","-p","MainPID","--value",service).Output()
		if err != nil { return 0 }
		id, err := strconv.Atoi(strings.TrimSpace(string(out)))
		if err != nil || id < 2 { return 0 }
		st, err := os.Stat(fmt.Sprintf("/proc/%d/exe",id))
		if err != nil || !os.SameFile(st,expected) { return 0 }
		return id
	}
	first := pid()
	if first == 0 || ctl("is-active","--quiet",service) != nil { return errFleet }
	switch role {
	case "platform":
		if err := healthy(addr); err != nil { return err }
	case "control":
		conn, err := net.DialTimeout("tcp",addr.String(),2*time.Second)
		if err != nil { return errFleet }
		if err := conn.Close(); err != nil { return err }
	case "node-agent":
		if err := join.CheckState(config+"/node-agent","/var/lib/private/routerx-node-agent"); err != nil { return errFleet }
	}
	if pid() != first { return errFleet }
	return nil
}
