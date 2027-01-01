package platform

import (
    "context"
    "database/sql"
    "encoding/json"
    "math"
    "strconv"
    "strings"
    "time"

    "github.com/devprogrmer/RouterX/control/internal/advisor"
)

// A provider-bound transport owns its own protected credential. It injects
// authentication at the boundary. Neither SQL nor the browser receives a key.
// No network transport is installed pending merchant qualification (E06).
type exchange func(context.Context,string,map[string]any)(int,[]byte,error)

type checkout struct { Order, Provider, Reference string; Toman int64 }
type processor struct {
    start func(checkout,string)(string,map[string]any)
    reference func(map[string]json.RawMessage)string
    verify func(checkout,string,bool)(string,map[string]any)
    settled func(checkout,map[string]json.RawMessage,bool)bool
    created int
}

func rial(toman int64)(int64,error){
    if toman<=0 || toman>math.MaxInt64/10{return 0,denied}
    return toman*10,nil
}

type fields = map[string]json.RawMessage
type params = map[string]any

func field(m fields,k string)string{
    if len(m[k])==0 || string(m[k])=="null"{return ""}
    var s string
    if json.Unmarshal(m[k],&s)==nil{return s}
    return string(m[k])
}
func nested(m fields)fields{
    var data fields
    if json.Unmarshal(m["data"],&data)!=nil{return nil}
    return data
}
func decimal(n int64)string{return strconv.FormatInt(n,10)}
func positive(s string)bool{
    n,err:=strconv.ParseInt(s,10,64)
    return err==nil && n>0 && decimal(n)==s
}

var processors=map[string]processor{
    "zarinpal":{
        start:func(c checkout,url string)(string,params){
            return "/pg/v4/payment/request.json",params{"amount":c.Toman*10,"description":"RouterX","callback_url":url}
        },
        reference:func(m fields)string{
            d:=nested(m)
            ref:=field(d,"authority")
            if field(d,"code")=="100" && len(ref)==36 && strings.ContainsAny(ref[:1],"AS"){return ref}
            return ""
        },
        verify:func(c checkout,_ string,reverse bool)(string,params){
            p:=params{"authority":c.Reference}
            if reverse{return "/pg/v4/payment/reverse.json",p}
            p["amount"]=c.Toman*10
            return "/pg/v4/payment/verify.json",p
        },
        settled:func(_ checkout,m fields,reverse bool)bool{
            d:=nested(m)
            return field(d,"code")=="100" && (reverse || positive(field(d,"ref_id")))
        },created:200,
    },
    "zibal":{
        start:func(c checkout,url string)(string,params){
            return "/v1/request",params{"amount":c.Toman*10,"callbackUrl":url}
        },
        reference:func(m fields)string{
            if field(m,"result")=="100" && positive(field(m,"trackId")){return field(m,"trackId")}
            return ""
        },
        verify:func(c checkout,_ string,reverse bool)(string,params){
            if reverse{return "",nil}
            id,_:=strconv.ParseInt(c.Reference,10,64)
            return "/v1/verify",params{"trackId":id}
        },
        settled:func(c checkout,m fields,_ bool)bool{
            return field(m,"result")=="100" && field(m,"status")=="1" && field(m,"amount")==decimal(c.Toman*10)
        },created:200,
    },
    "nextpay":{
        start:func(c checkout,url string)(string,params){
            return "/nx/gateway/token",params{"amount":c.Toman,"order_id":c.Order,"callback_uri":url}
        },
        reference:func(m fields)string{
            if field(m,"code")=="-1" && len(field(m,"trans_id"))==36{return field(m,"trans_id")}
            return ""
        },
        verify:func(c checkout,_ string,reverse bool)(string,params){
            p:=params{"trans_id":c.Reference,"amount":c.Toman}
            if reverse{p["refund_request"]="yes_money_back"}
            return "/nx/gateway/verify",p
        },
        settled:func(c checkout,m fields,reverse bool)bool{
            code:="0"
            if reverse{code="-90"}
            return field(m,"code")==code && field(m,"order_id")==c.Order && field(m,"amount")==decimal(c.Toman)
        },created:200,
    },
    "vandar":{
        start:func(c checkout,url string)(string,params){
            return "/api/v3/send",params{"amount":c.Toman*10,"factorNumber":c.Order,"callback_url":url}
        },
        reference:func(m fields)string{
            if field(m,"status")=="1"{return field(m,"token")}
            return ""
        },
        verify:func(c checkout,_ string,reverse bool)(string,params){
            if reverse{return "",nil}
            return "/api/v3/verify",params{"token":c.Reference}
        },
        settled:func(c checkout,m fields,_ bool)bool{
            return field(m,"status")=="1" && positive(field(m,"transId")) && field(m,"factorNumber")==c.Order &&
                strings.TrimSuffix(field(m,"amount"),".00")==decimal(c.Toman*10)
        },created:200,
    },
    "idpay":{
        start:func(c checkout,url string)(string,params){
            return "/v1.1/payment",params{"amount":c.Toman*10,"order_id":c.Order,"callback":url}
        },
        reference:func(m fields)string{return field(m,"id")},
        verify:func(c checkout,_ string,reverse bool)(string,params){
            if reverse{return "",nil}
            return "/v1.1/payment/verify",params{"id":c.Reference,"order_id":c.Order}
        },
        settled:func(c checkout,m fields,_ bool)bool{
            return field(m,"status")=="100" && field(m,"id")==c.Reference && positive(field(m,"track_id")) && field(m,"amount")==decimal(c.Toman*10)
        },created:201,
    },
    "payping":{
        start:func(c checkout,url string)(string,params){
            return "/v3/pay",params{"Amount":c.Toman,"ClientRefId":c.Order,"ReturnUrl":url}
        },
        reference:func(m fields)string{return field(m,"paymentCode")},
        verify:func(c checkout,ref string,reverse bool)(string,params){
            if reverse || !positive(ref){return "",nil}
            return "/v3/pay/verify",params{"PaymentCode":c.Reference,"PaymentRefId":ref,"Amount":c.Toman}
        },
        // The published v3 client uses HTTP 200 from verify with the
        // stored payment code, callback reference and expected amount.
        settled:func(_ checkout,_ fields,_ bool)bool{return true},created:200,
    },
}

