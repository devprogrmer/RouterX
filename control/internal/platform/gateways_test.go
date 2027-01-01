package platform

import (
    "context"
    "database/sql"
    "fmt"
    "net/http/httptest"
    "net/url"
    "strings"
    "testing"
)

func TestGatewayContracts(t *testing.T){
    ctx:=t.Context()
    s:=database(t)
    s.gateways=map[string]exchange{}
    if _,err:=rial(1<<62);err==nil{t.Fatal("overflow")}
    _,err:=s.db.ExecContext(ctx,"INSERT INTO rx_plans VALUES('gateway-plan',12000,7,1,true)")
    must(t,err)
    for _,f:=range []struct{
        name,start,verify,ref,issue,confirmed,refund string
        amount int64
    }{
        {"zarinpal","/pg/v4/payment/request.json","/pg/v4/payment/verify.json","A00000000000000000000000000000000001",
            `{"data":{"code":100,"authority":"A00000000000000000000000000000000001"}}`,`{"data":{"code":100,"ref_id":123}}`,`{"data":{"code":100}}`,120000},
        {"zibal","/v1/request","/v1/verify","10001",`{"trackId":10001,"result":100}`,`{"amount":120000,"result":100,"status":1}`,"",120000},
        {"idpay","/v1.1/payment","/v1.1/payment/verify","fixtureid",`{"id":"fixtureid"}`,`{"status":100,"id":"fixtureid","amount":"120000","track_id":23}`,"",120000},
        {"payping","/v3/pay","/v3/pay/verify","fixturecode",`{"paymentCode":"fixturecode"}`,"","",12000},
        {"vandar","/api/v3/send","/api/v3/verify","fixturetoken",`{"status":1,"token":"fixturetoken"}`,`{"status":1,"amount":"120000.00","transId":31,"factorNumber":"%s"}`,"",120000},
        {"nextpay","/nx/gateway/token","/nx/gateway/verify","00000000-0000-4000-8000-000000000001",
            `{"code":-1,"trans_id":"00000000-0000-4000-8000-000000000001"}`,`{"code":0,"amount":12000,"order_id":"%s"}`,`{"code":-90,"amount":12000,"order_id":"%s"}`,12000},
    }{
        t.Run(f.name,func(t *testing.T){
            name:="gateway-"+f.name
            pass:=token()
            _,err:=s.register(ctx,name,pass,"",false)
            must(t,err)
            raw,err:=s.login(ctx,name,pass)
            must(t,err)
            var sale string
            count:=0
            fail:=true
            s.gateways[f.name]=func(_ context.Context,path string,p params)(int,[]byte,error){
                count++
                if path==f.start{
                    if p["amount"]!=f.amount && p["Amount"]!=f.amount{t.Fatal("currency")}
                    code:=200
                    if f.name=="idpay"{code=201}
                    return code,[]byte(f.issue),nil
                }
                if fail{return 503,nil,denied}
                b:=f.confirmed
                if path=="/pg/v4/payment/reverse.json" || p["refund_request"]=="yes_money_back"{b=f.refund
                }else if path!=f.verify{t.Fatal(path)}
                if f.name=="nextpay" || f.name=="vandar"{b=fmt.Sprintf(b,sale)}
                return 200,[]byte(b),nil
            }
            _,err=s.db.ExecContext(ctx,"INSERT INTO rx_gateways(provider,enabled,priority) VALUES($1,true,1) ON CONFLICT(provider) DO UPDATE SET enabled=true",f.name)
            must(t,err)
            must(t,s.gatewayHealth(ctx,f.name,true))
            must(t,s.authorized(ctx,raw,false,func(tx *sql.Tx,a account)error{
                var e error
                sale,_,e=order(ctx,tx,a,"gateway-plan","")
                if e!=nil{return e}
                _,e=reserveCheckout(ctx,tx,a,sale,f.name)
                return e
            }))
            must(t,s.initiate(ctx,sale,"https://fixture.invalid/return"))
            if s.initiate(ctx,sale,"") == nil || count!=1{t.Fatal("reissued")}
            apply:=func(ref string,reverse bool)error{return s.reconcileCheckout(ctx,f.name,sale,ref,"27",reverse)}
            if apply("wrong",false)==nil || count!=1 || apply(f.ref,false)==nil{t.Fatal("unverified callback")}
            if apply(f.ref,true)==nil || count!=2{t.Fatal("unpaid reversal reached provider")}
            fail=false
            values:=map[string]string{"order_id":sale,"Status":"OK","Authority":f.ref,"trackId":f.ref,
                "success":"1","trans_id":f.ref,"status":"10","id":f.ref,"payment_status":"OK","token":f.ref,
                "clientRefId":sale,"paymentCode":f.ref,"paymentRefId":"27"}
            var attempt string
            must(t,s.db.QueryRowContext(ctx,"UPDATE rx_checkout SET continue_until=now()-interval '1 hour' WHERE sale=$1 RETURNING attempt::text",sale).Scan(&attempt))
            h:=s.Handler()
            form:=url.Values{}
            for k,v:=range values{form.Set(k,v)}
            send:=func(method,query string)int{
                target:="https://checkout.invalid/return/"+attempt
                body:=""
                if method=="GET"{target+="?"+query}else{body=query}
                r:=httptest.NewRequest(method,target,strings.NewReader(body))
                if method=="POST"{r.Header.Set("Content-Type","application/x-www-form-urlencoded")}
                w:=httptest.NewRecorder()
                h.ServeHTTP(w,r)
                return w.Code
            }
            if send("GET",form.Encode()+"&order_id=other")!=400 || send("POST","order_id=other")!=400 || count!=2{t.Fatal("ambiguous or mismatched return")}
            if send("POST",form.Encode())!=204 || send("GET",form.Encode())!=204{t.Fatal("late or repeated return")}
            must(t,apply(f.ref,false))
            if count!=3{t.Fatal("duplicate verification")}
            if f.refund!=""{
                must(t,apply(f.ref,true))
                must(t,apply(f.ref,true))
                if count!=4{t.Fatal("duplicate reversal dispatch")}
                must(t,apply(f.ref,false))
            }
            if f.refund=="" && (apply(f.ref,true)==nil || count!=3){t.Fatal("unsupported reversal reached provider")}
            var active bool
            must(t,s.db.QueryRowContext(ctx,"SELECT active_until>now() FROM rx_accounts WHERE handle=$1",name).Scan(&active))
            if active!=(f.refund==""){t.Fatal("entitlement mismatch")}
            if f.name=="zarinpal"{
                // A second settled sale loses the provider response. Reopening
                // reconciliation must neither dispatch again nor revoke access.
                must(t,s.authorized(ctx,raw,false,func(tx *sql.Tx,a account)error{
                    var e error
                    sale,_,e=order(ctx,tx,a,"gateway-plan","")
                    if e!=nil{return e}
                    _,e=reserveCheckout(ctx,tx,a,sale,f.name)
                    return e
                }))
                ref:="A00000000000000000000000000000000002"
                _,err=s.db.ExecContext(ctx,"UPDATE rx_checkout SET dispatched=now(),reference=$2 WHERE sale=$1",sale,ref)
                must(t,err)
                must(t,apply(ref,false))
                calls:=0
                s.gateways[f.name]=func(context.Context,string,params)(int,[]byte,error){
                    calls++
                    return 0,nil,context.DeadlineExceeded
                }
                if apply(ref,true)==nil || apply(ref,true)==nil || calls!=1{t.Fatal("ambiguous refund replay")}
                var pending bool
                must(t,s.db.QueryRowContext(ctx,`SELECT reversal_dispatched IS NOT NULL AND reversed IS NULL
                    FROM rx_checkout JOIN rx_orders ON id=sale WHERE sale=$1`,sale).Scan(&pending))
                if !pending{t.Fatal("lost uncertain reversal")}
            }
            must(t,s.gatewayHealth(ctx,f.name,false))
        })
    }
}

