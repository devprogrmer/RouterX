//go:build linux && hosted_staff

package platform

import (
    "crypto/x509"
    "database/sql"
    "encoding/json"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// Only compiled as a test binary in hosted workflows. Seed disposable identities for
// downstream portal and systemd tests. Production binaries cannot run this path.
func TestHostedStaffSetup(t *testing.T){
    if os.Getenv("RUNNER_ENVIRONMENT")!="github-hosted" || os.Getenv("GITHUB_ACTIONS")!="true"{t.Fatal("hosted fixture required")}
    work:=os.Getenv("RX_STAFF_LAB")
    if !filepath.IsAbs(work){t.Fatal("missing lab")}
    name,scope,folder,db:="operator","","server","routerx_portal"
    switch os.Getenv("RX_STAFF_ACTOR"){
    case "portal":
    case "release":
        name,scope="release_staff","publisher"
    case "checkout":
        folder,db="platform","rx_fixture"
    case "mobile-owner","mobile-reviewer":
        folder,db="platform",os.Getenv("RX_STAFF_DATABASE")
        if db!="rx_personal" && db!="rx_android"{t.Fatal("unknown mobile lab")}
        if os.Getenv("RX_STAFF_ACTOR")=="mobile-reviewer"{name,scope="mobile-reviewer","catalog-review"}
    default:t.Fatal("unknown lab")
    }
    dsn,e:=os.ReadFile(filepath.Join(work,folder,"database"))
    must(t,e)
    ctx:=t.Context()
    s,e:=Open(ctx,strings.TrimSpace(string(dsn)),nil)
    if e!=nil{t.Fatal("fixture connection failed")}
    defer s.Close()
    var id int64
    must(t,s.db.QueryRowContext(ctx,"SELECT id FROM rx_accounts WHERE current_database()=$1 AND handle=$2 AND privileged_enrolled_at IS NULL AND NOT blocked",db,name).Scan(&id))
    user,keys:=fixtureCredentials(t)
    must(t,s.transaction(ctx,func(tx *sql.Tx)error{return storeFixtureCredentials(ctx,tx,id,scope,user)}))
    private,e:=x509.MarshalPKCS8PrivateKey(keys[0].key)
    must(t,e)
    local,e:=os.OpenFile(filepath.Join(work,name+".fixture"),os.O_CREATE|os.O_EXCL|os.O_WRONLY,0600)
    must(t,e)
    defer local.Close()
    must(t,json.NewEncoder(local).Encode(map[string][]byte{"privateKey":private,"credentialId":keys[0].id,"userHandle":user.Handle}))
}
