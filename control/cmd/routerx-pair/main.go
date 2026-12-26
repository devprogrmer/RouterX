// routerx-pair reads an existing operator session from a protected pipe.
// No credentials in arguments, environment variables, diagnostics or output.
package main

import (
    "bytes"
    "encoding/hex"
    "encoding/json"
    "fmt"
    "io"
    "net/http"
    "net/url"
    "os"
    "strings"
    "strconv"
    "time"

    "github.com/devprogrmer/RouterX/control/internal/pairview"
)

func main() {
    info,err:=os.Stdin.Stat()
    if err!=nil || info.Mode()&os.ModeCharDevice!=0 {
        fmt.Fprintln(os.Stderr,"Pipe a session to stdin / نشست را از ورودی امن ارسال کنید")
        os.Exit(2)
    }
    client:=&http.Client{Timeout:8*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
    if !run(client,os.Args[1:],os.Stdin,os.Stdout){os.Exit(1)}
}

func run(client *http.Client, args []string, input io.Reader, output io.Writer) bool {
    if len(args)<8 || len(args)>9 || args[0]!="en" && args[0]!="fa" {
        fmt.Fprintln(output,"routerx-pair en|fa https://origin prepare|check|cancel|retest FROM TO GENERATION PROFILE 4|6 [ID]")
        return false
    }
    lang:=0
    if args[0]=="fa" {lang=1}
    fail:=func(code string)bool{fmt.Fprintln(output,pairview.Labels[code][lang]);return false}
    origin,err:=url.Parse(args[1])
    if err!=nil || origin.Scheme!="https" || origin.Hostname()=="" || origin.User!=nil ||
        origin.Path!="" || origin.RawQuery!="" || origin.Fragment!="" || origin.ForceQuery {return fail("denied")}
    op:=args[2]
    j:=pairview.Job{From:args[3],To:args[4],Generation:args[5],Profile:args[6]}
    j.Family,_=strconv.Atoi(args[7])
    if len(args)==9 {j.ID=args[8]}
    switch op {
    case "prepare","retest":
        if len(args)!=8{return fail("denied")}
    case "check","cancel":
        if j.ID==""{return fail("denied")}
    default:return fail("unsupported")
    }
    if !j.Valid(){return fail("denied")}
    raw,err:=io.ReadAll(io.LimitReader(input,67))
    if err!=nil || len(raw)>66{return fail("auth_failed")}
    session:=strings.TrimSpace(string(raw))
    if _,err=hex.DecodeString(session);err!=nil || len(session)!=64{return fail("auth_failed")}
    body,_:=json.Marshal(struct{Job pairview.Job}{j})
    origin.Path="/v1/admin-pair-"+op
    req,err:=http.NewRequest(http.MethodPost,origin.String(),bytes.NewReader(body))
    if err!=nil{return fail("denied")}
    req.Header.Set("Content-Type","application/json")
    req.Header.Set("X-RouterX","1")
    req.AddCookie(&http.Cookie{Name:"__Host-rx",Value:session})
    start:=time.Now()
    res,err:=client.Do(req)
    if err!=nil {
        if os.IsTimeout(err){return fail("timeout")}
        return fail("inconclusive")
    }
    defer res.Body.Close()
    if res.StatusCode==403{return fail("denied")}
    if res.StatusCode!=200{return fail("inconclusive")}
    var r pairview.Report
    data,err:=io.ReadAll(io.LimitReader(res.Body,4097))
    if err!=nil || len(data)>4096 || json.Unmarshal(data,&r)!=nil || !r.Valid(){return fail("inconclusive")}
    if j.ID==""{j.ID=r.Job.ID}
    if j!=r.Job{return fail("denied")}
    date,err:=http.ParseTime(res.Header.Get("Date"))
    if err!=nil || r.Expires<=date.Add(time.Since(start)+time.Second).Unix(){return fail("expired")}
    label:=func(state string)string{return pairview.Labels[state][lang]}
    fmt.Fprintf(output,"%s  %s\n\u2066%s → %s\u2069  %s\n\u2066%s → %s\u2069  %s\n",
        j.ID,label(r.State),j.From,j.To,label(r.Forward),j.To,j.From,label(r.Reverse))
    fmt.Fprintf(output,"%s · IPv%d\n",j.Profile,j.Family)
    text:=func(en,fa string)string{return [2]string{en,fa}[lang]}
    if e:=r.Evidence;e!=nil {
        fmt.Fprintf(output,"%s %ds · %s %t · %s %d/%d · %d/%d\n",
            text("Age","عمر آزمون"),max(0,date.Unix()-e.Observed),text("Authenticated","احراز هویت"),e.Authenticated,
            text("Delivered","تحویل"),e.Delivered[0],e.Expected,e.Delivered[1],e.Expected)
        if w:=e.Window;w!=nil {
            fmt.Fprintf(output,"%s %d/%d · RTT µs p50/p95/p99 %d/%d/%d · %s %d µs · %s %d‰ · %s %d‰\n",
                text("Replies","پاسخ"),w.Returns,w.Attempts,w.MedianUS,w.P95US,w.P99US,
                text("Jitter","نوسان"),w.JitterUS,text("Overhead","سربار"),w.OverheadPermille,text("Support","پشتیبانی نمونه"),w.SupportPermille)
        }else{fmt.Fprintln(output,text("Timing unavailable","زمان‌سنجی در دسترس نیست"))}
    }else{fmt.Fprintln(output,text("No controller measurements","اندازه‌گیری کنترل‌گر در دسترس نیست"))}
    fmt.Fprintln(output,text("Node test only. Link creation disabled. Payload ceiling unknown.","فقط آزمون گره‌ها. ایجاد پیوند غیرفعال است. سقف بار داده نامشخص است."))
    return r.State=="ready" || r.State=="passed" || r.State=="cancelled"
}