func TestUncertainCheckout(t *testing.T){
    ctx:=t.Context()
    s:=database(t)
    attempts:=0
    send:=func(context.Context,string,params)(int,[]byte,error){
        attempts++
        return 0,nil,context.DeadlineExceeded
    }
    s.gateways=map[string]exchange{"zarinpal":send,"zibal":send}
    _,err:=s.db.ExecContext(ctx,`INSERT INTO rx_gateways(provider,enabled,priority)
        VALUES('zarinpal',true,0),('zibal',true,1) ON CONFLICT(provider)
        DO UPDATE SET priority=excluded.priority,healthy_until=NULL`)
    must(t,err)
    must(t,s.gatewayHealth(ctx,"zibal",true))
    _,err=s.db.ExecContext(ctx,"INSERT INTO rx_plans VALUES('timeout-plan',12000,7,1,true)")
    must(t,err)
    pass:=token()
    _,err=s.register(ctx,"timeout-player",pass,"",false)
    must(t,err)
    raw,err:=s.login(ctx,"timeout-player",pass)
    must(t,err)
    var sale string
    must(t,s.authorized(ctx,raw,false,func(tx *sql.Tx,a account)error{
        var e error
        sale,_,e=order(ctx,tx,a,"timeout-plan","")
        if e!=nil{return e}
        pick,e:=reserveCheckout(ctx,tx,a,sale,"")
        if pick!="zibal"{t.Fatal("unhealthy gateway")}
        return e
    }))
    if s.initiate(ctx,sale,"https://fixture.invalid/return")==nil{t.Fatal("timeout")}
    must(t,s.gatewayHealth(ctx,"zarinpal",true))
    if s.initiate(ctx,sale,"")==nil || attempts!=1{t.Fatal("fallback after dispatch")}
    if err=s.authorized(ctx,raw,false,func(tx *sql.Tx,a account)error{
        _,e:=reserveCheckout(ctx,tx,a,sale,"zarinpal")
        return e
    });err==nil{t.Fatal("second reservation")}
    if processors["zibal"].settled(checkout{Toman:1000},fields{
        "result":[]byte("100"),"status":[]byte("1"),"amount":[]byte("9999")},false){t.Fatal("short amount")}
}
