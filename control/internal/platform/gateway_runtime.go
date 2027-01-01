package platform

import (
    "context"
    "database/sql"
    "path/filepath"
    "time"
)

// Only disposable test fixtures implement this boundary until E06.
type gatewayTransport interface {
    ready(context.Context, []byte) error
    send(context.Context, []byte, string, params) (int, []byte, error)
}

type gatewayRuntime struct {
    resolver CredentialResolver
    transports map[string]gatewayTransport
}

func (g gatewayRuntime) bind(provider string) exchange {
    ref, transport := credentialRef(provider), g.transports[provider]
    if ref == "" || transport == nil || g.resolver == nil { return nil }
    return func(ctx context.Context,path string,p params)(int,[]byte,error){
        var code int
        var body []byte
        _,err:=g.resolver.WithCredential(ctx,ref,func(key []byte)error{
            if transport.ready(ctx,key)!=nil{return denied}
            var err error
            code,body,err=transport.send(ctx,key,path,p)
            return err
        })
        if err!=nil{return 0,nil,denied}
        return code,body,nil
    }
}

// Configure before serving. The production binary has no merchant transports.
func (s *Store) ConfigureGateways(ctx context.Context,dir string) error {
    return s.installGateways(ctx,gatewayRuntime{resolver:serviceCredentials(filepath.Join(dir,"gateway-credentials"))})
}

func (s *Store) installGateways(ctx context.Context,g gatewayRuntime) error {
    s.gatewayConfig=g
    s.gateways=make(map[string]exchange,len(processors))
    for provider:=range processors {
        s.gateways[provider]=g.bind(provider)
        if _,err:=s.db.ExecContext(ctx,`INSERT INTO rx_gateways(provider,priority)
            VALUES($1,100) ON CONFLICT(provider) DO NOTHING`,provider);err!=nil{return denied}
    }
    return s.RefreshGateways(ctx)
}

func (s *Store) RefreshGateways(ctx context.Context) error {
    var failed bool
    for provider:=range processors {
        if err:=s.transaction(ctx,func(tx *sql.Tx)error{
            return s.reloadGateway(ctx,tx,provider,false)
        });err!=nil{failed=true}
    }
    if failed{return denied}
    return nil
}

func (s *Store) reloadGateway(ctx context.Context,tx *sql.Tx,provider string,requested bool) error {
    ref:=credentialRef(provider)
    if ref==""{return denied}
    var previous,wasReady bool
    if tx.QueryRowContext(ctx,`SELECT credential_ok,coalesce(healthy_until>clock_timestamp(),false)
        FROM rx_gateways WHERE provider=$1 AND credential_ref=$2 FOR UPDATE`,provider,ref).Scan(&previous,&wasReady)!=nil{return denied}
    g:=s.gatewayConfig
    started:=time.Now()
    var valid,ready bool
    var expiry time.Time
    if g.resolver!=nil{
        probe,cancel:=context.WithTimeout(ctx,time.Second)
        defer cancel()
        until,err:=g.resolver.WithCredential(probe,ref,func(key []byte)error{
            if tr:=g.transports[provider];tr!=nil{ready=tr.ready(probe,key)==nil}
            return nil
        })
        valid=err==nil && probe.Err()==nil && until.After(time.Now())
        ready=ready && valid
        if valid{expiry=until}
    }
    _,err:=tx.ExecContext(ctx,`UPDATE rx_gateways SET credential_ok=$2,
        credential_until=CASE WHEN $2 THEN $3::timestamptz END,
        reloaded_at=CASE WHEN $2 THEN clock_timestamp() ELSE reloaded_at END,
        probe_ms=$5,
        failure_streak=CASE WHEN $4 THEN 0 ELSE least(1000000,failure_streak+1) END,
        blocked_until=CASE WHEN blocked_until>clock_timestamp() THEN blocked_until
            WHEN NOT $4 AND failure_streak+1>=failure_threshold THEN clock_timestamp()+make_interval(secs=>cooldown_seconds) END,
        healthy_until=CASE WHEN $4 AND (blocked_until IS NULL OR blocked_until<=clock_timestamp())
            THEN least($3::timestamptz,clock_timestamp()+interval '60 seconds') END
        WHERE provider=$1`,provider,valid,expiry,ready,time.Since(started).Milliseconds())
    if err!=nil{return denied}
    if requested || valid!=previous || ready!=wasReady {
        status:="unavailable"
        if valid{status="loaded"}
        if ready{status="ready"}
        _,err=tx.ExecContext(ctx,"INSERT INTO rx_events(kind) VALUES($1)","gateway_"+provider+"_"+status)
    }
    return err
}
