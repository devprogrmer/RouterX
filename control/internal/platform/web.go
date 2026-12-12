package platform

import (
 "embed"
 "io/fs"
 "net/http"
)

// Compiled by the hosted web build before the native platform is linked.
//go:embed public
var site embed.FS

func portal()http.Handler{
 root,err:=fs.Sub(site,"public");if err!=nil{panic(err)}
 files:=http.FileServer(http.FS(root))
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
 w.Header().Set("Content-Security-Policy","default-src 'self'; frame-ancestors 'none'; base-uri 'none'; object-src 'none'; form-action 'self'")
 w.Header().Set("X-Content-Type-Options","nosniff")
 w.Header().Set("Referrer-Policy","no-referrer")
 if r.URL.Path!="/"{
 info,err:=fs.Stat(root,r.URL.Path[1:])
 if err!=nil || info.IsDir(){http.NotFound(w,r);return}
 }
 files.ServeHTTP(w,r)
 })
}
