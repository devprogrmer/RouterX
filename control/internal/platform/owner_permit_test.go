package platform

import (
    "context"
    "testing"
)

func TestOwnerPermit(t *testing.T) {
    ctx := t.Context()
    s := database(t)
    name, password := "permit-owner", token()
    _, err := s.register(ctx,name,password,"",false)
    must(t,err)
    if _,err=s.IssueOwnerPermit(ctx,name);err==nil{t.Fatal("player permit")}
    var id int64
    must(t,s.db.QueryRowContext(ctx,"UPDATE rx_accounts SET role='admin' WHERE handle=$1 RETURNING id",name).Scan(&id))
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
