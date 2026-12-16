package platform

import (
 "crypto/ed25519"
 "encoding/json"
 "testing"
 "time"
 "github.com/devprogrmer/RouterX/control/internal/fabric"
)

func TestPublicTopologyProjection(t *testing.T){
 key,signer,err:=ed25519.GenerateKey(nil)
 must(t,err)
 plan:=fabric.Snapshot{Generation:7,NotBefore:100,Expires:200,Nodes:[]fabric.Node{
 {ID:"entry",Region:"a",Role:"ingress",PublicKey:[32]byte{1},MaxLinks:2,State:"active"},
 {ID:"exit",Region:"b",Role:"egress",PublicKey:[32]byte{2},MaxLinks:3,State:"active"},
 },Edges:[]fabric.Edge{{From:"entry",To:"exit"}}}
 data,err:=json.Marshal(plan);must(t,err)
 blob:=append(data,ed25519.Sign(signer,append([]byte(fabric.Domain),data...))...)
 s:=Store{observation:observation{key:key,plan:blob}}
 rows:=s.desired(s.currentPlan(),time.Unix(150,0))
 if len(rows)!=2 || rows[0].Outbound!="exit" || rows[1].Links!=1 || rows[0].Capacity!=2{t.Fatal("incorrect projection")}
 if len(s.desired(s.currentPlan(),time.Unix(200,0)))!=0{t.Fatal("expired topology")}
 blob[len(blob)-1]^=1
 if len(s.desired(s.currentPlan(),time.Unix(150,0)))!=0{t.Fatal("unsigned topology")}
}
