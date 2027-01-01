// Native platform service. Credentials come from systemd, never argv.
package main

import (
 "github.com/devprogrmer/RouterX/control/internal/observe"
	"bufio"
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
 "io"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/devprogrmer/RouterX/control/internal/advisor"
	"github.com/devprogrmer/RouterX/control/internal/platform"
)

func main() {
 defer observe.Enable()()
	if err:=run();err!=nil {
		if errors.Is(err,platform.ErrDraining){
			fmt.Fprintln(os.Stderr,"fabric admission paused, retry after existing leases finish")
			os.Exit(75)
		}
		fmt.Fprintln(os.Stderr, "platform failed, check credentials, migration and listener")
		os.Exit(1)
	}
}

func run() error {
	bad := errors.New("invalid arguments")
	if len(os.Args) != 3 {
		return bad
	}
	op, dir := os.Args[1], os.Args[2]
	raw, err := os.ReadFile(filepath.Join(dir, "database"))
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	startup, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	var model advisor.Provider
	if kind := os.Getenv("RX_MODEL_PROVIDER"); kind != "" && kind != "off" {
		var key []byte
		if kind != "local" {
			key, err = os.ReadFile(filepath.Join(dir, "provider"))
			if err != nil { key=nil }
        }
        model, err = advisor.New(kind, os.Getenv("RX_MODEL_URL"), os.Getenv("RX_MODEL_NAME"), strings.TrimSpace(string(key)), os.Getenv("RX_ALLOW_EXTERNAL_INFERENCE") == "yes")
        if err != nil {
            fmt.Fprintln(os.Stderr,"optional provider unavailable, using deterministic policy")
            model=nil
        }
    }
    s, err := platform.Open(startup, strings.TrimSpace(string(raw)), model)
	if err != nil {
		return err
	}
	defer s.Close()
    s.ControllerTarget(os.Getenv("RX_CONTROLLER_TARGET"))
	switch op {
	case "reconcile":
		st, err := os.Stdin.Stat()
		if err != nil || st.Mode()&os.ModeCharDevice != 0 {
			return bad
		}
		seed, err := io.ReadAll(io.LimitReader(os.Stdin, 33))
		defer clear(seed)
		if err != nil {
			return bad
		}
		signed, err := s.ReconcileFabric(startup, dir, seed)
		if err != nil {
			return err
		}
		_, err = os.Stdout.Write(signed)
		return err
 case "discover","discover-live":
  st,err:=os.Stdin.Stat()
  if err!=nil || st.Mode()&os.ModeCharDevice!=0{return bad}
  data,err:=io.ReadAll(io.LimitReader(os.Stdin,1<<20+1))
  if err!=nil{return err}
  if op=="discover-live"{return s.DiscoverLive(startup,dir,data)}
  return s.Discover(startup,dir,data)
 case "payment":
  st,err:=os.Stdin.Stat()
  if err!=nil || st.Mode()&os.ModeCharDevice!=0{return bad}
  key,err:=os.ReadFile(filepath.Join(dir,"payment.pub"))
  if err!=nil{return err}
  merchant,err:=os.ReadFile(filepath.Join(dir,"payment.merchant"))
  if err!=nil{return err}
  raw,err:=io.ReadAll(io.LimitReader(os.Stdin,513))
  if err!=nil{return err}
  return s.ImportPayment(startup,key,strings.TrimSpace(string(merchant)),raw)
 case "enable-renewal","stop-renewal":
  return s.AllowRenewal(startup,dir,op=="enable-renewal")
 case "invite":
  return s.Invite(startup,dir)
 case "revoke-issuer","recover-issuer","rotate-issuer":
  st,e:=os.Stdin.Stat()
  if e!=nil || st.Mode()&os.ModeCharDevice!=0{return bad}
  pins,e:=io.ReadAll(io.LimitReader(os.Stdin,97))
  if e!=nil{return bad}
  return s.ChangeIssuer(startup,op,pins)
 case "revoke-node":
  return s.RevokeNode(startup,dir)
 case "rotate-node-ca":
  return s.RotateNodeCA(startup,dir)
	case "migrate":
		return s.Migrate(startup)
	    case "owner-permit":
        // Require the local privileged console. Do not accept redirected
        // permit output or pass a credential via argv, stdout or the journal.
        if os.Geteuid()!=0 || os.Getenv("CI")!="" || os.Getenv("GITHUB_ACTIONS")!="" {return bad}
        tty,e:=os.OpenFile("/dev/tty",os.O_RDWR,0)
        if e!=nil{return bad}
        defer tty.Close()
        if _,e=fmt.Fprint(tty,"Owner handle: ");e!=nil{return bad}
        input:=bufio.NewScanner(tty)
        if !input.Scan(){return bad}
        permit,e:=s.IssueOwnerPermit(ctx,strings.TrimSpace(input.Text()))
        if e!=nil{return bad}
        _,e=fmt.Fprintln(tty,permit.Process+"."+permit.Secret)
        return e
    case "bootstrap":
		// Two lines from a secure pipe. Refuse terminal input or an output path
		// that could leak the initial recovery secret to the journal.
		st, err := os.Stdin.Stat()
		if err != nil || st.Mode()&os.ModeCharDevice != 0 {
			return bad
		}
		input := bufio.NewScanner(os.Stdin)
		if !input.Scan() {
			return bad
		}
		name := input.Text()
		if !input.Scan() {
			return bad
		}
		file, err := os.OpenFile(filepath.Join(dir, "initial-recovery"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return err
		}
		defer file.Close()
		code, err := s.Bootstrap(startup, name, input.Text())
		if err != nil {
			os.Remove(file.Name())
			return err
		}
		if _, err = file.WriteString(code + "\n"); err != nil {
			return err
		}
		return file.Sync()
	}
	if _,err:=os.Stat(filepath.Join(dir,"issuer.seed"));err==nil{
 if err=s.ConfigureCatalog(dir);err!=nil{return err}
 }else if !errors.Is(err,os.ErrNotExist){return err}
 if err=s.ConfigureEnrollment(dir);err!=nil{return err}
 if err=s.ConfigureMonitoring(dir);err!=nil{return err}
 if op=="phone-issuer" {return s.RunPhoneIssuer(ctx,dir)}
 if op=="enroll-phone" {
  in,e:=os.Stdin.Stat()
  if e!=nil || in.Mode()&os.ModeCharDevice!=0{return bad}
  out,e:=os.Stdout.Stat()
  if e!=nil || out.Mode()&os.ModeCharDevice!=0{return bad}
  raw,e:=io.ReadAll(io.LimitReader(os.Stdin,49153))
  if e!=nil{return bad}
  defer clear(raw)
  policy,e:=s.EnrollPhone(startup,dir,raw)
  if e!=nil{return bad}
  _,e=os.Stdout.Write(policy)
  return e
 }
 if err=s.ConfigureReleases(dir);err!=nil{return err}
 cert, err := tls.LoadX509KeyPair(filepath.Join(dir, "leaf.pem"), filepath.Join(dir, "key.pem"))
	if err != nil {
		return err
	}
	trust, err := os.ReadFile(filepath.Join(dir, "trust.der"))
	if err != nil {
		return err
	}
	ca, err := x509.ParseCertificate(trust)
	if err != nil {
		return err
	}
	roots := x509.NewCertPool()
	roots.AddCert(ca)
 if err=s.ConfigurePersonal(dir,roots);err!=nil{return err}
	if err=s.ConfigureGateways(startup,dir);err!=nil{return err}
    refreshGateways:=time.NewTicker(20*time.Second)
    defer refreshGateways.Stop()
    if origin:=os.Getenv("RX_PRIVILEGED_ORIGIN");origin!=""{
        if s.ConfigurePrivileged(origin)!=nil{return bad}
    }
    srv := &http.Server{Addr: op, Handler: s.Handler(), ReadHeaderTimeout: 4 * time.Second, ReadTimeout: 8 * time.Second,
		WriteTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16384,
		TLSConfig: &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS13, ClientCAs: roots, ClientAuth: tls.VerifyClientCertIfGiven}}
	done := make(chan error, 1)
	go func() { done <- srv.ListenAndServeTLS("", "") }()
    cleanup:=time.NewTicker(time.Minute)
    defer cleanup.Stop()
    for {
	select {
    case <-refreshGateways.C:
        probe,stop:=context.WithTimeout(ctx,8*time.Second)
        if s.RefreshGateways(probe)!=nil && ctx.Err()==nil {fmt.Fprintln(os.Stderr,"gateway refresh failed")}
        stop()
    case now:=<-cleanup.C:
        trials,finishTrials:=context.WithTimeout(ctx,3*time.Second)
        if s.SweepTrials(trials)!=nil && ctx.Err()==nil {fmt.Fprintln(os.Stderr,"trial retention and reminder sweep failed")}
        finishTrials()
        refunds,release:=context.WithTimeout(ctx,3*time.Second)
        if s.ExpireRefunds(refunds)!=nil && ctx.Err()==nil {fmt.Fprintln(os.Stderr,"refund expiry sweep failed")}
        release()
        sweep,finish:=context.WithTimeout(ctx,3*time.Second)
        err:=s.PurgeTelemetry(sweep,now)
        finish()
        if err!=nil && ctx.Err()==nil {fmt.Fprintln(os.Stderr,"telemetry retention sweep failed")}
        alerts,cancelAlerts:=context.WithTimeout(ctx,3*time.Second)
        if s.DeliverAlerts(alerts)!=nil && ctx.Err()==nil {fmt.Fprintln(os.Stderr,"notification delivery sweep failed")}
        cancelAlerts()
        payment,stopPayment:=context.WithTimeout(ctx,4*time.Second)
        if s.ReconcilePendingCheckout(payment)!=nil && ctx.Err()==nil {fmt.Fprintln(os.Stderr,"checkout verification remains pending")}
        stopPayment()
	case <-ctx.Done():
		drain, end := context.WithTimeout(context.Background(), 8*time.Second)
		defer end()
		return srv.Shutdown(drain)
	case err := <-done:
		return err
	}
    }
}
