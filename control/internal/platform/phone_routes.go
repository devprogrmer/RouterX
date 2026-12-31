package platform

import (
    "bytes"
    "context"
    "database/sql"
    "maps"

    "github.com/devprogrmer/RouterX/control/internal/catalog"
)

type phoneReader interface {
    QueryRowContext(context.Context,string,...any)*sql.Row
}

// Apply the server-approved selector to a single issued certificate. Never
// modify the shared issuer or broaden a signed game's region or transport.
func (v *issuer) scopedPhone(peer,relay [32]byte,binding []byte)(*issuer,error){
    if v==nil || v.mobile==nil || peer==[32]byte{} {return nil,denied}
    original,ok:=v.delivery[relay]
    if !ok || original.Category!="gameplay" || original.Transport!="udp" ||
        !bytes.Equal(selectorDigest(original),binding){return nil,denied}
    if _,ok:=v.delivery[peer];ok{return nil,denied}
    route,ok:=v.mobile.routes[original]
    id,err:=deliveryID(route.Relay)
    if !ok || err!=nil || id!=relay{return nil,denied}
    if _,fabric:=v.fabricRoutes[relay];fabric{return nil,denied}
    q:=original
    q.Peer=peer
    copyIssuer:=*v
    copyIssuer.delivery=maps.Clone(v.delivery)
    for _,other:=range v.delivery{if other.Peer==peer{return nil,denied}}
    copyIssuer.delivery[relay]=q
    copyIssuer.mobile=&mobileIssuer{key:v.mobile.key,routes:map[catalog.Request]mobileRoute{q:route}}
    return &copyIssuer,nil
}

func (v *issuer) forPhone(ctx context.Context,db phoneReader,peer [32]byte)(*issuer,error){
    var relay,binding []byte
    var valid bool
    err:=db.QueryRowContext(ctx,`SELECT b.relay,b.selector,
        (b.authority=$2 AND b.expires>clock_timestamp() AND NOT d.revoked AND NOT d.suspended
         AND a.role='player' AND NOT a.blocked AND a.active_until>clock_timestamp())
        FROM rx_phone_bindings b JOIN rx_devices d ON d.fingerprint=b.device AND d.account=b.account
        JOIN rx_accounts a ON a.id=b.account WHERE b.device=$1`,peer[:],[]byte(v.root)).Scan(&relay,&binding,&valid)
    if err==sql.ErrNoRows{return v,nil}
    if err!=nil || !valid || len(relay)!=32{return nil,denied}
    return v.scopedPhone(peer,[32]byte(relay),binding)
}
