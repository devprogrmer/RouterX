package platform

import (
    "context"
    "bytes"
    "encoding/json"
    "os/exec"
    "strings"
    "database/sql"
    "sync/atomic"
    "net/http/httptest"
    "testing"
    "time"
)

type fixtureInitiationReader struct {
    testGatewayEndpoint
    calls int
}

func (r *fixtureInitiationReader) lookup(_ context.Context, _ []byte, id checkoutIdentity) (checkoutIdentity, string, error) {
    r.calls++
    switch r.calls {
    case 1: id.Toman++
    case 2: id.Order = "different"
    case 3: id.Provider = "nextpay"
    case 4: id.Attempt = "wrong"
    case 5: return id, "", context.DeadlineExceeded
    }
    return id, "271828", nil
}

func TestCheckoutService(t *testing.T){
    ctx:=t.Context()
    s:=database(t)
    login:=func(name string)string{
        password:=token()
        _,e:=s.register(ctx,name,password,"",false);must(t,e)
        raw,e:=s.login(ctx,name,password);must(t,e)
        return raw
    }
    raw,other:=login("checkout-owner"),login("checkout-other")
    for _,limits:=range [][2]int{{4,10},{3,9},{-1,10},{1,301}}{
        e:=s.transaction(ctx,func(tx *sql.Tx)error{
            return s.changeCheckoutPolicy(ctx,tx,request{Provider:"global",ReservationMinutes:15,ContinuationMinutes:15,RetryLimit:limits[0],RetrySeconds:limits[1]})
        })
        if e==nil{t.Fatal("unsafe retry policy")}
    }
    _,err:=s.db.ExecContext(ctx,`INSERT INTO rx_plans VALUES('checkout-plan',12000,7,1,true);
        INSERT INTO rx_gateways(provider,enabled,priority,healthy_until)
        VALUES('zibal',true,1,now()+interval '1 minute')
        ON CONFLICT(provider) DO UPDATE SET enabled=true,healthy_until=excluded.healthy_until`)
    must(t,err)
    defer func(){
        _,e:=s.db.ExecContext(ctx,`UPDATE rx_gateways SET healthy_until=NULL WHERE provider='zibal';
            DELETE FROM rx_checkout_policy WHERE scope='zibal'`)
        must(t,e)
    }()
    sale:=func()string{
        var id string
        must(t,s.authorized(ctx,raw,false,func(tx *sql.Tx,a account)error{
            var e error
            id,_,e=order(ctx,tx,a,"checkout-plan","")
            return e
        }))
        return id
    }
    view:=func(session,id string)checkoutView{
        var v checkoutView
        e:=s.authorized(ctx,session,false,func(tx *sql.Tx,a account)error{
            var e error
            v,e=checkoutStatus(ctx,tx,a,id)
            return e
        })
        if (e==nil)!=(session==raw){t.Fatal("status authorization")}
        return v
    }
    var sent atomic.Int32
    var issued atomic.Value
    var confirmed atomic.Bool
    s.gateways=map[string]exchange{"zibal":func(_ context.Context,path string,p params)(int,[]byte,error){
        if path=="/v1/verify" && p["trackId"]==int64(314159) {
            if !confirmed.Load(){return 200,[]byte(`{"amount":119999,"result":100,"status":1}`),nil}
            return 200,[]byte(`{"amount":120000,"result":100,"status":1}`),nil
        }
        if path!="/v1/request" || p["amount"]!=int64(120000){return 0,nil,denied}
        if sent.Add(1)>1{return 0,nil,context.DeadlineExceeded}
        issued.Store(p["callbackUrl"])
        return 200,[]byte(`{"trackId":314159,"result":100}`),nil
    }}
    id:=sale()
    policyTx,e:=s.db.BeginTx(ctx,nil)
    must(t,e)
    defer policyTx.Rollback()
    var buyer account
    must(t,policyTx.QueryRowContext(ctx,"SELECT account FROM rx_orders WHERE id=$1",id).Scan(&buyer.ID))
    must(t,s.changeCheckoutPolicy(ctx,policyTx,request{Provider:"zibal",FailureThreshold:2,CooldownSeconds:60,FeeBps:15,Platform:"windows",Channel:"direct",MinToman:100,MaxToman:15000}))
    if _,e=reserveCheckoutFor(ctx,policyTx,buyer,id,"zibal","web");e==nil{t.Fatal("wrong platform")}
    _,e=reserveCheckoutFor(ctx,policyTx,buyer,id,"zibal","windows")
    must(t,e)
    for retry:=0;retry<3;retry++{
        _,e=policyTx.ExecContext(ctx,"UPDATE rx_checkout SET reserved_until=now(),retry_after=now() WHERE sale=$1",id)
        must(t,e)
        _,e=reserveCheckoutFor(ctx,policyTx,buyer,id,"zibal","windows")
        must(t,e)
    }
    _,e=policyTx.ExecContext(ctx,"UPDATE rx_checkout SET reserved_until=now(),retry_after=now() WHERE sale=$1",id)
    must(t,e)
    if _,e=reserveCheckoutFor(ctx,policyTx,buyer,id,"zibal","windows");e==nil{t.Fatal("fourth retry")}
    must(t,policyTx.Rollback())
    p:=request{Order:id,Provider:"zibal"}
    if _,e:=s.startCheckout(ctx,other,p);e==nil{t.Fatal("foreign checkout")}
    results:=make(chan error,2)
    for range 2{go func(){_,e:=s.startCheckout(ctx,raw,p);results<-e}()}
    first,second:=<-results,<-results
    if (first==nil)==(second==nil)||sent.Load()!=1{t.Fatal("duplicate or missing dispatch")}
    v:=view(raw,id)
    if v.State!="continue" || len(v.Continuation)!=36 || v.Expires==nil || v.Expires.Sub(v.ServerTime)>15*time.Minute{t.Fatal("continuation")}
    nav:=&fixtureNavigator{link:"https://gateway.invalid/pay/abcdef1234567890"}
    s.gatewayConfig.transports=map[string]gatewayTransport{"zibal":nav}
    hand:=request{Order:id,RequestKey:v.Continuation}
    issue:=func(){
        ticket,e:=s.checkoutHandoff(ctx,raw,hand,false)
        must(t,e)
        hand.Code=ticket.(checkoutTicket).Code
    }
    issue()
    if _,e:=s.checkoutHandoff(ctx,other,hand,true);e==nil{t.Fatal("foreign redemption")}
    staleTicket:=hand
    issue()
    if _,e:=s.checkoutHandoff(ctx,raw,staleTicket,true);e==nil{t.Fatal("superseded proof")}
    for range 2{go func(){_,e:=s.checkoutHandoff(ctx,raw,hand,true);results<-e}()}
    first,second=<-results,<-results
    if (first==nil)==(second==nil) || sent.Load()!=1{t.Fatal("handoff replay or new dispatch")}
    issue()
    _,err=s.db.ExecContext(ctx,"UPDATE rx_checkout SET handoff_until=now() WHERE sale=$1",id)
    must(t,err)
    if _,e:=s.checkoutHandoff(ctx,raw,hand,true);e==nil{t.Fatal("expired proof")}
    browser:=func(paid bool){
        server:=httptest.NewUnstartedServer(s.Handler())
        defer server.Close()
        origin:="https://localhost:"+strings.Split(server.Listener.Addr().String(),":")[1]
        server.StartTLS()
        input,e:=json.Marshal([]any{origin,raw,id,v.Continuation,paid})
        must(t,e)
        c,stop:=context.WithTimeout(ctx,45*time.Second)
        defer stop()
        cmd:=exec.CommandContext(c,"node","checkout-browser.mjs")
        cmd.Dir="../../../web"
        cmd.Stdin=bytes.NewReader(input)
        var progress bytes.Buffer
        cmd.Stdout=&progress
        if e=cmd.Run();e!=nil{t.Fatalf("checkout browser after %d steps: %v",progress.Len(),e)}
    }
    browser(false)
    view(other,id)
    change:=func(r,c int)error{return s.transaction(ctx,func(tx *sql.Tx)error{
        return s.changeCheckoutPolicy(ctx,tx,request{Provider:"zibal",ReservationMinutes:r,ContinuationMinutes:c})
    })}
    if change(4,15)==nil || change(15,61)==nil{t.Fatal("invalid policy")}
    must(t,change(5,60))
    if got:=view(raw,id);!got.Expires.Equal(*v.Expires)||got.Continuation!=v.Continuation{t.Fatal("snapshot changed")}
    _,err=s.db.ExecContext(ctx,`UPDATE rx_checkout SET continue_until=clock_timestamp() WHERE sale=$1`,id);must(t,err)
    if got:=view(raw,id);got.State!="expired"||got.Continuation!=""{t.Fatal("expired continuation")}
    if _,e:=s.startCheckout(ctx,raw,p);e==nil{t.Fatal("expired dispatch repeated")}
    h:=s.Handler()
    for suffix,want:=range map[string]int{"":303,"?paid=true":400}{
        r:=httptest.NewRequest("GET","https://checkout.invalid/payment-return/"+v.Continuation+suffix,nil)
        w:=httptest.NewRecorder()
        h.ServeHTTP(w,r)
        if w.Code!=want || want==303 && w.Header().Get("Location")!="/#"+v.Continuation{t.Fatal("unsafe app link fallback")}
    }
    callback,ok:=issued.Load().(string)
    if !ok || callback!="https://checkout.invalid/return/"+v.Continuation{t.Fatal("attempt binding")}
    deliver:=func()int{
        req:=httptest.NewRequest("GET",callback+"?success=1&trackId=314159",nil)
        w:=httptest.NewRecorder()
        h.ServeHTTP(w,req)
        return w.Code
    }
    if deliver()!=400{t.Fatal("provider amount mismatch")}
    var unpaid bool
    must(t,s.db.QueryRowContext(ctx,"SELECT paid IS NULL AND receipt IS NULL FROM rx_orders WHERE id=$1",id).Scan(&unpaid))
    if !unpaid{t.Fatal("mismatch changed order")}
    _,err=s.db.ExecContext(ctx,"UPDATE rx_checkout SET dispatched=now()-interval '10 years' WHERE sale=$1",id)
    must(t,err)
    if s.ReconcilePendingCheckout(ctx)==nil{t.Fatal("mismatched payment accepted by sweep")}
    var retryHeld bool
    must(t,s.db.QueryRowContext(ctx,`SELECT c.lookup_after>now() AND o.paid IS NULL AND c.reference='314159'
        FROM rx_checkout c JOIN rx_orders o ON o.id=c.sale WHERE c.sale=$1`,id).Scan(&retryHeld))
    if !retryHeld || sent.Load()!=1{t.Fatal("failed verification did not retain one pending attempt")}
    for _,outcome:=range []string{"cancelled","failed"}{
        nav.outcome=outcome
        nav.want=digest("checkout-fixture")
        s.gatewayConfig.resolver=testGatewayVault{credentialRef("zibal"):nav.want}
        _,err=s.db.ExecContext(ctx,"UPDATE rx_checkout SET lookup_after=NULL WHERE sale=$1",id)
        must(t,err)
        must(t,s.ReconcilePendingCheckout(ctx))
        if view(raw,id).State!=outcome || sent.Load()!=1{t.Fatal("wrong authenticated outcome")}
    }
    confirmed.Store(true)
    returnCodes:=make(chan int,6)
    for range 6{go func(){returnCodes<-deliver()}()}
    for range 6{if <-returnCodes!=204{t.Error("concurrent return")}}
    var events int
    must(t,s.db.QueryRowContext(ctx,`SELECT count(*) FROM rx_orders o JOIN rx_events e ON e.subject=o.account
        WHERE o.id=$1 AND o.receipt='zibal_314159' AND o.paid IS NOT NULL AND e.kind='subscription_paid'`,id).Scan(&events))
    if events!=1{t.Fatal("expected exactly one persisted grant")}
    browser(true)
    // A completed purchase must stay private after changing accounts.
    view(other,id)
    p.Order=sale()
    _,err=s.startCheckout(ctx,raw,p);must(t,err)
    if got:=view(raw,p.Order);got.State!="pending_verification"||got.Continuation!=""{t.Fatal("timeout treated as failure")}
    if _,e:=s.startCheckout(ctx,raw,p);e==nil||sent.Load()!=2{t.Fatal("ambiguous retry")}
    key:=digest(token())
    reader:=&fixtureInitiationReader{testGatewayEndpoint:testGatewayEndpoint{want:key}}
    s.gatewayConfig=gatewayRuntime{resolver:testGatewayVault{credentialRef("zibal"):key},
        transports:map[string]gatewayTransport{"zibal":reader}}
    allowPoll:=func(){
        _,e:=s.db.ExecContext(ctx,`UPDATE rx_checkout SET dispatched=now()-interval '1 minute',
            lookup_after=NULL WHERE sale=$1`,p.Order)
        must(t,e)
    }
    allowPoll()
    if _,err:=s.checkoutProgress(ctx,other,p);err==nil || reader.calls!=0{t.Fatal("foreign lookup")}
    pending:=view(raw,p.Order)
    for i:=1;i<=5;i++{
        allowPoll()
        for range 2 {
            got,e:=s.checkoutProgress(ctx,raw,p)
            must(t,e)
            if got.State!="pending_verification" || got.Continuation!="" || reader.calls!=i{
                t.Fatal("unverified lookup or duplicate poll")
            }
        }
    }
    allowPoll()
    recovered,e:=s.checkoutProgress(ctx,raw,p)
    must(t,e)
    if recovered.State!="continue" || len(recovered.Continuation)!=36 || !recovered.Expires.Equal(*pending.Expires) ||
        reader.calls!=6 || sent.Load()!=2 {t.Fatal("lost response not recovered in place")}
    if _,e=s.startCheckout(ctx,raw,p);e==nil || sent.Load()!=2{t.Fatal("reconciliation repeated dispatch")}
    id=sale()
    must(t,s.authorized(ctx,raw,false,func(tx *sql.Tx,a account)error{
        _,e:=reserveCheckout(ctx,tx,a,id,"zibal")
        return e
    }))
    var minutes int
    must(t,s.db.QueryRowContext(ctx,`UPDATE rx_checkout SET reserved_until=clock_timestamp()
        WHERE sale=$1 AND reserved_until<=clock_timestamp()+interval '5 minutes' RETURNING continuation_minutes`,id).Scan(&minutes))
    if minutes!=60 || s.initiate(ctx,id,"")==nil || sent.Load()!=2{t.Fatal("expired reservation")}
    var stale string
    must(t,s.db.QueryRowContext(ctx,"SELECT attempt::text FROM rx_checkout WHERE sale=$1",id).Scan(&stale))
    p.Order=id
    if _,e:=s.startCheckout(ctx,raw,p);e==nil{t.Fatal("early retry")}
    _,err=s.db.ExecContext(ctx,"UPDATE rx_checkout SET retry_after=now() WHERE sale=$1",id)
    must(t,err)
    if _,e:=s.startCheckout(ctx,other,p);e==nil{t.Fatal("foreign replacement")}
    if _,e:=s.startCheckout(ctx,raw,request{Order:id,Provider:"disabled"});e==nil{t.Fatal("invalid replacement")}
    // Pause the new worker before dispatch. The stale worker must be denied
    // by identity, even while the new reservation is otherwise dispatchable.
    must(t,s.authorized(ctx,raw,false,func(tx *sql.Tx,a account)error{
        _,e:=reserveCheckout(ctx,tx,a,id,"zibal")
        return e
    }))
    if view(raw,id).State!="reserved" || s.dispatchCheckout(ctx,id,"",stale)==nil || sent.Load()!=2{
        t.Fatal("stale worker claimed the new reservation")
    }
    _,err=s.db.ExecContext(ctx,"UPDATE rx_checkout SET reserved_until=now(),retry_after=now() WHERE sale=$1",id)
    must(t,err)
    // Both tabs see the same expired reservation after reopening checkout.
    for range 2{go func(){_,e:=s.startCheckout(ctx,raw,p);results<-e}()}
    first,second=<-results,<-results
    if (first==nil)==(second==nil) || sent.Load()!=3{t.Fatal("expected one replacement dispatch")}
    var archived int
    must(t,s.db.QueryRowContext(ctx,`SELECT count(*) FROM rx_expired_checkouts h JOIN rx_checkout c USING(sale)
        WHERE h.sale=$1 AND h.attempt::text=$2 AND h.provider='zibal' AND h.continuation_minutes=60
        AND h.expired_at>=h.reserved_until AND c.attempt<>h.attempt AND c.dispatched IS NOT NULL`,id,stale).Scan(&archived))
    if archived!=1 || s.dispatchCheckout(ctx,id,"",stale)==nil{t.Fatal("expired attempt not retired")}
    _,err=s.db.ExecContext(ctx,"UPDATE rx_checkout SET reserved_until=now(),continue_until=now() WHERE sale=$1",id)
    must(t,err)
    if _,e:=s.startCheckout(ctx,raw,p);e==nil || sent.Load()!=3 || view(raw,id).State!="pending_verification"{
        t.Fatal("uncertain dispatch replaced after expiration")
    }
}
type fixtureNavigator struct{
    testGatewayEndpoint
    link,outcome string
}
func (*fixtureNavigator) checkoutOrigin()string{return "https://gateway.invalid"}
func (n *fixtureNavigator) navigation(_ context.Context,id checkoutIdentity,ref string,end time.Time)(string,error){
    if id.Provider!="zibal" || id.Toman!=12000 || ref!="314159" || end.After(time.Now().Add(91*time.Second)){return "",denied}
    return n.link,nil
}
func TestPaymentDestination(t *testing.T){
    origin:="https://gateway.invalid"
    path:="/pay/abcdef1234567890"
    for _,link:=range []string{"http://gateway.invalid"+path,origin+".invalid"+path,origin+"@other.invalid"+path,
        origin+path+"?redirect=x",origin+path+"#x",origin+"/pay/../"+path,origin+"/pay/%61bcdef1234567890"}{
        if trustedPaymentURL(origin,link){t.Fatal("unsafe destination")}
    }
}
func (n *fixtureNavigator) disposition(_ context.Context,_ []byte,id checkoutIdentity,ref string)(checkoutIdentity,string,string,error){
    return id,ref,n.outcome,nil
}
