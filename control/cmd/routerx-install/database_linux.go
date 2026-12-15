package main

import (
 "context"
 "crypto/tls"
 "crypto/x509"
 "encoding/pem"
 "errors"
 "fmt"
 "net/http"
 "net/netip"
 "os"
 "os/exec"
 "path/filepath"
 "regexp"
 "strings"
 "time"
)

// The managed profile uses the systemd identity over local PostgreSQL peer
// authentication. It never writes a password or changes pg_hba.conf.
const peerDSN = "host=/var/run/postgresql user=routerx-platform dbname=routerx_platform sslmode=disable\n"
const dbFile = config+"/platform/database"

func postgres(ctx context.Context, args ...string) *exec.Cmd {
 c:=exec.CommandContext(ctx,"/usr/sbin/runuser",append([]string{"-u","postgres","--"},args...)...)
 c.Dir="/"
 c.Env=[]string{"PATH=/usr/bin:/bin","LC_ALL=C","PGHOST=/var/run/postgresql","PGCONNECT_TIMEOUT=5"}
 return c
}

func provision(upgrade bool) error {
 ctx,cancel:=context.WithTimeout(context.Background(),45*time.Second)
 defer cancel()
 query:=func(sql string)(string,error){
  c:=postgres(ctx,"/usr/bin/psql","-X","-w","-At","-v","ON_ERROR_STOP=1","-d","postgres","-c",sql)
  b,e:=c.Output()
  if e!=nil{return "",errors.New("local PostgreSQL provisioning failed")}
  return strings.TrimSpace(string(b)),nil
 }
 existing,e:=bounded(dbFile,1024)
 if e!=nil && !errors.Is(e,os.ErrNotExist){return e}
 conflict:=errors.New("refusing to adopt foreign database, owner or connection settings")
 if e==nil && string(existing)!=peerDSN{return conflict}
 role,e:=query(`SELECT rolcanlogin AND NOT (rolsuper OR rolcreatedb OR rolcreaterole OR rolreplication OR rolbypassrls) AND rolpassword IS NULL AND NOT EXISTS(SELECT 1 FROM pg_auth_members WHERE member=r.oid) FROM pg_authid r WHERE rolname='routerx-platform'`)
 if e!=nil{return e}
 db,e:=query(`SELECT pg_get_userbyid(datdba) FROM pg_database WHERE datname='routerx_platform'`)
 if e!=nil{return e}
 if upgrade && (existing==nil || role=="" || db==""){return conflict}
 if existing==nil{
  if exec.Command("/usr/bin/getent","passwd","routerx-platform").Run()==nil{return conflict}
  if role!="" || db!=""{return conflict}
  // A root-owned intent record makes interrupted creates resumable.
  if err:=atomic(dbFile,[]byte(peerDSN),0600);err!=nil{return err}
 }
 if role=="" {
  if db!=""{return conflict}
  if _,e=query(`CREATE ROLE "routerx-platform" LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS`);e!=nil{return e}
 }else if role!="t"{return conflict}
 if db==""{
  if _,e=query(`CREATE DATABASE routerx_platform OWNER "routerx-platform" TEMPLATE template0`);e!=nil{return e}
 }else if db!="routerx-platform"{return conflict}
 _,e=query("REVOKE ALL ON DATABASE routerx_platform FROM PUBLIC")
 return e
}

const archiveDir = "/var/backups/routerx"

var archivePath = regexp.MustCompile("^/var/backups/routerx/platform-[0-9]{1,20}[.]dump$")

func verifyBackup(path string) error {
	if !archivePath.MatchString(path) {
		return errors.New("expected a managed platform archive")
	}
	return decodeArchive(path)
}

// Decode the custom archive, including table data. Do not execute SQL or
// emit account data to logs. The postgres child inherits only a read handle.
func decodeArchive(path string) error {
	if err := privateFile(archiveDir, true); err != nil {
		return err
	}
	if err := privateFile(path, false); err != nil {
		return err
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	cmd := postgres(ctx, "/usr/bin/pg_restore", "--format=custom", "--exit-on-error", "--file=/dev/null")
	cmd.Stdin = f
	if err := cmd.Run(); err != nil {
		return errors.New("cannot decode platform archive")
	}
	return nil
}

func backup() error {
 const dir=archiveDir
 if err:=os.MkdirAll(dir,0700);err!=nil{return err}
 if err:=privateFile(dir,true);err!=nil{return err}
 f,err:=os.CreateTemp(dir,".upgrade-*")
 if err!=nil{return err}
 defer os.Remove(f.Name())
 defer f.Close()
 ctx,cancel:=context.WithTimeout(context.Background(),5*time.Minute)
 defer cancel()
 cmd:=postgres(ctx,"/usr/bin/pg_dump","-w","-Fc","-d","routerx_platform")
 cmd.Stdout=f
 if err=cmd.Run();err!=nil{return errors.New("cannot back up platform before upgrade")}
 if err=f.Sync();err!=nil{return err}
 if err=f.Close();err!=nil{return err}
 if err=decodeArchive(f.Name());err!=nil{return err}
 return durableRename(f.Name(),filepath.Join(dir,fmt.Sprintf("platform-%d.dump",time.Now().UnixNano())))
}

func healthy(addr netip.AddrPort) error {
 data,e:=bounded(config+"/platform/leaf.pem",1<<20)
 if e!=nil{return e}
 block,_:=pem.Decode(data)
 if block==nil{return errors.New("missing platform certificate")}
 leaf,e:=x509.ParseCertificate(block.Bytes)
 if e!=nil{return e}
 name:=addr.Addr().String()
 if len(leaf.DNSNames)>0{name=leaf.DNSNames[0]}
 roots:=x509.NewCertPool()
 roots.AddCert(leaf)
 tr:=&http.Transport{TLSClientConfig:&tls.Config{RootCAs:roots,ServerName:name,MinVersion:tls.VersionTLS13}}
 defer tr.CloseIdleConnections()
 c:=&http.Client{Transport:tr, Timeout:3*time.Second, CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
 res,e:=c.Get("https://"+addr.String()+"/health")
 if e!=nil{return errors.New("platform TLS readiness failed")}
 defer res.Body.Close()
 if res.StatusCode!=http.StatusNoContent{return errors.New("platform schema not ready")}
 return nil
}
