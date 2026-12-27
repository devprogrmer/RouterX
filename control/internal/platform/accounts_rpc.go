package platform

import (
    "bytes"
    "context"
    "io"
    "net/http"
    "strings"

    "google.golang.org/grpc"
    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/credentials"
    "google.golang.org/grpc/metadata"
    "google.golang.org/grpc/peer"
    "google.golang.org/grpc/status"
    "google.golang.org/protobuf/types/known/wrapperspb"
)

const accountsService = "routerx.v1.Accounts"

// Fixed method table. A caller cannot redirect the bridge to a node or issuer endpoint.
var accountMethods = map[string]string{
    "Register": "register",
    "Login": "login",
    "Recover": "recover",
    "Logout": "logout",
    "Me": "me",
    "RegisterDevice": "device",
    "RevokeDevice": "revoke",
    "Lease": "lease",
    "Dashboard": "dashboard",
    "AdminRevoke": "admin-revoke",
    "AdminBlock": "admin-block",
    "CreateOrder": "order",
    "OpenTicket": "ticket",
    "Reply": "admin-reply",
}

type accountBridge struct{ api http.Handler }

type apiResponse struct {
    bytes.Buffer
    header http.Header
    code int
}

func (r *apiResponse) Header() http.Header { return r.header }
func (r *apiResponse) WriteHeader(code int) { r.code = code }

func (b *accountBridge) call(ctx context.Context, op string, in *wrapperspb.BytesValue) (any,error) {
    client, ok := peer.FromContext(ctx)
    if !ok || client.Addr == nil { return nil,status.Error(codes.Unauthenticated,"peer required") }
    tlsInfo, ok := client.AuthInfo.(credentials.TLSInfo)
    if !ok { return nil,status.Error(codes.Unauthenticated,"TLS required") }
    r, err := http.NewRequestWithContext(ctx,http.MethodPost,"/v1/"+op,bytes.NewReader(in.Value))
    if err != nil { return nil,status.Error(codes.Internal,"request") }
    r.RemoteAddr, r.TLS = client.Addr.String(), &tlsInfo.State
    r.Header.Set("Content-Type","application/json")
    r.Header.Set("X-RouterX","1")
    auth := metadata.ValueFromIncomingContext(ctx,"authorization")
    if len(auth)>0 {
        if len(auth)!=1 || !strings.HasPrefix(auth[0],"Bearer ") || len(auth[0])!=71 {
            return nil,status.Error(codes.Unauthenticated,"invalid authorization")
        }
        r.AddCookie(&http.Cookie{Name:cookie,Value:auth[0][7:]})
    }
    out := &apiResponse{header:make(http.Header),code:200}
    b.api.ServeHTTP(out,r)
    switch out.code {
    case 200:
    case 400: return nil,status.Error(codes.InvalidArgument,"invalid request")
    case 429: return nil,status.Error(codes.ResourceExhausted,"retry later")
    default: return nil,status.Error(codes.PermissionDenied,"request denied")
    }
    if op=="login" {
        c,err := http.ParseSetCookie(out.header.Get("Set-Cookie"))
        if err!=nil || c.Name!=cookie || len(c.Value)!=64 { return nil,status.Error(codes.Internal,"session") }
        if err:=grpc.SetHeader(ctx,metadata.Pairs("rx-session",c.Value));err!=nil {return nil,err}
    }
    return wrapperspb.Bytes(out.Bytes()),nil
}

// Both transports share the same limiter, transaction and verified TLS peer.
func accountIngress(api http.Handler) http.Handler {
    bridge := &accountBridge{api}
    server := grpc.NewServer(grpc.MaxRecvMsgSize(8200),grpc.MaxConcurrentStreams(64))
    desc := grpc.ServiceDesc{ServiceName:accountsService,HandlerType:(*interface{})(nil)}
    for method,op := range accountMethods {
        desc.Methods = append(desc.Methods,grpc.MethodDesc{MethodName:method,Handler:
            func(s any,ctx context.Context,decode func(any)error,intercept grpc.UnaryServerInterceptor)(any,error){
                in:=new(wrapperspb.BytesValue)
                if err:=decode(in);err!=nil{return nil,err}
                call:=func(ctx context.Context,v any)(any,error){return bridge.call(ctx,op,v.(*wrapperspb.BytesValue))}
                if intercept==nil{return call(ctx,in)}
                return intercept(ctx,in,&grpc.UnaryServerInfo{Server:s,FullMethod:"/"+accountsService+"/"+method},call)
            }})
    }
    server.RegisterService(&desc,bridge)
    return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
        if strings.HasPrefix(r.Header.Get("Content-Type"),"application/grpc") {
            if r.TLS==nil || r.ProtoMajor!=2 || r.Header.Get("Origin")!="" {
                w.WriteHeader(http.StatusForbidden)
                return
            }
            server.ServeHTTP(w,r)
            return
        }
        if r.URL.Path=="/v1" && r.Method=="GET" {
            if r.TLS==nil {w.WriteHeader(403);return}
            w.Header().Set("Content-Type","application/json")
            io.WriteString(w,`{"version":1,"status":"stable","grpc":"routerx.v1.Accounts"}`)
            return
        }
        api.ServeHTTP(w,r)
    })
}
