package platform

import (
    "bytes"
    "context"
    "encoding/json"
    "net/http/httptest"
    "os/exec"
    "strings"
    "testing"
    "time"
)

// Transport builds the embedded portal and provisions PostgreSQL before this suite.
// Keep the one-use fixture material off command lines and out of test diagnostics.
func TestOwnerBrowser(t *testing.T) {
    ctx,cancel:=context.WithTimeout(t.Context(),90*time.Second)
    defer cancel()
    s:=database(t)
    name,password:="browser-owner",token()
    _,err:=s.register(ctx,name,password,"",false)
    must(t,err)
    var id int64
    must(t,s.db.QueryRowContext(ctx,"UPDATE rx_accounts SET role='admin' WHERE handle=$1 RETURNING id",name).Scan(&id))
    defer func(){
        _,e:=s.db.Exec("UPDATE rx_accounts SET role='player' WHERE id=$1",id)
        must(t,e)
    }()
    permit,err:=s.IssueOwnerPermit(ctx,name)
    must(t,err)
    server:=httptest.NewUnstartedServer(s.Handler())
    defer server.Close()
    origin:="https://localhost:"+strings.Split(server.Listener.Addr().String(),":")[1]
    must(t,s.ConfigurePrivileged(origin))
    server.StartTLS()
    input,err:=json.Marshal([]string{origin,name,password,permit.Process+"."+permit.Secret})
    must(t,err)
    cmd:=exec.CommandContext(ctx,"node","owner-browser.mjs")
    cmd.Dir="../../../web"
    cmd.Stdin=bytes.NewReader(input)
    var progress bytes.Buffer
    cmd.Stdout=&progress
    if err:=cmd.Run();err!=nil{
        t.Fatalf("owner browser failed after %d checkpoints: %v",progress.Len(),err)
    }
    var tested int
    must(t,s.db.QueryRowContext(ctx,"SELECT count(*) FROM rx_privileged_keys WHERE account=$1 AND tested IS NOT NULL AND revoked IS NULL",id).Scan(&tested))
    if tested!=2{t.Fatal("expected two tested browser credentials")}
}
