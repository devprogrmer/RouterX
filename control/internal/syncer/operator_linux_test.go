//go:build !pair3

package syncer

import (
    "bytes"
    "crypto/ecdsa"
    "crypto/elliptic"
    "crypto/rand"
    "github.com/devprogrmer/RouterX/control/internal/testdata/authenticator"
    "encoding/hex"
    "encoding/json"
    "net/http"
    "net/http/cookiejar"
    "net/http/httptest"
    "os"
    "path/filepath"
    "testing"

    "github.com/devprogrmer/RouterX/control/internal/pairview"
    "github.com/devprogrmer/RouterX/control/internal/platform"
)

// Transport builds the real portal before linking this fixture. The separate
// PAIR3 network namespace suite has no embedded portal or application store.
func TestEnrolledOperatorFlow(t *testing.T) {
    exerciseEnrolledDecision(t,func(c *Controller,dir string,req PairRequest)(pairview.Job,func()){
        ctx:=t.Context()
        must:=func(err error){t.Helper();if err!=nil{t.Fatal(err)}}
        // withPair checks github-hosted and uses one connection with
        // temporary enrollment and head tables. Isolate real platform data.
        _,err:=c.db.ExecContext(ctx,"CREATE SCHEMA pair_flow")
        must(err)
        _,err=c.db.ExecContext(ctx,"SET search_path=pair_flow")
        must(err)
        s,err:=platform.Open(ctx,os.Getenv("RX_TEST_DB")+" search_path=pair_flow",nil)
        must(err)
        t.Cleanup(func(){if err:=s.Close();err!=nil{t.Error(err)}})
        must(s.Migrate(ctx))
        serverDir:=filepath.Join(dir,"server")
        must(s.ConfigureMonitoring(serverDir))
        // Publish the identical signed fixture to the platform's schema.
        _,err=c.db.ExecContext(ctx,`INSERT INTO pair_flow.rx_fabric_heads(authority,generation,parent,intent,snapshot)
            SELECT authority,generation,$1,$1,snapshot FROM pg_temp.rx_fabric_heads`,make([]byte,32))
        must(err)
        const user="pair-fixture"
        var secret [32]byte
        _,err=rand.Read(secret[:])
        must(err)
        password:=hex.EncodeToString(secret[:])
        _,err=s.Bootstrap(ctx,user,password)
        must(err)
        must(s.ConfigurePrivileged(authenticator.Origin))
        server:=httptest.NewTLSServer(s.Handler())
        t.Cleanup(server.Close)
        client:=server.Client()
        client.Jar,err=cookiejar.New(nil)
        must(err)
        var challenge string
        call:=func(action string,body any,status int)pairview.Report{
            t.Helper()
            data,e:=json.Marshal(body)
            must(e)
            request,e:=http.NewRequestWithContext(ctx,http.MethodPost,server.URL+"/v1/"+action,bytes.NewReader(data))
            must(e)
            request.Host="relay.routerx.test:39509"
            request.Header.Set("Origin",authenticator.Origin)
            request.Header.Set("X-RouterX","1")
            request.Header.Set("Content-Type","application/json")
            response,e:=client.Do(request)
            must(e)
            defer response.Body.Close()
            if response.StatusCode!=status{t.Fatalf("%s status %d",action,response.StatusCode)}
            var report pairview.Report
            if status!=200{return report}
            switch action{
            case "privileged/enrollment","login":
                var options struct{
                    PublicKey struct{Challenge string}
                    Options struct{PublicKey struct{Challenge string}}
                }
                must(json.NewDecoder(response.Body).Decode(&options))
                challenge=options.PublicKey.Challenge
                if action=="privileged/enrollment"{challenge=options.Options.PublicKey.Challenge}
            case "privileged/assert":
            default:must(json.NewDecoder(response.Body).Decode(&report))
            }
            return report
        }
        newSigner:=func()func(bool)json.RawMessage{
            key,e:=ecdsa.GenerateKey(elliptic.P256(),rand.Reader)
            must(e)
            id:=make([]byte,32)
            _,e=rand.Read(id)
            must(e)
            var count uint32
            return func(register bool)json.RawMessage{
                if challenge==""{t.Fatal("missing WebAuthn challenge")}
                return authenticator.Answer(t,key,id,&count,challenge,register,5)
            }
        }
        primary,backup:=newSigner(),newSigner()
        permit,err:=s.IssueOwnerPermit(ctx,user)
        must(err)
        const enroll="privileged/enrollment"
        call(enroll,map[string]string{"Action":"claim","Name":user,"Password":password,"Permit":permit.Process+"."+permit.Secret},200)
        prove:=func(action string,proof json.RawMessage){
            call(enroll,map[string]any{"Action":action,"Response":proof},200)
        }
        prove("register-primary",primary(true))
        prove("test-primary",primary(false))
        call(enroll,map[string]any{"Action":"approve-backup","Separated":true},200)
        prove("register-backup",backup(true))
        prove("test-backup",backup(false))
        call("login",map[string]string{"Name":user,"Password":password},200)
        input:=pairview.Job{From:req.From,To:req.To,Profile:req.Profile,Family:int(req.Family),Generation:"7"}
        call("admin-pair-prepare",map[string]any{"Job":input},403)
        call("privileged/assert",map[string]any{"Response":primary(false)},200)
        prepared:=call("admin-pair-prepare",map[string]any{"Job":input},200)
        if !prepared.Valid() || prepared.State!="ready"{t.Fatal("missing review")}
        return prepared.Job,func(){
            body:=map[string]any{"Job":prepared.Job}
            r:=call("admin-pair-check",body,200)
            if !r.Valid() || r.Job!=prepared.Job || r.State!="passed" ||
                r.Evidence.Window.P95US!=30000 || r.Evidence.Window.Returns!=128 {
                t.Fatal("incorrect synthetic decision at operator boundary")
            }
            call("admin-pair-check",body,403)
            call("admin-pair-create",body,403)
        }
    })
}
