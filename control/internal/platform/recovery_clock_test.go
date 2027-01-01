package platform

import (
    "context"
    "crypto/ed25519"
    "crypto/rand"
    "database/sql"
    "encoding/json"
    "testing"
    "time"
)

func TestRecoveryClock(t *testing.T){
    now:=time.Date(2027,1,1,0,0,0,0,time.UTC)
    at:=func(v time.Time)sql.NullTime{return sql.NullTime{Time:v,Valid:true}}
    p:=[]recoveryRecipient{{ID:1},{ID:2},{ID:3},{ID:4}}
    for i:=range p{p[i].Delivered=at(now)}
    zero:=recoveryClock{}
    denied:=func(c recoveryClock,when time.Time){
        t.Helper()
        if next,ok:=c.advance(when,1,p);ok || next.Started.Valid{t.Fatal("unqualified recovery advanced")}
    }
    p[0].Approved=at(now)
    p[1].Approved=at(now)
    denied(zero,now)
    p[2].Approved=at(now.Add(objectionDuration-voteDuration))
    denied(zero,now)
    p[2].Approved=at(now)
    p[3].Delivered=sql.NullTime{}
    denied(zero,now)
    p[3].Delivered=at(now)
    p[2].ID=2
    denied(zero,now)
    p[2].ID=3
    c,ok:=zero.advance(now,1,p)
    if ok||!c.Started.Valid{t.Fatal("window failed to open")}
    if _,ok=c.advance(now.Add(objectionDuration-time.Microsecond),1,p);ok{t.Fatal("short objection window")}
    if _,ok=c.advance(now.Add(objectionDuration),1,p);!ok{t.Fatal("full window rejected")}
    p[1].Withdrawn=at(now.Add(time.Hour))
    denied(c,now.Add(time.Hour))
    p[3].Approved=at(now.Add(2*time.Hour))
    next,ok:=zero.advance(now.Add(2*time.Hour),1,p)
    if ok||!next.Started.Time.Equal(now.Add(2*time.Hour)){t.Fatal("restoration did not reset timer")}
    if _,ok=next.advance(now.Add(objectionDuration),1,p);ok{t.Fatal("old window reused")}
    denied(next,now.Add(voteDuration))
    p[2].Approved=at(now.Add(voteDuration))
    p[3].Approved=p[2].Approved
    next,ok=c.advance(now.Add(voteDuration),1,p)
    if ok || !next.Started.Time.Equal(now.Add(voteDuration)){t.Fatal("unobserved quorum lapse")}
}

func TestTrusteeRecovery(t *testing.T){exerciseRecovery(t,"trustee")}

