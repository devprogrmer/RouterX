// Native Linux installer for the first single-host engineering profile.
package main

import (
 "github.com/devprogrmer/RouterX/control/internal/observe"
	"bytes"
	"github.com/devprogrmer/RouterX/control/internal/delivery"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"time"
)

const config = "/etc/routerx"
const system = "/etc/systemd/system"

var revisionPattern = regexp.MustCompile("^[0-9a-f]{40}$")
var roles = map[string][]string{
 "node-agent":{"trust.der","leaf.pem","key.pem","wire.key","fabric.pub","node.id","tls.name","controller"},
	"platform": {"database", "leaf.pem", "key.pem", "trust.der"},
	"control":  {"trust.der", "leaf.pem", "key.pem", "fabric.pub", "snapshot.signed"},
	"relay":    {"trust.der", "leaf.der", "key.der", "authority.pub", "game.grant"},
}

func main() {
 defer observe.Enable()()
 if len(os.Args)>1 && os.Args[1]=="verify-bundle"{
  if !verifyBundle(os.Args[2:]){fmt.Fprintln(os.Stderr,"invalid signed native bundle");os.Exit(1)}
  fmt.Println("verified signed native bundle")
  return
 }
 if len(os.Args)>1 && os.Args[1]=="--supervise"{
   if len(os.Args)!=4 || supervise(os.Args[2],os.Args[3])!=nil{fmt.Fprintln(os.Stderr,"relay supervision unavailable");os.Exit(1)}
   return
 }
 if _,e:=os.Lstat(config+"/relay/delivery.addr");!errors.Is(e,os.ErrNotExist){
   roles["relay"]=[]string{"trust.der","leaf.der","key.der","authority.pub","delivery.addr","delivery.name","delivery.peer","delivery.transport","delivery.pem","delivery.key","delivery-ca.der"}
 }
 if _,e:=os.Lstat(config+"/node-agent/health.addr");e==nil{roles["node-agent"]=append(roles["node-agent"],"health.addr")}
 if _,e:=os.Lstat(config+"/node-agent/enroll.url");e==nil{roles["node-agent"]=append(roles["node-agent"],"node-ca.pem","join-ca.pem","enroll.url")}
 if _,e:=os.Lstat(config+"/platform/node-ca.key");e==nil{roles["platform"]=append(roles["platform"],"node-ca.key","node-ca.pem")}
 if _,e:=os.Lstat(config+"/control/enrollment.database");e==nil{roles["control"]=append(roles["control"],"enrollment.database")}
 if _,e:=os.Lstat(config+"/platform/monitor.sha256");e==nil{roles["platform"]=append(roles["platform"],"monitor.sha256")}
 if _,e:=os.Lstat(config+"/platform/fabric.pub");e==nil{roles["platform"]=append(roles["platform"],"fabric.pub","snapshot.signed")}
 if _,err:=os.Lstat(config+"/platform/issuer.seed");err==nil{
 roles["platform"]=append(roles["platform"],"issuer.seed","catalog.pub","catalog.version","catalog.signed")
 if _,e:=os.Lstat(config+"/platform/delivery.json");e==nil{
  roles["platform"]=append(roles["platform"],"delivery.json")
  if _,e:=os.Lstat(config+"/platform/mobile.json");e==nil{roles["platform"]=append(roles["platform"],"mobile.json","mobile.seed","mobile.pub")}
 }
 }
	for _, role := range []string{"control", "platform"} {
		if livePlan(role) {
			roles[role] = slices.DeleteFunc(roles[role], func(s string) bool { return s == "snapshot.signed" })
		}
	}
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func unit(role, base string, addr netip.AddrPort, manager []byte) []byte {
	var b strings.Builder
	b.WriteString("[Unit]\nDescription=RouterX " + role + "\nAfter=network-online.target\n[Service]\nType=exec\nDynamicUser=yes\n")
	if role=="relay" && manager==nil {
		if proof,e:=bounded(config+"/relay/game.grant",384);e==nil{
			fmt.Fprintf(&b,"# Assignment digest %x\n",sha256.Sum256(proof))
		}
	}
	if livePlan(role) {
		fmt.Fprintf(&b, "BindReadOnlyPaths=%s/%s/plans:/run/routerx-%s-plans\nEnvironment=ROUTERX_LIVE_PLAN=1\n", config, role, role)
	}
	for _, file := range roles[role] {
		fmt.Fprintf(&b, "LoadCredential=%s:%s/%s/%s\n", file, config, role, file)
	}
	if manager!=nil{
  fmt.Fprintf(&b,"# Supervisor digest %x\n",sha256.Sum256(manager))
  b.WriteString("RuntimeDirectory=routerx-relay\nRuntimeDirectoryMode=0700\n")
  fmt.Fprintf(&b,"ExecStart=%s/current/routerx-supervise --supervise %s %%d\n",base,addr)
 }else if role=="node-agent"{
 b.WriteString("StateDirectory=routerx-node-agent\nStateDirectoryMode=0700\nRuntimeDirectory=routerx-node-agent\nRuntimeDirectoryMode=0700\nNetworkNamespacePath=/run/netns/routerx-fabric\nCapabilityBoundingSet=CAP_NET_ADMIN\nAmbientCapabilities=CAP_NET_ADMIN\n")
 fmt.Fprintf(&b,"ExecStart=%s/current/routerx-node-agent %%d /var/lib/routerx-node-agent --managed\n",base)
 }else{
 if data,e:=bounded(dbFile,1024); role=="platform" && e==nil && string(data)==peerDSN {
  fmt.Fprintf(&b,"ExecStartPre=%s/current/routerx-platform migrate %%d\n",base)
 }
 fmt.Fprintf(&b, "ExecStart=%s/current/routerx-%s %s %%d\n", base, role, addr)
	}
 b.WriteString("NoNewPrivileges=yes\nProtectSystem=strict\nProtectHome=yes\nPrivateTmp=yes\nPrivateDevices=yes\nProtectKernelTunables=yes\nProtectControlGroups=yes\nRestrictAddressFamilies=AF_INET AF_INET6 AF_UNIX AF_NETLINK\nUMask=0077\nLimitNOFILE=8192\nTasksMax=128\nRestart=on-failure\nRestartSec=5\n[Install]\nWantedBy=multi-user.target\n")
	return []byte(b.String())
}

func ctl(args ...string) error {
	c := exec.Command("/usr/bin/systemctl", args...)
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	return c.Run()
}

func run(args []string) error {
	if len(args) > 0 && args[0] == "fleet" {
		return runFleet(args[1:])
	}
	if len(args) < 2 || roles[args[1]] == nil {
		return errors.New("expected install|provision|dry-run|verify-backup|recover|uninstall control|relay|platform|node-agent [bundle revision]")
	}
	if runtime.GOARCH != "amd64" || os.Geteuid() != 0 {
		return errors.New("requires Linux x86_64 root")
	}
	role := args[1]
	base := "/opt/routerx/" + role
	service := "routerx-" + role + ".service"
	unitPath := filepath.Join(system, service)
	if args[0] == "dry-run" {
		return preview(args, base, service, unitPath)
	}
	if args[0] == "verify-backup" && role == "platform" && len(args) == 3 {
		return verifyBackup(args[2])
	}
	recoverOnly := args[0] == "recover" && len(args) == 2
	managed:=args[0]=="provision" && role=="platform"
 if args[0] != "install" && args[0] != "uninstall" && !managed && !recoverOnly && args[0] != "publish" && args[0] != "receive" && args[0] != "fleet-target" {
		return errors.New("unknown action")
	}
	lock, err := os.OpenFile("/run/routerx-install.lock", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return err
	}
	if args[0] == "fleet-target" {
		return fleetTarget(args, base)
	}
	return runLocked(args, role, base, service, unitPath, managed, recoverOnly)
}

// Keep the installer lock across fleet preconditions, recovery and activation.
func runLocked(args []string, role, base, service, unitPath string, managed, recoverOnly bool) error {
	if args[0] == "receive" {
		if role!="relay" || len(args)!=2 || !trustedDirectory(config+"/relay",0700){return errors.New("expected receive relay")}
		if _,e:=os.Lstat(base+pendingName);!errors.Is(e,os.ErrNotExist){return errors.New("recover pending activation first")}
		proof,e:=delivery.Pull(config+"/relay")
		if e!=nil{return e}
		path:=config+"/relay/game.grant"
		if old,e:=bounded(path,384);e==nil && bytes.Equal(old,proof){return nil}
		if e=atomic(path,proof,0600);e!=nil{return e}
		fmt.Println("routerx-received relay")
		return nil
	}
	if args[0] == "publish" {
		if len(args) != 2 && len(args) != 3 {
			return errors.New("expected publish control|platform [signed snapshot path]")
		}
		if _, e := os.Lstat(base+pendingName); !errors.Is(e, os.ErrNotExist) {
			return errors.New("recover pending upgrade before publication")
		}
		if len(args) == 3 {
			f, err := os.Open(args[2])
			if err != nil {
				return err
			}
			defer f.Close()
			st, err := f.Stat()
			if err != nil || !st.Mode().IsRegular() {
				return errors.New("invalid snapshot file")
			}
			return publish(role, f)
		}
		return publish(role, os.Stdin)
	}
	old, err := os.Readlink(base + "/current")
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	var binary,manager []byte
	var addr netip.AddrPort
	if args[0] == "uninstall" {
		if _, e := os.Lstat(base+pendingName); !errors.Is(e, os.ErrNotExist) {
			return errors.New("recover pending upgrade before removal")
		}
	} else {
		if !recoverOnly {
			binary, addr, err = verify(args,&manager)
			if err != nil {
				return err
			}
		}
		recovered, e := recoverActivation(role, base, old)
		if e != nil || recoverOnly {
			return e
		}
		if recovered {
			old, err = os.Readlink(base + "/current")
			if err != nil {
				return err
			}
		}
	}
	before, err := os.ReadFile(unitPath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if before != nil && !ownedUnit(before,role,base) {
		return errors.New("foreign service unit")
	}
	if args[0] == "uninstall" {
		if before == nil {
			return nil
		}
		if err = ctl("disable", "--now", service); err != nil {
			return err
		}
		if err = os.Remove(unitPath); err != nil {
			return err
		}
		if err = os.Remove(base + "/current"); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		fmt.Println("retained version history and credentials")
		return ctl("daemon-reload")
	}
	if managed {
  if err=provision(old!="");err!=nil{return err}
 }
 if err = os.MkdirAll(base, 0755); err != nil {
		return err
	}
	version := fmt.Sprintf("%s-%x", args[3], sha256.Sum256(binary))
	dir := filepath.Join(base, version)
	if err = os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	exe := filepath.Join(dir, "routerx-"+role)
	next := unit(role, base, addr,manager)
	if manager!=nil{
		path:=dir+"/routerx-supervise"
		prior,e:=bounded(path,128<<20)
		if e!=nil || !bytes.Equal(prior,manager){
			if err=atomic(path,manager,0755);err!=nil{return err}
		}
	}
	existing, _ := os.ReadFile(exe)
	if old == version && bytes.Equal(existing, binary) && bytes.Equal(next, before) && ctl("is-active", "--quiet", service) == nil && ctl("is-enabled", "--quiet", service) == nil {
		if err := requirePolicy(service); err != nil {
			return err
		}
  if role=="platform"{return healthy(addr)}
		return nil
	}
	if role=="platform" && old!="" && old!=version {
  data,e:=bounded(dbFile,1<<20)
  if e!=nil{return e}
  if string(data)==peerDSN {
   if e=backup();e!=nil{return e}
  }
 }
 if err = atomic(exe, binary, 0755); err != nil {
		return err
	}
	upgrading := old != "" && old != version
	if upgrading {
		record := activation{Previous: old, Candidate: version, Unit: before}
		if err = record.begin(role, base); err != nil {
			return err
		}
	}
	if err = switchVersion(base, version); err != nil {
		return err
	}
	if err = atomic(unitPath, next, 0644); err == nil {
		err = activate(service)
  if err==nil && role=="platform" {err=healthy(addr)}
	}
	if err == nil {
		if upgrading {
			if err = finishActivation(base); err != nil {
				return err
			}
		}
		fmt.Println("routerx-activated",service)
		return nil
	}
	fmt.Fprintln(os.Stderr, "activation failed, reverting")
	if upgrading {
		_, recoveryErr := recoverActivation(role, base, version)
		return errors.Join(err, recoveryErr)
	}
	if old != "" && before != nil {
		if e := switchVersion(base, old); e != nil {
			return errors.Join(err, e)
		}
		if e := atomic(unitPath, before, 0644); e != nil {
			return errors.Join(err, e)
		}
		if e := activate(service); e != nil {
			return errors.Join(err, e)
		}
		if role == "platform" {
			prior, e := platformAddress(before, base)
			if e != nil {
				return errors.Join(err, e)
			}
			return errors.Join(err, healthy(prior))
		}
		return err
	}
	stop := ctl("disable", "--now", service)
	return errors.Join(err, stop, os.Remove(unitPath), os.Remove(base+"/current"), ctl("daemon-reload"))
}

func activate(name string) error {
	if err := ctl("daemon-reload"); err != nil {
		return err
	}
	if err := requirePolicy(name); err != nil {
		return err
	}
	for _, op := range [][]string{{"enable", name}, {"restart", name}} {
		if err := ctl(op...); err != nil {
			if op[0] != "restart" {
				return err
			}
			// A sequence of explicit upgrades can exhaust the unit start burst.
			// Never change its rate settings or retry general activation failures.
			result, queryErr := exec.Command("/usr/bin/systemctl", "show", "--property=Result", "--value", name).Output()
			if queryErr != nil || strings.TrimSpace(string(result)) != "start-limit-hit" {
				return err
			}
			if resetErr := ctl("reset-failed", name); resetErr != nil {
				return errors.Join(err, resetErr)
			}
			if retryErr := ctl("restart", name); retryErr != nil {
				return errors.Join(err, retryErr)
			}
		}
	}
	time.Sleep(1200 * time.Millisecond)
	return ctl("is-active", "--quiet", name)
}

func atomic(path string, b []byte, mode os.FileMode) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".stage-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(b); err == nil {
		err = f.Chmod(mode)
	}
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil || closeErr != nil {
		return errors.Join(err, closeErr)
	}
	return durableRename(f.Name(), path)
}

