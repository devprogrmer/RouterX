package platform

import (
    "testing"
    "time"

    "github.com/go-webauthn/webauthn/protocol"
    wa "github.com/go-webauthn/webauthn/webauthn"
)

func TestPrivilegedKeyPolicy(t *testing.T){
    for _,origin:=range []string{"","http://routerx.test","https://*.routerx.test","https://routerx.test/path","https://person@routerx.test","https://routerx.test?query"}{
        if _,err:=privilegedRP(origin);err==nil{t.Fatal("unsafe origin")}
    }
    rp,err:=privilegedRP("https://relay.routerx.test:39509")
    must(t,err)
    user:=privilegedUser{Handle:digest(token()),Name:"fixture"}
    _,create,err:=user.registerOptions(rp)
    must(t,err)
    key:=wa.Credential{ID:digest(token()),PublicKey:digest(token())}
    user.Keys=[]wa.Credential{key}
    _,login,err:=rp.BeginLogin(user)
    must(t,err)
    for _,session:=range []*wa.SessionData{create,login}{
        if session.UserVerification!=protocol.VerificationRequired || !session.Expires.After(time.Now()) ||
            session.Challenge=="" || create.Challenge==login.Challenge{t.Fatal("weak ceremony defaults")}
    }
    for mask:=0;mask<32;mask++{
        key.Flags.UserPresent=mask&1!=0
        key.Flags.UserVerified=mask&2!=0
        key.Flags.BackupEligible=mask&4!=0
        key.Flags.BackupState=mask&8!=0
        key.Authenticator.CloneWarning=mask&16!=0
        if validPrivilegedKey(&key,true)!=(mask==3) || validPrivilegedKey(&key,false)!=(mask==3 || mask==7 || mask==15){
            t.Fatalf("unexpected flags %d",mask)
        }
    }
}
