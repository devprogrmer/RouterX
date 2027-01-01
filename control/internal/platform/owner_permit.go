package platform

import (
    "context"
    "crypto/subtle"
    "database/sql"
)

// Permit issuance is available only to the trusted local server command.
// Neither the initial permit nor the enrollment session authorizes a desk action.
type OwnerPermit struct{ Process, Secret string }

func (s *Store) IssueOwnerPermit(ctx context.Context, name string) (OwnerPermit,error) {
    p:=OwnerPermit{token(),token()}
    accepted:=false
    err:=s.transaction(ctx,func(tx *sql.Tx)error{
        var id int64
        var enrolled bool
        if e:=tx.QueryRowContext(ctx,`SELECT id, privileged_enrolled_at IS NOT NULL
            FROM rx_accounts WHERE handle=$1 AND role='admin' AND id=(SELECT account FROM rx_initial_owner) AND NOT blocked FOR UPDATE`,name).Scan(&id,&enrolled);e!=nil{return denied}
        if !enrolled {
            result,e:=tx.ExecContext(ctx,`INSERT INTO rx_owner_permits(account,process,permit,expires)
                VALUES($1,$2,$3,clock_timestamp()+interval '10 minutes')
                ON CONFLICT(account) DO UPDATE SET process=excluded.process,permit=excluded.permit,
                expires=excluded.expires,enrollment=NULL,ceremony=NULL WHERE rx_owner_permits.expires<=clock_timestamp()`,
                id,digest(p.Process),digest(p.Secret))
            if e!=nil{return e}
            n,e:=result.RowsAffected()
            if e!=nil{return e}
            accepted=n==1
        }
        if !accepted{return audit(ctx,tx,id,id,"owner_permit_denied")}
        return audit(ctx,tx,id,id,"owner_permit_issued")
    })
    if err!=nil || !accepted{return OwnerPermit{},denied}
    return p,nil
}

func (s *Store) claimOwnerPermit(ctx context.Context,name,password string,p OwnerPermit)(string,error){
    if len(p.Process)!=64 || len(p.Secret)!=64{return "",denied}
    var id int64
    var salt,want []byte
    if s.db.QueryRowContext(ctx,`SELECT id,salt,digest FROM rx_accounts
        WHERE handle=$1 AND role='admin' AND id=(SELECT account FROM rx_initial_owner) AND NOT blocked AND privileged_enrolled_at IS NULL`,name).Scan(&id,&salt,&want)!=nil{return "",denied}
    got,err:=s.hash(password,salt)
    match:=err==nil && subtle.ConstantTimeCompare(want,got)==1
    grant:=token()
    accepted:=false
    err=s.transaction(ctx,func(tx *sql.Tx)error{
        var locked int64
        if tx.QueryRowContext(ctx,`SELECT id FROM rx_accounts WHERE id=$1 AND digest=$2
            AND role='admin' AND id=(SELECT account FROM rx_initial_owner) AND NOT blocked AND privileged_enrolled_at IS NULL FOR UPDATE`,id,want).Scan(&locked)!=nil{return denied}
        if match{
            result,e:=tx.ExecContext(ctx,`UPDATE rx_owner_permits SET permit=NULL,enrollment=$1
                WHERE account=$2 AND process=$3 AND permit=$4 AND expires>clock_timestamp() AND enrollment IS NULL`,
                digest(grant),id,digest(p.Process),digest(p.Secret))
            if e!=nil{return e}
            n,e:=result.RowsAffected()
            if e!=nil{return e}
            accepted=n==1
        }
        if !accepted{return audit(ctx,tx,id,id,"owner_claim_denied")}
        return audit(ctx,tx,id,id,"owner_permit_claimed")
    })
    if err!=nil || !accepted{return "",denied}
    return grant,nil
}