func callProvider(ctx context.Context,send exchange,path string,p params,want int)(fields,error){
    if path=="" || send==nil{return nil,denied}
    ctx,cancel:=context.WithTimeout(ctx,5*time.Second)
    defer cancel()
    code,b,err:=send(ctx,path,p)
    if path=="/v3/pay/verify" && err==nil && code==200{return fields{},nil}
    var m fields
    if err!=nil || code!=want || len(b)>16384 || !advisor.UniqueJSON(b) || json.Unmarshal(b,&m)!=nil || m==nil{return nil,denied}
    return m,nil
}

// The trusted adapter monitor renews a short, fail-closed health lease.
func (s *Store) gatewayHealth(ctx context.Context,provider string,healthy bool)error{
    if s.gateways[provider]==nil{return denied}
    _,err:=s.db.ExecContext(ctx,`UPDATE rx_gateways SET healthy_until=
        CASE WHEN $2 THEN now()+interval '60 seconds' END WHERE provider=$1`,provider,healthy)
    return err
}

// Reserve exactly one attempt under the account lock. Never retry issuance
// or switch gateways after dispatch, including after a timeout or restart.
func reserveCheckout(ctx context.Context,tx *sql.Tx,a account,order,choice string)(string,error){
    return reserveCheckoutFor(ctx,tx,a,order,choice,"web")
}

func reserveCheckoutFor(ctx context.Context,tx *sql.Tx,a account,order,choice,surface string)(string,error){
    if surface==""{surface="web"}
    if surface!="web" && surface!="windows" && surface!="android"{return "",denied}
    // Retire only an owned, expired reservation that never left the server.
    // A concurrent dispatch must win the same row lock. Failure to select or
    // validate a replacement rolls back both the archive and the deletion.
    _,e:=tx.ExecContext(ctx,`WITH retired AS (
        DELETE FROM rx_checkout c USING rx_orders o
        WHERE c.sale=$1 AND o.id=c.sale AND o.account=$2 AND o.paid IS NULL AND o.reversed IS NULL
        AND c.reserved_until<=clock_timestamp() AND c.dispatched IS NULL AND c.reference IS NULL
        AND c.retry_after<=clock_timestamp() AND (SELECT count(*) FROM rx_expired_checkouts h WHERE h.sale=c.sale)<c.retry_limit
        AND c.continue_until IS NULL AND c.reversal_dispatched IS NULL
        RETURNING c.attempt,c.sale,c.provider,c.reserved_until,c.continuation_minutes
    ) INSERT INTO rx_expired_checkouts(attempt,sale,provider,reserved_until,continuation_minutes)
        SELECT attempt,sale,provider,reserved_until,continuation_minutes FROM retired`,order,a.ID)
    if e!=nil{return "",denied}
    var selected string
    err:=tx.QueryRowContext(ctx,`INSERT INTO rx_checkout(sale,provider,reserved_until,continuation_minutes,retry_after,retry_limit,suggest_alternative)
        SELECT o.id,g.provider,clock_timestamp()+make_interval(mins=>coalesce(p.reservation_minutes,d.reservation_minutes)),
            coalesce(p.continuation_minutes,d.continuation_minutes),clock_timestamp()+make_interval(secs=>d.retry_seconds),d.retry_limit,d.suggest_alternative
        FROM rx_orders o CROSS JOIN rx_gateways g
        JOIN rx_checkout_policy d ON d.scope='global'
        LEFT JOIN rx_checkout_policy p ON p.scope=g.provider
        WHERE o.id=$1 AND o.account=$2 AND o.paid IS NULL AND o.reversed IS NULL AND g.enabled
        AND g.healthy_until>clock_timestamp() AND ($3='' OR g.provider=$3)
        AND g.distribution='direct' AND (g.surface='all' OR g.surface=$4)
        AND o.toman>=g.min_toman AND (g.max_toman IS NULL OR o.toman<=g.max_toman)
        ORDER BY g.priority,g.fee_bps,g.provider LIMIT 1 RETURNING provider`,order,a.ID,choice,surface).Scan(&selected)
    if err!=nil{return "",denied}
    return selected,audit(ctx,tx,a.ID,a.ID,"checkout_"+selected)
}

