package catalog

import (
	"bytes"
	"crypto/ed25519"
	"net/netip"
	"strconv"
	"strings"
	"time"
)

// VerifyDelivery checks the same binding as the relay, additionally limiting
// downloaded proofs to public game operations and the platform's five minutes.
func VerifyDelivery(blob []byte,key ed25519.PublicKey,peer [32]byte,kind string,now time.Time)bool{
	if len(key)!=32 || len(blob)<=96 || len(blob)>384 || peer==[32]byte{}{return false}
	body:=blob[:len(blob)-64]
	if !ed25519.Verify(key,body,blob[len(body):]) || !bytes.Equal(peer[:],body[:32]){return false}
	fields:=strings.Split(string(body[32:])," ")
	if len(fields)<4 || fields[1]!=kind{return false}
	switch kind{case "udp","dtls","tcp","tls","adaptive","redundant":default:return false}
	switch fields[0]{
	case "routerx/game/1":
		if len(fields)!=4{return false}
	case "routerx/game/2":
		if len(fields)!=6 || kind!="adaptive"{return false}
		weight,e:=strconv.ParseUint(fields[4],10,8)
		revision,err:=strconv.ParseInt(fields[5],10,64)
		if e!=nil || err!=nil || weight<20 || weight>80 || revision<=0{return false}
	default:return false
	}
	target,e:=netip.ParseAddrPort(fields[2])
	expiry,err:=strconv.ParseInt(fields[3],10,64)
	return e==nil && err==nil && target.String()==fields[2] && target.Port()>0 &&
		target.Addr().IsGlobalUnicast() && !target.Addr().Is4In6() && target.Addr().Zone()=="" &&
		expiry>now.Unix() && expiry<=now.Unix()+300
}
