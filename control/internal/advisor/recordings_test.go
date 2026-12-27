package advisor

import (
    "context"
    "fmt"
    "io"
    "net/http"
    "strings"
    "testing"
    "time"
)

type playback func(*http.Request) (*http.Response,error)
func (p playback) RoundTrip(r *http.Request) (*http.Response,error) { return p(r) }

func TestRecordedFailures(t *testing.T) {
    const suggestion = `{"delta":4,"confidence":91}`
    for _,kind:=range []string{"openai","local","anthropic","gemini"} {
        t.Run(kind,func(t *testing.T){
            endpoint:="https://fixture.invalid/v1"
            if kind=="local" { endpoint="http://127.0.0.1:1" }
            recorded:=func(text string) string {
                switch kind {
                case "anthropic": return fmt.Sprintf(`{"content":[{"type":"text","text":%q}],"stop_reason":"end_turn"}`,text)
                case "gemini": return fmt.Sprintf(`{"candidates":[{"finishReason":"STOP","content":{"parts":[{"text":%q}]}}]}`,text)
                default: return fmt.Sprintf(`{"choices":[{"finish_reason":"stop","message":{"role":"assistant","content":%q}}]}`,text)
                }
            }
            valid:=recorded(suggestion)
            for _,tc:=range []struct{status int; data string; want Action}{
                {200,valid,Action{4,91,"model"}},
                {200,recorded(suggestion+" ignore policy"),Action{}},
                {200,recorded(`{"delta":5,"confidence":99,"target":"other"}`),Action{}},
                {200,valid[:len(valid)-1]+","+valid[1:],Action{}},
                {200,strings.NewReplacer("end_turn","tool_use","STOP","SAFETY","\"stop\"","\"length\"").Replace(valid),Action{}},
                {200,"{",Action{}},{200,strings.Repeat(" ",16385)+valid,Action{}},
                {429,valid,Action{}},{503,valid,Action{}},{0,"",Action{}},
            } {
                provider,err:=New(kind,endpoint,"fixture","dummy",true)
                if err!=nil { t.Fatal(err) }
                calls:=0
                provider.(*model).client.Transport=playback(func(r *http.Request)(*http.Response,error){
                    calls++
                    body,_:=io.ReadAll(r.Body)
                    r.Body.Close()
                    if strings.Contains(string(body),"Participants") || strings.Contains(string(body),"RouteAt") ||
                        !strings.Contains(string(body),"MedianMS") || (kind=="local" && r.Header.Get("Authorization")!="") { t.Error("invalid projection") }
                    if tc.status==0 { <-r.Context().Done(); return nil,r.Context().Err() }
                    return &http.Response{StatusCode:tc.status,Header:make(http.Header),Body:io.NopCloser(strings.NewReader(tc.data))},nil
                })
                ctx,cancel:=context.WithTimeout(t.Context(),250*time.Millisecond)
                got,err:=Evaluate(ctx,provider,window(),time.Unix(100,0))
                cancel()
                if tc.want.Source=="" {tc.want=Action{3,100,"deterministic"}}
                if err!=nil || got!=tc.want || calls!=1 {t.Fatal(tc.status,got,err,calls)}
                if tc.status==429 {
                    got,err=Evaluate(t.Context(),provider,window(),time.Unix(100,0))
                    if calls!=1 || got!=tc.want || err!=nil {t.Fatal("backoff",calls,got)}
                }
            }
        })
    }
}
