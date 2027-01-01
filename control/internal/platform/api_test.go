package platform

import (
	"bytes"
    "database/sql"
	"encoding/base64"
    "encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/devprogrmer/RouterX/control/internal/advisor"
)

func TestPlatformHTTP(t *testing.T) {
	s := database(t)
	pass := token()
	_, err := s.Bootstrap(t.Context(), "operator", pass)
	must(t, err)
	if _, err = s.Bootstrap(t.Context(), "other", pass); err == nil {
		t.Fatal("second bootstrap")
	}
	must(t,s.ConfigurePrivileged(fixtureOrigin))
    ownerKeys,signers:=fixtureCredentials(t)
    must(t,s.transaction(t.Context(),func(tx *sql.Tx)error{
        var id int64
        if e:=tx.QueryRow("SELECT account FROM rx_initial_owner").Scan(&id);e!=nil{return e}
        return storeFixtureCredentials(t.Context(),tx,id,"",ownerKeys)
    }))
    srv := httptest.NewTLSServer(s.Handler())
	defer srv.Close()
	client := srv.Client()
	client.Jar, _ = cookiejar.New(nil)
	call := func(op string, p request, code int) []byte {
		t.Helper()
		if permissions[op]!=""{
   p.Reason="review"
   must(t,s.db.QueryRowContext(t.Context(),"SELECT version FROM rx_operator_head").Scan(&p.Version))
  }
  data, _ := json.Marshal(p)
        if op=="admin-weight" && p.Name=="" {
            data,_=json.Marshal(struct{Pair string; Revision int64; Window advisor.Window}{p.Pair,p.Revision,p.Window})
        }
		req, err := http.NewRequest("POST", srv.URL+"/v1/"+op, bytes.NewReader(data))
		must(t, err)
		req.Header.Set("X-RouterX", "1")
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", srv.URL)
        transport:=client
        if protectedMutation(op) && (code==200 || op=="admin-stop-renewal" && p.Revision!=1 || op=="admin-revoke" && p.Device!="") {
            // Login used the loopback test server. Forward its current secure
            // session only to the same TLS server with the configured RP Host.
            var session *http.Cookie
            for _,c:=range client.Jar.Cookies(req.URL){if c.Name==cookie{session=c}}
            if session==nil{t.Fatal("missing test session")}
            req.AddCookie(session)
            transport=&http.Client{Transport:client.Transport,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
            req.Host="relay.routerx.test:39509"
            req.Header.Set("Origin",fixtureOrigin)
            attempt:=func(payload []byte, proof string, want int)string{
                t.Helper()
                q:=req.Clone(t.Context())
                q.Body=io.NopCloser(bytes.NewReader(payload))
                q.ContentLength=int64(len(payload))
                if proof!=""{q.Header.Set("X-RouterX-Proof",proof)}
                res,e:=transport.Do(q)
                must(t,e)
                defer res.Body.Close()
                if res.StatusCode!=want{t.Fatalf("%s proof begin=%t status %d want %d",op,proof=="begin",res.StatusCode,want)}
                if proof!="begin"{return ""}
                var opts struct{PublicKey struct{Challenge string}}
                must(t,json.NewDecoder(res.Body).Decode(&opts))
                return base64.StdEncoding.EncodeToString(signers[0].answer(t,opts.PublicKey.Challenge,false,5))
            }
            attempt(data,"",403)
            if op=="admin-plan"{
                stale:=attempt(data,"begin",200)
                changed:=p
                changed.Toman++
                altered,e:=json.Marshal(changed)
                must(t,e)
                attempt(altered,stale,403)
                attempt(data,stale,403)
            }
            req.Header.Set("X-RouterX-Proof",attempt(data,"begin",200))
        }
		resp, err := transport.Do(req)
		must(t, err)
		defer resp.Body.Close()
		if resp.StatusCode != code {
			t.Fatalf("%s returned %d, want %d", op, resp.StatusCode, code)
		}
		if op == "login" && code == 200 {
			c := resp.Cookies()[0]
			if !c.Secure || !c.HttpOnly || c.SameSite != http.SameSiteStrictMode {
				t.Fatal("unsafe cookie")
			}
		}
		out, err := io.ReadAll(resp.Body)
		must(t, err)
		if op=="login" && code==200{
            if p.Name=="operator"{
                var opts struct{PublicKey struct{Challenge string}}
                must(t,json.Unmarshal(out,&opts))
                if opts.PublicKey.Challenge==""{t.Fatal("missing owner assertion")}
                proof:=signers[0].answer(t,opts.PublicKey.Challenge,false,5)
                body,e:=json.Marshal(map[string]any{"Response":proof})
                must(t,e)
                req:=httptest.NewRequest("POST",fixtureOrigin+"/v1/privileged/assert",bytes.NewReader(body))
                req.Header.Set("Content-Type","application/json")
                req.Header.Set("Origin",fixtureOrigin)
                req.Header.Set("X-RouterX","1")
                req.AddCookie(resp.Cookies()[0])
                w:=httptest.NewRecorder()
                s.Handler().ServeHTTP(w,req)
                if w.Code!=200{t.Fatalf("owner assertion status %d",w.Code)}
                client.Jar.SetCookies(resp.Request.URL,w.Result().Cookies())
            }
        }
        return out
	}
	player := request{Name: "second-player", Password: token()}
	call("register", player, 200)
	call("login", player, 200)
	call("admin-overview", request{}, 403)
	call("admin-plan", request{}, 403)
 call("admin-publish", request{English:"test",Persian:"آزمایش"},403)
 call("admin-revoke", request{},403)
 call("admin-stop-renewal",request{Name:"admin-test",Revision:1},403)
	call("lease", request{}, 403)
	call("ticket", request{Text: "test question"}, 200)
	var me account
	must(t, json.Unmarshal(call("me", request{}, 200), &me))
	call("dashboard", request{}, 200)
 // The ordinary session alone must not qualify for staff access.
 location,e:=http.NewRequest("GET",srv.URL,nil);must(t,e)
 raw:=client.Jar.Cookies(location.URL)[0].Value
 qualifyFixtureSession(t,s,raw,"audit")
 var staffCode string
 must(t,json.Unmarshal(call("desk-code",request{},200),&staffCode))
 playerJar:=client.Jar
 client.Jar,_=cookiejar.New(nil)
 call("login",request{Name:"operator",Password:pass},200)
 grant:=request{Target:me.ID,Scope:"audit",Code:staffCode}
 call("admin-grant",grant,200)
 ownerJar:=client.Jar
 client.Jar=playerJar
 var auditView map[string]json.RawMessage
 must(t,json.Unmarshal(call("admin-overview",request{},200),&auditView))
 if len(auditView)!=2||auditView["journal"]==nil||auditView["head"]==nil{t.Fatal("excess audit access")}
 call("admin-history",request{},200)
 call("admin-plan",request{Plan:"unauthorized",Days:1,Seats:1,Toman:1},403)
 call("admin-grant",grant,403)
 client.Jar=ownerJar
 grant.Scope="revoke"
 call("admin-grant",grant,200)
 call("logout",request{},200)
 client.Jar=playerJar
 call("admin-history",request{},403)
 call("logout", request{}, 200)
	call("me", request{}, 403)
	call("login", request{Name: "operator", Password: pass}, 200)
	call("admin-plan", request{Plan: "premium", Days: 7, Seats: 2, Toman: 120000, Available: true}, 200)
	call("admin-discount", request{Discount: "first", Days: 7, Percent: 10}, 200)
	 incident:=request{English:"Checking one route",Persian:"در حال بررسی یک مسیر"}
 call("admin-publish",request{English:"missing translation"},403)
 var incidentID int64
 must(t,json.Unmarshal(call("admin-publish",incident,200),&incidentID))
 incident.Target=incidentID
 incident.Revision=1
 call("admin-publish",incident,200)
 call("admin-publish",incident,403)
 incident.Revision=2
 call("admin-publish",incident,200)
 incident.Revision=3
 call("admin-publish",incident,403)
 fp:=token()
 _,err=s.db.ExecContext(t.Context(),"INSERT INTO rx_devices(account,fingerprint) VALUES($1,decode($2,'hex'))",me.ID,fp)
 must(t,err)
 call("admin-revoke",request{Target:me.ID+1,Device:fp},403)
 call("admin-revoke",request{Target:me.ID,Device:fp},200)
 call("admin-revoke",request{Target:me.ID,Device:fp},403)
 var version int64
 must(t,s.db.QueryRowContext(t.Context(),`INSERT INTO rx_enrollment(node,proof,request,expires,used,valid_until,renew_until)
 VALUES('admin-test',$1,$2,now(),now(),now()+interval '1 hour',now()+interval '10 days')
 RETURNING (extract(epoch from renew_until)*1000000)::bigint`,digest(token()),digest(token())).Scan(&version))
 call("admin-stop-renewal",request{Name:"admin-test",Revision:version-1},403)
 stop:=request{Name:"admin-test",Revision:version}
 call("admin-stop-renewal",stop,200)
 call("admin-stop-renewal",stop,403)
 data := call("admin-overview", request{}, 200)
 if !strings.Contains(string(data),"renewal_stopped.admin-test") || strings.Contains(string(data),"current_leaf") || strings.Contains(string(data),"wire_key"){t.Fatal("unsafe or missing renewal audit")}
	if strings.Contains(string(data), "digest") || !strings.Contains(string(data), "test question") {
		t.Fatal("invalid projections")
	}
	var items struct{ Tickets []struct{ ID int64 } }
	must(t, json.Unmarshal(data, &items))
	call("admin-reply", request{Target: items.Tickets[0].ID, Text: "resolved"}, 200)
	call("admin-block", request{Target: me.ID, Blocked: true}, 200)
	call("login", player, 403)
	w := advisor.Window{End: time.Now().Unix(), Primary: advisor.Sample{Transport: 1, Samples: 100, MedianMS: 40, TailMS: 50}, Reserve: advisor.Sample{Transport: 1, Samples: 100, MedianMS: 80, TailMS: 100}}
	call("admin-weight", request{Pair:"route-test",Window:w},403)
    w.Evidence=advisor.Evidence{RouteAt:w.End,HealthAt:w.End,IncidentAt:w.End,ConfigAt:w.End,ISPAt:w.End,Participants:10,Days:3,Recent:3,PrimaryVotes:8,ReserveVotes:1,PrimaryUp:true,ReserveUp:true}
    p := request{Pair: "route-test", Window: w}
	call("admin-weight",request{Pair:p.Pair,Window:w,Name:"identifying"},400)
    var applied, undo Weight
	must(t, json.Unmarshal(call("admin-weight", p, 200), &applied))
	if applied.Primary != 53 || applied.Source != "deterministic" {
		t.Fatal(applied)
	}
	checkReview:=func(){
		t.Helper()
		var result struct{Weights []struct{
			Revision int64
			Prior int
			Advice []advisor.Advice
            Affected, Reason string
		}}
		must(t,json.Unmarshal(call("admin-overview",request{},200),&result))
		for _,row:=range result.Weights{
			if row.Revision==applied.Revision && row.Prior==50 && row.Affected=="reserve" && row.Reason=="median" && len(row.Advice)==1 && row.Advice[0].Suggestion=="prefer_primary"{return}
		}
		t.Fatal("expected historical review for reserve latency")
	}
	checkReview()
	call("admin-rollback", p, 403)
	p.Revision = applied.Revision
	call("admin-weight", p, 403)
	must(t, json.Unmarshal(call("admin-rollback", p, 200), &undo))
	if undo.Primary != 50 || undo.Revision <= p.Revision {
		t.Fatal(undo)
	}
	checkReview()
}
