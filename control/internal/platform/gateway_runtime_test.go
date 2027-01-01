package platform

import (
    "bytes"
    "context"
    "testing"
    "time"
)

type testGatewayVault map[string][]byte
func (v testGatewayVault) WithCredential(ctx context.Context,ref string,use func([]byte)error)(time.Time,error){
    key,ok:=v[ref]
    if !ok{return time.Time{},denied}
    return time.Now().Add(30*time.Second),use(key)
}

type testGatewayEndpoint struct{ want []byte }
func (e testGatewayEndpoint) ready(_ context.Context,key []byte)error{
    if !bytes.Equal(key,e.want){return denied}
    return nil
}
func (e testGatewayEndpoint) send(ctx context.Context,key []byte,_ string,_ params)(int,[]byte,error){
    return 200,nil,e.ready(ctx,key)
}

func TestGatewayCredentialRuntime(t *testing.T){
    ctx:=t.Context()
    s:=database(t)
    v:=testGatewayVault{}
    g:=gatewayRuntime{resolver:v,transports:map[string]gatewayTransport{}}
    for provider:=range processors{
        key:=digest(token())
        v[credentialRef(provider)]=key
        g.transports[provider]=testGatewayEndpoint{key}
    }
    must(t,s.installGateways(ctx,g))
    defer func(){
        _,err:=s.db.ExecContext(ctx,"UPDATE rx_gateways SET healthy_until=NULL,credential_ok=false,credential_until=NULL,reloaded_at=NULL")
        must(t,err)
    }()
    for provider:=range processors{
        code,_,err:=s.gateways[provider](ctx,"/",nil)
        if err!=nil || code!=200{t.Fatal("missing provider transport")}
    }
    delete(v,credentialRef("zibal"))
    if _,_,err:=s.gateways["zibal"](ctx,"/",nil);err==nil{t.Fatal("stale key reused")}
    v[credentialRef("nextpay")]=v[credentialRef("vandar")]
    must(t,s.RefreshGateways(ctx))
    tx,err:=s.db.BeginTx(ctx,nil)
    must(t,err)
    defer tx.Rollback()
    var count int
    must(t,tx.QueryRowContext(ctx,"SELECT count(*) FROM rx_gateways WHERE healthy_until>now() AND healthy_until<=credential_until").Scan(&count))
    if count!=4{t.Fatal("provider isolation")}
    health,e:=s.db.BeginTx(ctx,nil)
    must(t,e)
    defer health.Rollback()
    _,e=health.ExecContext(ctx,"UPDATE rx_gateways SET failure_threshold=1 WHERE provider='zibal'")
    must(t,e)
    must(t,s.reloadGateway(ctx,health,"zibal",false))
    var held bool
    must(t,health.QueryRowContext(ctx,"SELECT healthy_until IS NULL AND blocked_until>now() AND probe_ms>=0 FROM rx_gateways WHERE provider='zibal'").Scan(&held))
    if !held{t.Fatal("failed provider not removed")}
    v[credentialRef("zibal")]=g.transports["zibal"].(testGatewayEndpoint).want
    must(t,s.reloadGateway(ctx,health,"zibal",false))
    must(t,health.QueryRowContext(ctx,"SELECT healthy_until IS NULL FROM rx_gateways WHERE provider='zibal'").Scan(&held))
    if !held{t.Fatal("early restoration")}
    _,e=health.ExecContext(ctx,"UPDATE rx_gateways SET blocked_until=now() WHERE provider='zibal'")
    must(t,e)
    must(t,s.reloadGateway(ctx,health,"zibal",false))
    must(t,health.QueryRowContext(ctx,"SELECT healthy_until>now() AND blocked_until IS NULL FROM rx_gateways WHERE provider='zibal'").Scan(&held))
    if !held{t.Fatal("healthy provider not restored")}
    delete(v,credentialRef("zibal"))
    must(t,health.Rollback())
    root:=account{Role:"admin"}
    must(t,tx.QueryRowContext(ctx,`INSERT INTO rx_accounts(handle,salt,digest,recovery,role)
        VALUES($1,$2,$3,$4,'admin') RETURNING id`,token(),digest(token()),digest(token()),digest(token())).Scan(&root.ID))
    p:=request{Provider:"zibal",Reason:"review"}
    must(t,tx.QueryRowContext(ctx,"SELECT version FROM rx_operator_head").Scan(&p.Version))
    const op="admin-gateway-reload"
    if _,e:=s.operate(ctx,tx,account{Role:"player"},op,p,token());e==nil{t.Fatal("player reload")}
    _,err=s.operate(ctx,tx,root,op,p,token())
    must(t,err)
    var blocked,logged bool
    must(t,tx.QueryRowContext(ctx,`SELECT NOT credential_ok AND healthy_until IS NULL AND reloaded_at IS NOT NULL,
        EXISTS(SELECT FROM rx_operator_log WHERE actor=$1 AND action=$2 AND detail='zibal')
        FROM rx_gateways WHERE provider='zibal'`,root.ID,op).Scan(&blocked,&logged))
    if !blocked || !logged{t.Fatal("reload must retain previous success time and audit denial")}
}
