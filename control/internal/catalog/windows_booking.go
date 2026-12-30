package catalog

import (
 "bytes"
 "crypto/ed25519"
 "encoding/hex"
 "net/netip"
 "strconv"
 "strings"
 "time"
)

// An operator may delegate one configured endpoint to a registered Windows
// device. The offer never grants relay access by itself.
type WindowsBooking struct {
 Peer, Application, Relay [32]byte
 Revision uint64
 Until int64
 Transport, Target string
 Region, Server string
}

func parseWindowsBooking(body []byte, now time.Time)(WindowsBooking,error){
 var b WindowsBooking
 if len(body)>960{return b,Denied}
 f:=strings.Split(string(body)," ")
 switch {
 case len(f)==13 && f[0]=="routerx/windows-booking/1":
 case len(f)==15 && f[0]=="routerx/windows-booking/2":
  if !ident.MatchString(f[13]) || !ident.MatchString(f[14]){return b,Denied}
  b.Region,b.Server=f[13],f[14]
 default: return b,Denied
 }
 for i,id:=range []*[32]byte{&b.Peer,&b.Application,&b.Relay}{
  raw,e:=hex.DecodeString(f[1+i])
  if e!=nil || len(raw)!=32 || hex.EncodeToString(raw)!=f[1+i] || [32]byte(raw)==[32]byte{}{return b,Denied}
  *id=[32]byte(raw)
 }
 rev,e:=strconv.ParseUint(f[4],10,63)
 if e!=nil || rev==0{return b,Denied}
 end,e:=strconv.ParseInt(f[5],10,64)
 if e!=nil || end<=now.Unix() || end>now.Unix()+86400{return b,Denied}
 port,e:=strconv.ParseUint(f[8],10,16)
 if e!=nil || port<1024 || (f[6]!="udp" && f[6]!="tcp"){return b,Denied}
 for _,i:=range []int{7,9,11}{
  addr,e:=netip.ParseAddrPort(f[i])
  if e!=nil || addr.String()!=f[i] || addr.Port()==0 || !addr.Addr().IsGlobalUnicast() || addr.Addr().Is4In6() || addr.Addr().Zone()!=""{return b,Denied}
 }
 for _,i:=range []int{10,12}{
  if len(f[i])==0 || len(f[i])>253{return b,Denied}
  for _,label:=range strings.Split(f[i],"."){
   if len(label)==0 || len(label)>63 || label[0]=='-' || label[len(label)-1]=='-'{return b,Denied}
   for _,c:=range label{if !(c>='a' && c<='z' || c>='0' && c<='9' || c=='-'){return b,Denied}}
  }
 }
 b.Revision,b.Until,b.Transport,b.Target=rev,end,f[6],f[7]
 return b,nil
}

func SignWindowsBooking(input []byte,key ed25519.PrivateKey,now time.Time)([]byte,error){
 body:=bytes.TrimSpace(input)
 if _,err:=parseWindowsBooking(body,now);err!=nil || len(key)!=ed25519.PrivateKeySize{return nil,Denied}
 return append(body,ed25519.Sign(key,body)...),nil
}

func VerifyWindowsBooking(raw []byte,root ed25519.PublicKey,now time.Time)(WindowsBooking,error){
 if len(raw)<=64 || len(raw)>1024 || len(root)!=32 || !ed25519.Verify(root,raw[:len(raw)-64],raw[len(raw)-64:]){return WindowsBooking{},Denied}
 return parseWindowsBooking(raw[:len(raw)-64],now)
}
