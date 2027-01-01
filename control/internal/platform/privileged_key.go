package platform

import (
    "bytes"
    "net/http"
    "net/url"
    "strings"
    "time"

    "github.com/go-webauthn/webauthn/protocol"
    wa "github.com/go-webauthn/webauthn/webauthn"
)

// Construct once from trusted server configuration, never from an incoming Host.
func privilegedRP(origin string)(*wa.WebAuthn,error){
    u,err:=url.Parse(origin)
    if err!=nil || u.Scheme!="https" || u.Hostname()=="" || origin!="https://"+u.Host ||
        strings.ContainsAny(u.Host,"*%") || u.User!=nil {return nil,denied}
    timeout:=wa.TimeoutConfig{Enforce:true,Timeout:2*time.Minute,TimeoutUVD:2*time.Minute}
    return wa.New(&wa.Config{
        RPID:u.Hostname(),RPDisplayName:"RouterX",RPOrigins:[]string{origin},
        AuthenticatorSelection:protocol.AuthenticatorSelection{UserVerification:protocol.VerificationRequired},
        Timeouts:wa.TimeoutsConfig{Registration:timeout,Login:timeout},
    })
}

type privilegedUser struct{
    Handle []byte
    Name string
    Keys []wa.Credential
}
func(u privilegedUser) WebAuthnID()[]byte{return u.Handle}
func(u privilegedUser) WebAuthnName()string{return u.Name}
func(u privilegedUser) WebAuthnDisplayName()string{return u.Name}
func(u privilegedUser) WebAuthnCredentials()[]wa.Credential{return u.Keys}

func(u privilegedUser) registerOptions(rp *wa.WebAuthn)(*protocol.CredentialCreation,*wa.SessionData,error){
    exclude:=make([]protocol.CredentialDescriptor,0,len(u.Keys))
    for i:=range u.Keys{exclude=append(exclude,u.Keys[i].Descriptor())}
    return rp.BeginRegistration(u,wa.WithExclusions(exclude))
}

func validPrivilegedKey(key *wa.Credential,backup bool)bool{
    if key==nil || len(key.ID)==0 || len(key.PublicKey)==0 || key.Authenticator.CloneWarning{return false}
    flags:=key.Flags
    return flags.UserPresent && flags.UserVerified && (!flags.BackupState || flags.BackupEligible) &&
        (!backup || (!flags.BackupEligible && !flags.BackupState))
}

// The caller loads and consumes single-use session data from the database.
// Never infer current UV from historical credential flags.
func(u privilegedUser) finish(rp *wa.WebAuthn, session wa.SessionData, r *http.Request, register,backup bool)(*wa.Credential,error){
    if session.UserVerification!=protocol.VerificationRequired || !session.Expires.After(time.Now()) ||
        len(u.Handle)!=32 || !bytes.Equal(session.UserID,u.Handle){return nil,denied}
    var key *wa.Credential
    var err error
    if register{
        key,err=rp.FinishRegistration(u,session,r)
    }else{
        key,err=rp.FinishLogin(u,session,r)
    }
    if err!=nil || !validPrivilegedKey(key,backup){return nil,denied}
    if register{
        for _,other:=range u.Keys{
            if bytes.Equal(other.ID,key.ID)||bytes.Equal(other.PublicKey,key.PublicKey){return nil,denied}
        }
    }
    return key,nil
}
