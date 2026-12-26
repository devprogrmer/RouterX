//go:build !pair3

package syncer

import (
    "bytes"
    "crypto/rand"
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
        server:=httptest.NewTLSServer(s.Handler())
        t.Cleanup(server.Close)
        client:=server.Client()
        client.Jar,err=cookiejar.New(nil)
        must(err)
        call:=func(action string,body any,status int)pairview.Report{
            t.Helper()
            data,e:=json.Marshal(body)
            must(e)
            request,e:=http.NewRequestWithContext(ctx,http.MethodPost,server.URL+"/v1/"+action,bytes.NewReader(data))
            must(e)
            request.Header.Set("X-RouterX","1")
            request.Header.Set("Content-Type","application/json")
            response,e:=client.Do(request)
            must(e)
            defer response.Body.Close()
            if response.StatusCode!=status{t.Fatalf("%s status %d",action,response.StatusCode)}
            var report pairview.Report
            if status==200 && action!="login"{must(json.NewDecoder(response.Body).Decode(&report))}
            return report
        }
        call("login",map[string]string{"Name":user,"Password":password},200)
        input:=pairview.Job{From:req.From,To:req.To,Profile:req.Profile,Family:int(req.Family),Generation:"7"}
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
