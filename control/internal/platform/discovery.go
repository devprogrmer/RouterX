package platform

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"net/netip"
	"os"
	"path/filepath"
	"time"

	"github.com/devprogrmer/RouterX/control/internal/fabric"
	"github.com/devprogrmer/RouterX/control/internal/join"
)

// The deployment authority sets the permitted IDs, addresses, roles, pools,
// and lifetime. Enrollment supplies only the certified public material.
type approvedMember struct {
	ID, Region, Role, State, Pool string
	Overlay netip.Addr
	Underlay netip.AddrPort
	MaxLinks uint16 `json:",omitempty"`
}
type inventory struct {
	Generation uint64
	NotBefore, Expires int64
	Port uint16
	Members []approvedMember `json:",omitempty"`
	PreviousSHA256 string `json:",omitempty"`
	Schedule bool `json:",omitempty"`
}

func (s *Store) Discover(ctx context.Context, dir string, raw []byte) error {
    return discover(ctx,s.db,dir,raw,nil,savePairs(dir))
}

func savePairs(dir string)func(fabric.PairRequest)error{
    return func(out fabric.PairRequest)error{
        data,err:=json.Marshal(out)
        if err!=nil || len(data)>1<<20{return denied}
        return join.Save(dir,"pairs.json",data)
    }
}

func discover(ctx context.Context, db linkReader, dir string, raw []byte, pins map[string]*x509.CertificateRequest, emit func(fabric.PairRequest)error) error {
	var input inventory
	now := time.Now()
	if !join.Private(dir) || len(raw)>1<<20 || json.Unmarshal(raw,&input)!=nil ||
		len(input.Members)==0 || len(input.Members)>1024 || input.Port==0 || input.Generation==0 ||
		input.NotBefore<=0 || input.NotBefore>now.Unix() || input.Expires<=now.Unix() ||
		input.Expires-input.NotBefore>900 {
		return denied
	}
	canonical,err:=json.Marshal(input)
	if err!=nil || !bytes.Equal(canonical,bytes.TrimSpace(raw)){return denied}
	if input.PreviousSHA256!="" {
		d,err:=hex.DecodeString(input.PreviousSHA256)
		if err!=nil || len(d)!=32 || hex.EncodeToString(d)!=input.PreviousSHA256{return denied}
	}
	pin,err:=os.ReadFile(filepath.Join(dir,"node-ca.pem"))
	if err!=nil{return denied}
	block,rest:=pem.Decode(pin)
	if block==nil || block.Type!="CERTIFICATE" || len(bytes.TrimSpace(rest))!=0{return denied}
	ca,err:=x509.ParseCertificate(block.Bytes)
	if err!=nil || !ca.IsCA || ca.KeyUsage&x509.KeyUsageCertSign==0{return denied}
	roots:=x509.NewCertPool()
	roots.AddCert(ca)
	end:=time.Unix(input.Expires,0)
	if ca.NotAfter.Before(end){return denied}
	out:=fabric.PairRequest{Generation:input.Generation, NotBefore:input.NotBefore, Enrolled:true,
		Expires:input.Expires, Port:input.Port, PreviousSHA256:input.PreviousSHA256,Schedule:input.Schedule}
	ids:=make([]string,0,len(input.Members))
	index:=make(map[string]int,len(input.Members))
	multi:=false
	for i,m:=range input.Members{
		if m.MaxLinks==0{m.MaxLinks=1}
		if m.MaxLinks>fabric.MaxManagedPeers{return denied}
		if m.MaxLinks>1 && m.State=="active"{multi=true}
		if _,ok:=index[m.ID];ok || m.ID=="" || len(m.ID)>63{return denied}
		index[m.ID]=i
		ids=append(ids,m.ID)
		out.Members=append(out.Members,fabric.Member{
			Node:fabric.Node{ID:m.ID,Region:m.Region,Role:m.Role,State:m.State,MaxLinks:m.MaxLinks},
			Pool:m.Pool,Overlay:m.Overlay,Underlay:m.Underlay,
		})
	}
	// One statement gives all rows the same database snapshot. Missing,
	// unredeemed and short-lived identities cannot form a partial request.
	rows,err:=db.QueryContext(ctx,`SELECT node,public_key,wire_key,current_leaf,c.proof,c.observed
		FROM rx_enrollment LEFT JOIN rx_node_capabilities c USING(node)
        WHERE node=ANY($1::text[]) AND used IS NOT NULL
		AND current_leaf IS NOT NULL AND valid_until >= $2`,ids,end)
	if err!=nil{return denied}
	defer rows.Close()
	for rows.Next(){
		var id string
		var public,wire,der,proof []byte
		var observed *int64
		if rows.Scan(&id,&public,&wire,&der,&proof,&observed)!=nil || len(public)!=32 || len(wire)!=32 || len(der)>2048{return denied}
		i,ok:=index[id]
		if !ok{return denied}
		leaf,err:=x509.ParseCertificate(der)
		if err!=nil || leaf.IsCA || leaf.PublicKeyAlgorithm!=x509.Ed25519 ||
			leaf.Subject.CommonName!=id || leaf.NotAfter.Before(end) ||
			leaf.Subject.SerialNumber!=hex.EncodeToString(wire) || [32]byte(wire)==[32]byte{} ||
			sha256.Sum256(leaf.RawSubjectPublicKeyInfo)!=[32]byte(public){return denied}
		if _,err=leaf.Verify(x509.VerifyOptions{Roots:roots, CurrentTime:now,
			KeyUsages:[]x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}});err!=nil{return denied}
		if pins!=nil {
			csr:=pins[id]
			if csr==nil || !bytes.Equal(csr.RawSubjectPublicKeyInfo,leaf.RawSubjectPublicKeyInfo) ||
				csr.Subject.SerialNumber!=leaf.Subject.SerialNumber{return denied}
			member:=input.Members[i]
			if member.State=="active" {
				var c join.Capability
				if input.Schedule && (observed==nil || *observed<now.Unix()-60){
					out.Members[i].Node.State="quarantine"
				}else if observed==nil || json.Unmarshal(proof,&c)!=nil || *observed!=c.At ||
					((multi || input.Schedule) && c.WireVersion!=2) || uint16(c.MaxLinks)<out.Members[i].Node.MaxLinks ||
					!c.ValidFor(leaf,now,60) || (!c.IPv4 && (member.Overlay.Is4() || member.Underlay.Addr().Is4())) ||
					(!c.IPv6 && (member.Overlay.Is6() || member.Underlay.Addr().Is6())) {return denied}
			}
		}
		out.Members[i].Node.PublicKey=[32]byte(public)
		out.Members[i].WireKey=[32]byte(wire)
		delete(index,id)
	}
	if len(index)!=0 || rows.Err()!=nil || ctx.Err()!=nil{return denied}
	return emit(out)
}
