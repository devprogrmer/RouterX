package main

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "strings"
    "testing"
    "time"

    "github.com/devprogrmer/RouterX/control/internal/pairview"
)

func TestOperatorProjection(t *testing.T) {
    secret:=strings.Repeat("a",64)
    for code,labels:=range pairview.Labels {
        t.Run(code,func(t *testing.T){
            server:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
                c,err:=r.Cookie("__Host-rx")
                if err!=nil || c.Value!=secret || r.Header.Get("X-RouterX")!="1" || r.URL.Path!="/v1/admin-pair-check" {
                    w.WriteHeader(403)
                    return
                }
                var in struct{Job pairview.Job}
                if json.NewDecoder(r.Body).Decode(&in)!=nil {w.WriteHeader(400);return}
                json.NewEncoder(w).Encode(map[string]any{"State":code,"Job":in.Job,"Forward":code,"Reverse":code,"Expires":time.Now().Unix()+30,"private":secret})
            }))
            defer server.Close()
            for i,lang:=range []string{"en","fa"} {
                var out bytes.Buffer
                ok:=run(server.Client(),[]string{lang,server.URL,"check","entry","exit","2",strings.Repeat("b",32)},strings.NewReader(secret),&out)
                if ok!=(code=="passed" || code=="cancelled" || code=="ready") || strings.Contains(out.String(),secret) ||
                    strings.Count(out.String(),labels[i])!=3 || !strings.Contains(out.String(),"exit → entry"){t.Fatal("incorrect projection")}
            }
        })
    }
    for _,op:=range []string{"create","activate","prepare"}{
        if run(nil,[]string{"en","https://example.test",op,"192.0.2.1","exit","2"},strings.NewReader(secret),&bytes.Buffer{}){t.Fatal("invalid job")}
    }
}
