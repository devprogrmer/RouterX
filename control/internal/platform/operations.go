package platform

import (
 "context"
 "database/sql"
 "strings"
 "unicode"
 "unicode/utf8"
)

func publicText(s string)bool{
 if strings.TrimSpace(s)=="" || utf8.RuneCountInString(s)>240{return false}
 for _,r:=range s{
  if unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control,r){return false}
 }
 return true
}

// Staff explicitly author both public messages. Internal logs and incident
// reporter identity never enter the player projection.
func publish(ctx context.Context,tx *sql.Tx,a account,p request)(int64,error){
 if a.Role!="admin" || !publicText(p.English) || !publicText(p.Persian){return 0,denied}
 var id int64
 var err error
 if p.Target==0 && p.Revision==0{
 err=tx.QueryRowContext(ctx,"INSERT INTO rx_incidents(revision,actor,en,fa) VALUES(1,$1,$2,$3) RETURNING id",a.ID,p.English,p.Persian).Scan(&id)
 }else if p.Target>0 && (p.Revision==1 || p.Revision==2){
 // Append only. The composite key disallows stale concurrent transitions.
 err=tx.QueryRowContext(ctx,`INSERT INTO rx_incidents(id,revision,actor,en,fa)
 SELECT id,revision+1,$1,$2,$3 FROM rx_incidents WHERE id=$4 AND revision=$5 RETURNING id`,a.ID,p.English,p.Persian,p.Target,p.Revision).Scan(&id)
 }else{return 0,denied}
 if err!=nil{return 0,denied}
 kind:=[3]string{"incident_opened","incident_monitoring","incident_resolved"}[p.Revision]
 return id,audit(ctx,tx,a.ID,a.ID,kind)
}

func revokePlayer(ctx context.Context,tx *sql.Tx,a account,p request)error{
 if a.Role!="admin" || p.Target<=0{return denied}
 var player account
 if err:=tx.QueryRowContext(ctx,"SELECT id FROM rx_accounts WHERE id=$1 AND role='player' FOR UPDATE",p.Target).Scan(&player.ID);err!=nil{return denied}
 return revokeDevice(ctx,tx,a.ID,player.ID,p.Device)
}