func exerciseRecovery(t *testing.T,mode string){
    oldPassword:=token()
    ctx:=t.Context()
    s:=ownerDatabase(t)
    _,err:=s.Bootstrap(ctx,"trust-owner",oldPassword)
    must(t,err)
    var owner int64
    must(t,s.db.QueryRowContext(ctx,"SELECT account FROM rx_initial_owner").Scan(&owner))
    var roster string
    var persons [3]int64
    var cases [3]string
    for i,name:=range []string{"trust-a","trust-b","trust-c"}{
        identity,_:=fixtureCredentials(t)
        credential,e:=json.Marshal(identity.Keys[0])
        must(t,e)
        _,err=s.register(ctx,name,token(),"",false)
        must(t,err)
        must(t,s.db.QueryRowContext(ctx,"INSERT INTO rx_identity_cases(account,user_handle,key_id,key_fingerprint,credential) SELECT id,$1,$2,$3,$4 FROM rx_accounts WHERE handle=$5 RETURNING case_id::text,account",identity.Handle,identity.Keys[0].ID,digest(string(identity.Keys[0].PublicKey)),credential,name).Scan(&cases[i],&persons[i]))
    }
    target:=cases[0]+","+cases[1]+","+cases[2]
    propose:=func(tx *sql.Tx)error{
        result,e:=proposeRoster(ctx,tx,account{ID:owner,Role:"admin"},target)
        if e!=nil{return e}
        roster=result.(map[string]string)["ID"]
        return nil
    }
    must(t,s.transaction(ctx,propose))
    statusFor:=func(actor account)map[string]any{
        t.Helper()
        var view map[string]any
        must(t,s.transaction(ctx,func(tx *sql.Tx)error{
            result,e:=s.trusteeAction(ctx,tx,actor,"",securityCommand{Action:"recovery-status"},nil)
            if e!=nil{return e}
            view=result.(map[string]any)
            return nil
        }))
        return view
    }
    administrator:=account{ID:owner,Role:"admin"}
    pending:=statusFor(administrator)
    if pending["Roster"]!="" || pending["PendingAfter"]==nil || pending["ID"]!=nil{t.Fatal("initial roster wait not visible")}
    if s.transaction(ctx,func(tx *sql.Tx)error{_,e:=currentRoster(ctx,tx,owner);return e})==nil{t.Fatal("early roster")}
    _,err=s.db.ExecContext(ctx,"UPDATE rx_trustee_rosters SET proposed=clock_timestamp()-interval '168 hours' WHERE id=$1",roster)
    must(t,err)
    must(t,s.transaction(ctx,func(tx *sql.Tx)error{_,e:=currentRoster(ctx,tx,owner);return e}))
    type result struct{id string;err error}
    done:=make(chan result,2)
    for _,actor:=range persons[:2]{
        go func(){
            var id string
            e:=s.transaction(ctx,func(tx *sql.Tx)error{
                if _,e:=lockRecovery(ctx,tx);e!=nil{return e}
                out,e:=startRecovery(ctx,tx,owner,actor,roster)
                if out!=nil{id=out.(map[string]string)["ID"]}
                return e
            })
            done<-result{id,e}
        }()
    }
    a,b:=<-done,<-done
    must(t,a.err);must(t,b.err)
    if (a.id=="")==(b.id==""){t.Fatal("concurrent recovery")}
    id:=a.id+b.id
    if s.transaction(ctx,propose)==nil{t.Fatal("roster change during recovery")}
    var count,votes int
    var initiator int64
    must(t,s.db.QueryRowContext(ctx,"SELECT initiator FROM rx_owner_recoveries WHERE id=$1",id).Scan(&initiator))
    must(t,s.db.QueryRowContext(ctx,"SELECT count(*),count(approved) FROM rx_recovery_recipients WHERE request_id=$1",id).Scan(&count,&votes))
    if votes!=0 || count!=4{t.Fatal("wrong vote or notification count")}
    decide:=func(actor int64,op string,want bool){
        t.Helper()
        must(t,s.transaction(ctx,func(tx *sql.Tx)error{
            out,e:=trusteeDecision(ctx,tx,owner,actor,id,op)
            if (out!=nil)!=want{t.Fatalf("unexpected %s",op)}
            return e
        }))
    }
    decide(initiator,"recovery-approve",true)
    decide(initiator,"recovery-approve",false)
    decide(persons[2],"recovery-approve",true)
    var opened sql.NullTime
    must(t,s.db.QueryRowContext(ctx,"SELECT window_start FROM rx_owner_recoveries WHERE id=$1",id).Scan(&opened))
    if opened.Valid{t.Fatal("missing delivery treated as success")}
    public, private, err := ed25519.GenerateKey(rand.Reader)
    must(t,err)
    receiver := recoveryReceiver{public:public}
    var receipts []deliveryConfirmation
    for _, person := range append(persons[:],owner) {
        c := deliveryConfirmation{Request:id, Recipient:person, Outcome:"delivered"}
        must(t,s.db.QueryRowContext(ctx,`SELECT delivery_id::text,gen_random_uuid()::text
            FROM rx_recovery_recipients WHERE request_id=$1 AND recipient=$2`,id,person).Scan(&c.Delivery,&c.Receipt))
        receipts = append(receipts,c)
    }
    confirm := func(c deliveryConfirmation) error {
        return receiver.confirm(ctx,s,c,ed25519.Sign(private,c.message()))
    }
    if confirm(receipts[0])==nil { t.Fatal("confirmation before dispatch") }
    sent:=lostSubmission{}
    dispatch:=func(want bool){
        t.Helper()
        ok,e:=receiver.dispatch(ctx,s,sent)
        must(t,e)
        if ok!=want { t.Fatal("unexpected delivery claim") }
    }
    for range receipts { dispatch(true) }
    dispatch(false)
    if len(sent)!=4 { t.Fatal("missing dispatch") }
    for _,r:=range receipts{
        n:=sent[r.Delivery]
        if n.Request!=id || n.Recipient!=r.Recipient || n.English=="" || n.Persian=="" { t.Fatal("incorrect notice binding") }
    }
    _,err=s.db.ExecContext(ctx,"UPDATE rx_recovery_recipients SET next_dispatch=clock_timestamp() WHERE delivery_id=$1",receipts[0].Delivery)
    must(t,err)
    dispatch(true)
    dispatch(false)
    if len(sent)!=4 { t.Fatal("retry changed idempotency key") }
    for attempt:=3;attempt<=6;attempt++{
        _,err=s.db.ExecContext(ctx,"UPDATE rx_recovery_recipients SET next_dispatch=clock_timestamp() WHERE delivery_id=$1",receipts[0].Delivery)
        must(t,err)
        dispatch(true)
    }
    _,err=s.db.ExecContext(ctx,"UPDATE rx_recovery_recipients SET next_dispatch=clock_timestamp() WHERE delivery_id=$1",receipts[0].Delivery)
    must(t,err)
    dispatch(false)
    var exhausted bool
    must(t,s.db.QueryRowContext(ctx,`SELECT dispatch_attempts=6 AND delivered IS NULL AND
        EXISTS(SELECT FROM rx_events WHERE subject=recipient AND kind='recovery_review_required')
        FROM rx_recovery_recipients WHERE delivery_id=$1`,receipts[0].Delivery).Scan(&exhausted))
    if !exhausted {t.Fatal("retry limit or review event missing")}
    otherPublic,otherPrivate,err:=ed25519.GenerateKey(rand.Reader)
    must(t,err)
    other:=recoveryReceiver{public:otherPublic}
    if other.confirm(ctx,s,receipts[0],ed25519.Sign(otherPrivate,receipts[0].message()))==nil { t.Fatal("unbound provider") }
    bad := receipts[0]
    bad.Outcome = "accepted"
    if confirm(bad)==nil { t.Fatal("submission mistaken for delivery") }
    bad = receipts[0]
    bad.Recipient = persons[1]
    if confirm(bad)==nil { t.Fatal("delivery redirected") }
    if receiver.confirm(ctx,s,receipts[0],make([]byte,ed25519.SignatureSize))==nil { t.Fatal("unsigned receipt") }
    for _, i := range []int{2,0,1} {
        must(t,confirm(receipts[i]))
    }
    must(t,s.db.QueryRowContext(ctx,"SELECT window_start FROM rx_owner_recoveries WHERE id=$1",id).Scan(&opened))
    if opened.Valid { t.Fatal("missing owner delivery") }
    must(t,s.transaction(ctx,func(tx *sql.Tx)error{
        slots,e:=recoveryDeliveryStatus(ctx,tx,id)
        if e==nil && slots!=([4]bool{false,true,true,true}){return denied}
        return e
    }))
    bad = receipts[3]
    bad.Receipt = receipts[0].Receipt
    if confirm(bad)==nil { t.Fatal("receipt reused") }
    results := make(chan error,2)
    for i:=0;i<2;i++ { go func(){results<-confirm(receipts[3])}() }
    for i:=0;i<2;i++ { must(t,<-results) }
    must(t,s.db.QueryRowContext(ctx,"SELECT window_start FROM rx_owner_recoveries WHERE id=$1",id).Scan(&opened))
    if !opened.Valid { t.Fatal("confirmed delivery did not open window") }
    must(t,confirm(receipts[0]))
    var unchanged bool
    must(t,s.db.QueryRowContext(ctx,`SELECT window_start=$2 AND completed IS NULL AND
        (SELECT count(*) FROM rx_events WHERE kind='recovery_delivered' AND subject IN
         (SELECT recipient FROM rx_recovery_recipients WHERE request_id=$1))=4
        FROM rx_owner_recoveries WHERE id=$1`,id,opened.Time).Scan(&unchanged))
    if !unchanged { t.Fatal("duplicate changed window or history") }
    if mode!="trustee"{exerciseReplacement(t,s,id,owner,oldPassword,mode=="browser");return}
    decide(persons[2],"recovery-object",true)
    closed:=statusFor(administrator)
    history:=closed["History"].([]recoveryOutcome)
    if len(history)!=1 || !history[0].Objected || history[0].Closed.Before(history[0].Opened) ||
        closed["ID"]!=nil || closed["PendingAfter"]!=nil{t.Fatal("objection history mismatch")}
    limited:=statusFor(account{ID:persons[0],Role:"player"})
    if limited["History"]!=nil || limited["PendingAfter"]!=nil || limited["DeliverySlots"]!=nil{t.Fatal("private recovery detail visible to trustee")}
    if confirm(receipts[3])==nil { t.Fatal("receipt after objection") }
    decide(initiator,"recovery-withdraw",false)
}

// Simulate an idempotent provider losing the response after accepting a send.
type lostSubmission map[string]recoveryNotice
func (m lostSubmission) Submit(ctx context.Context,n recoveryNotice)error{
    if previous,ok:=m[n.Delivery];ok{
        if previous!=n { return denied }
        return nil
    }
    m[n.Delivery]=n
    return context.DeadlineExceeded
}
