package fabric

import (
 "crypto/ed25519"
 "encoding/json"
 "testing"
 "time"
)

// Sign each mutated body inside the test so the fuzzer reaches topology and
// wire validation as well as the signature envelope.
func FuzzSnapshot(f *testing.F){
 root,signer,err:=ed25519.GenerateKey(nil)
 if err!=nil{f.Fatal(err)}
 key:=[32]byte{1}
 now:=time.Unix(100,0)
 valid:=Snapshot{Generation:7,NotBefore:80,Expires:200,Nodes:[]Node{
  {ID:"local",Role:"egress",Region:"ci",PublicKey:key,State:"active",MaxLinks:4},
 }}
 b,err:=json.Marshal(valid)
 if err!=nil{f.Fatal(err)}
 f.Add(b)
 f.Add([]byte("{}"))
 f.Add([]byte{0xff})
 f.Fuzz(func(t *testing.T, data []byte){
  if len(data)>65536{return}
  signature:=ed25519.Sign(signer,append([]byte(Domain),data...))
  signed:=append(append([]byte(nil),data...),signature...)
  plan,e:=Reconcile(root,signed,"local",key,Fence{},nil,now)
  if e==nil{
   if plan.Until<=now.Unix() || plan.Until>now.Unix()+900 || plan.Next.Generation==0{t.Fatal("invalid freshness")}
   if _,e=Reconcile(root,signed,"local",[32]byte{},Fence{},nil,now);e==nil{t.Fatal("wrong client")}
   if _,e=Reconcile(root,signed,"local",key,plan.Next,nil,time.Unix(plan.Until,0));e==nil{t.Fatal("expired plan")}
   if _,e=Reconcile(root,signed,"local",key,plan.Next,nil,now);e!=nil{t.Fatal("non-idempotent snapshot")}
  }
  signed[len(signed)-1]^=1
  if _,e=Reconcile(root,signed,"local",key,Fence{},nil,now);e==nil{t.Fatal("tampered signature")}
 })
}
