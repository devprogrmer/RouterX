package platform

import (
    "context"
    "os"
    "testing"
)

// Separate PostgreSQL namespaces exercise the real singleton bootstrap in each
// journey. The disposable Transport database owns all fixture schemas.
func ownerDatabase(t *testing.T)*Store{
    t.Helper()
    ctx:=t.Context()
    root:=database(t)
    schema:="owner_"+token()[:24]
    _,err:=root.db.ExecContext(ctx,"CREATE SCHEMA "+schema)
    must(t,err)
    s,err:=Open(ctx,os.Getenv("RX_TEST_DB")+" search_path="+schema,nil)
    must(t,err)
    t.Cleanup(func(){s.Close()})
    must(t,s.Migrate(ctx))
    must(t,s.Migrate(ctx))
    return s
}

func TestOwnerPermit(t *testing.T) {
    ctx := t.Context()
    s := ownerDatabase(t)
    name, password := "permit-owner", token()
    _, err := s.register(ctx,"other-player",password,"",false)
    must(t,err)
    if _,err=s.IssueOwnerPermit(ctx,"other-player");err==nil{t.Fatal("player permit")}
    _,err=s.Bootstrap(ctx,name,password)
    must(t,err)
    _,err=s.db.ExecContext(ctx,"UPDATE rx_accounts SET role='admin' WHERE handle='other-player'")
    must(t,err)
    must(t,s.Migrate(ctx))
    if _,err=s.IssueOwnerPermit(ctx,"other-player");err==nil{t.Fatal("role change conferred bootstrap authority")}
    var id int64
    must(t,s.db.QueryRowContext(ctx,"SELECT id FROM rx_accounts WHERE handle=$1 AND role='admin'",name).Scan(&id))
    defer func(){_,e:=s.db.ExecContext(context.Background(),"UPDATE rx_accounts SET role='player' WHERE id=$1",id);must(t,e)}()
    p,err:=s.IssueOwnerPermit(ctx,name)
    must(t,err)
    if _,err=s.IssueOwnerPermit(ctx,name);err==nil{t.Fatal("second live grant")}
    if _,err=s.claimOwnerPermit(ctx,name,token(),p);err==nil{t.Fatal("password not checked")}
    bad:=p
    bad.Process=token()
    if _,err=s.claimOwnerPermit(ctx,name,password,bad);err==nil{t.Fatal("foreign process")}
    _,err=s.db.ExecContext(ctx,"UPDATE rx_owner_permits SET expires=clock_timestamp() WHERE account=$1",id)
    must(t,err)
    if _,err=s.claimOwnerPermit(ctx,name,password,p);err==nil{t.Fatal("expired permit")}
    p,err=s.IssueOwnerPermit(ctx,name)
    must(t,err)
    done:=make(chan string,2)
    for range 2 {
        go func(){grant,_:=s.claimOwnerPermit(ctx,name,password,p);done<-grant}()
    }
    a,b:=<-done,<-done
    if (a=="")== (b==""){t.Fatal("expected one claim")}
    if _,err=s.claimOwnerPermit(ctx,name,password,p);err==nil{t.Fatal("replay")}
    _,err=s.db.ExecContext(ctx,"UPDATE rx_accounts SET privileged_enrolled_at=clock_timestamp() WHERE id=$1",id)
    must(t,err)
    _,err=s.db.ExecContext(ctx,"DELETE FROM rx_owner_permits WHERE account=$1",id)
    must(t,err)
    if _,err=s.IssueOwnerPermit(ctx,name);err==nil{t.Fatal("bootstrap reopened")}
}
