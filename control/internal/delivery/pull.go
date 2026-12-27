// Package delivery fetches one short-lived signed grant for a pre-bound relay.
// TLS configuration and issuer trust come only from the protected host profile.
package delivery

import (
 "github.com/devprogrmer/RouterX/control/internal/observe"
	"context"
 "bytes"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/devprogrmer/RouterX/control/internal/catalog"
	"github.com/devprogrmer/RouterX/control/internal/join"
)

var Withdrawn=errors.New("relay assignment withdrawn")
var denied=errors.New("relay assignment unavailable")

func Pull(dir string)([]byte,error){
	return PullWithTag(dir,nil)
}

func PullWithTag(dir string,tag *string)([]byte,error){
	return exchange(dir,tag,nil)
}

func Report(dir string,data []byte)error{
 if len(data)!=68{return denied}
 _,err:=exchange(dir,nil,data)
 return err
}

func exchange(dir string,tag *string,usage []byte)([]byte,error){
 if tag!=nil{*tag=""}
	mounted:=os.Geteuid()!=0 && dir=="/run/credentials/routerx-relay.service" && dir==os.Getenv("CREDENTIALS_DIRECTORY")
	if !mounted && !join.Private(dir){return nil,denied}
	read:=func(name string)[]byte{
		f,err:=os.Open(filepath.Join(dir,name))
		if err!=nil{return nil}
		defer f.Close()
		data,err:=io.ReadAll(io.LimitReader(f,8193))
		if err!=nil || len(data)>8192{return nil}
		return data
	}
	value:=func(name string)string{return strings.TrimSpace(string(read(name)))}
	addr,e:=netip.ParseAddrPort(value("delivery.addr"))
	name:=value("delivery.name")
	peer,e2:=hex.DecodeString(value("delivery.peer"))
	kind:=value("delivery.transport")
	key:=read("authority.pub")
	if e!=nil || e2!=nil || len(peer)!=32 || len(key)!=32 || name=="" || addr.Port()==0 ||
		addr.Addr().IsUnspecified() || addr.Addr().IsMulticast() || addr.Addr().Zone()!=""{return nil,denied}
	ca,err:=x509.ParseCertificate(read("delivery-ca.der"))
	if err!=nil || !ca.IsCA{return nil,denied}
	roots:=x509.NewCertPool()
	roots.AddCert(ca)
	leaf,err:=tls.X509KeyPair(read("delivery.pem"),read("delivery.key"))
	if err!=nil{return nil,denied}
	cfg:=&tls.Config{ServerName:name,MinVersion:tls.VersionTLS13,RootCAs:roots,Certificates:[]tls.Certificate{leaf}}
	client:=http.Client{Transport:&http.Transport{TLSClientConfig:cfg,DisableKeepAlives:true},
		CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
	ctx,cancel:=context.WithTimeout(context.Background(),4*time.Second)
	defer cancel()
	req,err:=http.NewRequestWithContext(ctx,http.MethodGet,"https://"+addr.String()+"/v1/relay-grant",nil)
	if err!=nil{return nil,denied}
	if usage!=nil{
  req,err=http.NewRequestWithContext(ctx,http.MethodPost,"https://"+addr.String()+"/v1/relay-usage",bytes.NewReader(usage))
  if err!=nil{return nil,denied}
  req.Header.Set("Content-Type","application/octet-stream")
 }
 traced,finish:=observe.Start(ctx,observe.Grant)
 if usage==nil{if header:=observe.Header(traced);header!=""{req.Header.Set("traceparent",header)}}
 // Do not export the URL, certificate, tag or usage record.
 success:=false
 defer func(){finish(success)}()
 response,err:=client.Do(req)
	if err!=nil{return nil,denied}
	defer response.Body.Close()
 if usage!=nil{
  if response.StatusCode==204{success=true;return nil,nil}
  if response.StatusCode==403{return nil,Withdrawn}
  return nil,denied
 }
	if response.StatusCode==403 || response.StatusCode==204{return nil,Withdrawn}
	if response.StatusCode!=200 || response.Header.Get("Content-Type")!="application/octet-stream"{return nil,denied}
	proof,err:=io.ReadAll(io.LimitReader(response.Body,385))
	if err!=nil || !catalog.VerifyDelivery(proof,key,[32]byte(peer),kind,time.Now()){return nil,denied}
	if tag!=nil {
		tags:=response.Header.Values("ETag")
		if len(tags)==1 && len(tags[0])==66 && tags[0][0]=='"' && tags[0][65]=='"' {
			if _,err:=hex.DecodeString(tags[0][1:65]);err==nil{*tag=tags[0]}
		}
	}
	success=true
	return proof,nil
}
