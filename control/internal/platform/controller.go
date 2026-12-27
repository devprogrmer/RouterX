package platform

import (
    "context"
    "crypto/sha256"
    "database/sql"
    "encoding/hex"
    "encoding/json"
    "strconv"
    "time"

    "github.com/devprogrmer/RouterX/control/internal/fabric"
)

// ControllerTarget is a single operator-configured authority/node/key tuple.
// An empty or malformed tuple disables both actions. No model controls it.
func (s *Store) ControllerTarget(tuple string) { s.controllerTarget=tuple }

// changeFence takes the same lock used by publication and admission. The
// operator approves an exact generation. No signing or lease mutation here.
func (s *Store) changeFence(ctx context.Context,tx *sql.Tx,a account,op string,p request) error {
    root,err:=deliveryID(p.Pair)
    if err!=nil || a.Role!="admin" || !handle.MatchString(p.Name) || p.Revision<=0 ||
        (op!="admin-quarantine" && op!="admin-recover-node") || s.controllerTarget=="" {return denied}
    var raw,held []byte
    var available bool
    err=tx.QueryRowContext(ctx,`SELECT snapshot,controller_key,
        controller_changed IS NULL OR controller_changed<clock_timestamp()-interval '1 minute'
        FROM rx_fabric_heads WHERE authority=$1 AND generation=$2 AND scheduled AND NOT paused FOR UPDATE`,
        root[:],p.Revision).Scan(&raw,&held,&available)
    now:=time.Now()
    var plan fabric.Snapshot
    if err!=nil || len(raw)<=64 || fabric.ValidatePublication(root[:],nil,raw,now)!=nil ||
        json.Unmarshal(raw[:len(raw)-64],&plan)!=nil || plan.Generation!=uint64(p.Revision) {return denied}
    digest:=sha256.Sum256(raw[:len(raw)-64])
    // Lock evidence against concurrent replacement until audit and fence commit.
    rows,err:=tx.QueryContext(ctx,`SELECT node FROM rx_link_reports WHERE digest=$1 ORDER BY node LIMIT 1025 FOR SHARE`,digest[:])
    if err!=nil {return err}
    for rows.Next() {}
    if err=rows.Err();err!=nil {return err}
    samples,err:=currentSamples(ctx,tx,raw,time.Now())
    if err!=nil {return err}
    var target fabric.Node
    for _,n:=range plan.Nodes {if n.ID==p.Name {target=n}}
    key:=hex.EncodeToString(target.PublicKey[:])
    if target.Role!="egress" || s.controllerTarget!=p.Pair+"/"+p.Name+"/"+key {return denied}
    v,ok:=samples[p.Name]
    if !ok || v.stable<5 {return denied}
    var next []byte
    if op=="admin-quarantine" {
        if len(held)!=0 || !available || target.State!="active" ||
            (v.link!="mismatch" && v.link!="absent" && v.load<95) {return denied}
        spare:=false
        for _,n:=range plan.Nodes {
            b:=samples[n.ID]
            if n.ID!=target.ID && n.Role=="egress" && n.Region==target.Region && n.State=="active" &&
                len(plan.Sets[n.ID])==0 && b.link=="unassigned" && b.load<75 && b.stable>=5 {spare=true}
        }
        if !spare {return denied}
        next=target.PublicKey[:]
    } else if hex.EncodeToString(held)!=key || v.load>=75 ||
        (len(plan.Sets[p.Name])==0 && v.link!="unassigned") ||
        (len(plan.Sets[p.Name])!=0 && v.link!="recent") {return denied}
    if _,err=tx.ExecContext(ctx,`UPDATE rx_fabric_heads SET controller_key=$2,
        controller_changed=clock_timestamp() WHERE authority=$1`,root[:],next);err!=nil{return err}
    return audit(ctx,tx,a.ID,a.ID,"controller."+op+"."+p.Name+"."+strconv.FormatInt(p.Revision,10))
}

// Exclude only the pinned identity. Normal scheduler safety and active
// reservation protection remain authoritative even when a fence is cleared.
func applyFence(ctx context.Context,tx *sql.Tx,root []byte,plan fabric.Snapshot,samples map[string]sample) error {
    var held []byte
    if err:=tx.QueryRowContext(ctx,"SELECT controller_key FROM rx_fabric_heads WHERE authority=$1",root).Scan(&held);err!=nil{return err}
    if len(held)==32 {
        for _,n:=range plan.Nodes {if n.PublicKey==[32]byte(held) {delete(samples,n.ID)}}
    }
    return nil
}