func switchVersion(base, version string) error {
	dir, err := os.MkdirTemp(base, ".switch-*")
	if err != nil {
		return err
	}
	defer os.Remove(dir)
	link := dir + "/new"
	if err = os.Symlink(version, link); err != nil {
		return err
	}
	defer os.Remove(link)
	return durableRename(link, base+"/current")
}

func bounded(path string, max int64) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() || st.Size() > max {
		return nil, errors.New("invalid input file")
	}
	b, err := io.ReadAll(io.LimitReader(f, max+1))
	if int64(len(b)) > max {
		return nil, errors.New("oversized input")
	}
	return b, err
}

func verify(args []string,manager *[]byte) ([]byte, netip.AddrPort, error) {
	var zero netip.AddrPort
	bad := errors.New("invalid bundle, signature, revision or configuration")
	if len(args) != 4 || !revisionPattern.MatchString(args[3]) {
		return nil, zero, bad
	}
	role, dir := args[1], args[2]
	pub, e1 := bounded(config+"/release.pub", 32)
	sums, e2 := bounded(dir+"/SHA256SUMS", 1024)
	sig, e3 := bounded(dir+"/SHA256SUMS.sig", 64)
	if e1 != nil || e2 != nil || e3 != nil || len(pub) != 32 || !ed25519.Verify(pub, sums, sig) || !protectedFile(config+"/release.pub") {
		return nil, zero, bad
	}
	hashes := map[string]string{}
	for _, line := range strings.Split(strings.TrimSuffix(string(sums), "\n"), "\n") {
		hash, file, ok := strings.Cut(line, "  ")
		if !ok || len(hash) != 64 || hashes[file] != "" {
			return nil, zero, bad
		}
		hashes[file] = hash
	}
	name := "routerx-" + role
	binary, err := bounded(dir+"/"+name, 128<<20)
	if err != nil {
		return nil, zero, err
	}
	for file, b := range map[string][]byte{name: binary, "revision": []byte(args[3] + "\n")} {
		got := sha256.Sum256(b)
		if hashes[file] != hex.EncodeToString(got[:]) {
			return nil, zero, bad
		}
	}
	if role=="relay" && slices.Contains(roles[role],"delivery.addr"){
		data,e:=bounded(dir+"/routerx-install",128<<20)
		if e!=nil || hashes["routerx-install"]!=fmt.Sprintf("%x",sha256.Sum256(data)){return nil,zero,bad}
		if manager!=nil{*manager=data}
	}
	for _, file := range roles[role] {
		if args[0]=="provision" && role=="platform" && file=="database" {continue}
  if !credentialAllowed(config+"/"+role+"/"+file, file, pub) {
			return nil, zero, bad
		}
	}
	if livePlan(role) && checkPublication(role) != nil {
		return nil, zero, bad
	}
	if role=="node-agent"{
 for _,path:=range []string{"/usr/sbin/ip","/usr/sbin/nft","/usr/bin/wg","/run/netns/routerx-fabric"}{
 if _,e:=os.Stat(path);e!=nil{return nil,zero,e}
 }
 ns,e:=os.Stat("/run/netns/routerx-fabric")
 host,e2:=os.Stat("/proc/1/ns/net")
 if e!=nil || e2!=nil || os.SameFile(ns,host){return nil,zero,bad}
 read:=func(name string)string{b,e:=bounded(config+"/node-agent/"+name,255);if e!=nil{return ""};return strings.TrimSpace(string(b))}
 dest,e:=netip.ParseAddrPort(read("controller"))
 if e!=nil || dest.Port()==0 || dest.Addr().IsUnspecified() || dest.Addr().IsMulticast() || read("tls.name")=="" || !regexp.MustCompile("^[a-z0-9][a-z0-9-]{0,62}$").MatchString(read("node.id")){return nil,zero,bad}
 return binary,dest,nil
 }
 bind, err := bounded(config+"/"+role+"/bind", 128)
	if err != nil {
		return nil, zero, err
	}
	addr, err := netip.ParseAddrPort(strings.TrimSpace(string(bind)))
	if err != nil || addr.Port() == 0 || addr.Addr().Zone() != "" || !addr.Addr().IsLoopback() {
		return nil, zero, bad
	}
	return binary, addr, nil
}