func (s *Store) initiate(ctx context.Context,order,callback string)error{
    return s.dispatchCheckout(ctx,order,callback,"")
}

func (s *Store) dispatchCheckout(ctx context.Context,order,callback,attempt string)error{
    var c checkout
    err:=s.db.QueryRowContext(ctx,`UPDATE rx_checkout c SET dispatched=clock_timestamp(),
        continue_until=clock_timestamp()+make_interval(mins=>c.continuation_minutes)
        FROM rx_orders o WHERE c.sale=$1 AND o.id=c.sale AND c.dispatched IS NULL
        AND ($2='' OR c.attempt::text=$2) AND c.reserved_until>clock_timestamp()
        AND o.paid IS NULL AND o.reversed IS NULL AND EXISTS(SELECT FROM rx_gateways g
        WHERE g.provider=c.provider AND enabled AND healthy_until>clock_timestamp())
        RETURNING o.id,o.toman,c.provider`,order,attempt).Scan(&c.Order,&c.Toman,&c.Provider)
    if err!=nil{return denied}
    if _,err=rial(c.Toman);err!=nil{return err}
    adapter,ok:=processors[c.Provider]
    if !ok{return denied}
    path,p:=adapter.start(c,callback)
    m,err:=callProvider(ctx,s.gateways[c.Provider],path,p,adapter.created)
    if err!=nil{return denied}
    ref:=adapter.reference(m)
    if !receiptID.MatchString(ref) || ref=="null"{return denied}
    _,err=s.db.ExecContext(ctx,"UPDATE rx_checkout SET reference=$2 WHERE sale=$1 AND reference IS NULL",order,ref)
    return err
}

// A callback can only trigger provider verification. Refund intent comes
// exclusively from trusted reconciliation, never from a browser parameter.
func (s *Store) reconcileCheckout(ctx context.Context,provider,order,reference,extra string,reverse bool)error{
    var c checkout
    var paid,reversed bool
    err:=s.db.QueryRowContext(ctx,`SELECT sale,provider,reference,toman,paid IS NOT NULL,reversed IS NOT NULL
        FROM rx_checkout JOIN rx_orders ON id=sale WHERE sale=$1 AND provider=$2 AND reference=$3`,
        order,provider,reference).Scan(&c.Order,&c.Provider,&c.Reference,&c.Toman,&paid,&reversed)
    if err!=nil{return denied}
    if reversed || paid && !reverse{return nil}
    adapter,ok:=processors[provider]
    if !ok{return denied}
    path,p:=adapter.verify(c,extra,reverse)
    if path=="" || p==nil{return denied}
    if reverse{
        // Commit before network I/O. Even a timeout or a failed local projection
        // leaves the attempt fenced for independent reconciliation.
        if !paid || s.gateways[provider]==nil{return denied}
        var claimed string
        err=s.db.QueryRowContext(ctx,`UPDATE rx_checkout AS c SET reversal_dispatched=clock_timestamp()
            FROM rx_orders AS o WHERE c.sale=$1 AND c.provider=$2 AND c.reference=$3
            AND c.reversal_dispatched IS NULL AND o.id=c.sale AND o.toman=$4
            AND o.paid IS NOT NULL AND o.reversed IS NULL AND o.receipt=$5
            RETURNING c.sale`,order,provider,reference,c.Toman,provider+"_"+reference).Scan(&claimed)
        if err!=nil{return denied}
    }
    m,err:=callProvider(ctx,s.gateways[provider],path,p,200)
    if err!=nil || !adapter.settled(c,m,reverse){return denied}
    return s.applyPayment(ctx,Settlement{order,provider+"_"+reference,c.Toman},reverse)
}

// The order comes from the merchant return route. Callback values are
// untrusted hints only. Reconciliation can still run if the return was lost.
func (s *Store) paymentReturn(ctx context.Context,provider,order string,v map[string]string)error{
    var ref,extra string
    switch provider {
    case "zarinpal":
        if v["Status"]!="OK"{return denied}
        ref=v["Authority"]
    case "zibal":
        if v["success"]!="1"{return denied}
        ref=v["trackId"]
    case "nextpay":
        if v["order_id"]!=order{return denied}
        ref=v["trans_id"]
    case "idpay":
        if v["order_id"]!=order || v["status"]!="10"{return denied}
        ref=v["id"]
    case "vandar":
        if v["payment_status"]!="OK"{return denied}
        ref=v["token"]
    case "payping":
        if v["clientRefId"]!=order{return denied}
        ref,extra=v["paymentCode"],v["paymentRefId"]
    default:
        return denied
    }
    if !receiptID.MatchString(ref){return denied}
    return s.reconcileCheckout(ctx,provider,order,ref,extra,false)
}
