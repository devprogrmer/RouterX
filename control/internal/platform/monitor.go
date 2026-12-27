package platform

import (
 "github.com/devprogrmer/RouterX/control/internal/observe"
 "context"
 "crypto/sha256"
 "database/sql"
 "encoding/json"
 "errors"
 "fmt"
 "net/http"
 "os"
 "path/filepath"
 "strings"
 "time"

 "github.com/devprogrmer/RouterX/control/internal/fabric"
)

type observation struct {
 fingerprint [32]byte
 plan []byte
 liveDir string
 key []byte
}

// Credentials are loaded once, before the HTTPS listener starts. Dashboard
// data is a projection of signed intent. No private addresses or keys escape.
func (s *Store) ConfigureMonitoring(dir string)error{
 read:=func(name string)([]byte,error){return os.ReadFile(filepath.Join(dir,name))}
 var settings observation
 pin,err:=read("monitor.sha256")
 if err==nil{
  if len(pin)!=32 || [32]byte(pin)==[32]byte{}{return denied}
  settings.fingerprint=[32]byte(pin)
 }else if !errors.Is(err,os.ErrNotExist){return err}
 root,err:=read("fabric.pub")
 if err==nil{
  if os.Getenv("ROUTERX_LIVE_PLAN")=="1"{settings.liveDir="/run/routerx-platform-plans"}
  var plan []byte
  var e error
  if settings.liveDir!=""{plan,e=fabric.ReadSnapshot(settings.liveDir)}else{plan,e=read("snapshot.signed")}
  if e!=nil || len(root)!=32 || len(plan)>1<<20{return denied}
  settings.key=root
  if settings.liveDir==""{settings.plan=plan}
 }else if !errors.Is(err,os.ErrNotExist)||os.Getenv("ROUTERX_LIVE_PLAN")=="1"{return err}
 s.observation=settings
 return nil
}

type publicNode struct{
 Node string `json:"node"`
 Role string `json:"role"`
 Region string `json:"region"`
 State string `json:"state"`
 Outbound string `json:"outbound"`
 Links int `json:"links"`
 Capacity int `json:"capacity"`
 Generation string `json:"generation"`
 Expires time.Time `json:"expires"`
}

func (s *Store) currentPlan() []byte {
	if s.observation.liveDir == "" {
		return s.observation.plan
	}
	// Fail closed if the mount is unavailable. Never fall back to an old lease.
	blob, _ := fabric.ReadSnapshot(s.observation.liveDir)
	return blob
}

func(s *Store)desired(blob []byte,now time.Time)[]publicNode{
 rows:=[]publicNode{}
 if len(blob)<=64{return rows}
 var snapshot fabric.Snapshot
 if json.Unmarshal(blob[:len(blob)-64],&snapshot)!=nil || len(snapshot.Nodes)==0{return rows}
 first:=snapshot.Nodes[0]
 if _,e:=fabric.Reconcile(s.observation.key,blob,first.ID,first.PublicKey,fabric.Fence{},nil,now);e!=nil{return rows}
 next:=map[string][]string{}
 degree:=map[string]int{}
 for _,edge:=range snapshot.Edges{
 next[edge.From]=append(next[edge.From],edge.To)
 degree[edge.From]++
 degree[edge.To]++
 }
 for _,n:=range snapshot.Nodes{
 rows=append(rows, publicNode{n.ID,n.Role,n.Region,n.State,strings.Join(next[n.ID],", "),degree[n.ID],int(n.MaxLinks),fmt.Sprint(snapshot.Generation),time.Unix(snapshot.Expires,0).UTC()})
 }
 return rows
}

func (s *Store) overview(ctx context.Context,tx *sql.Tx,id int64)(map[string]json.RawMessage,error){
 views,e:=snapshot(ctx,tx,id,true)
 if e!=nil{return nil,e}
 now:=time.Now()
 blob:=s.currentPlan()
 nodes:=s.desired(blob,now)
 reports,e:=s.linkViews(ctx,tx,blob,nodes,now)
 if e!=nil{return nil,e}
 if s.issuer!=nil{
  var info []byte
  e=tx.QueryRowContext(ctx,`SELECT json_build_array(json_build_object(
   'revision',revision::text,'games',games,'rules',rules,'expires',expires,'updated',updated))
   FROM rx_catalog WHERE authority=$1`,[]byte(s.issuer.root)).Scan(&info)
  if e!=nil{return nil,e}
  views["catalog"]=info
 }
 views["link_health"],e=json.Marshal(reports)
 if e!=nil{return nil,e}
 views["operations"],e=s.operationSummary(ctx,tx,blob,now)
 if e!=nil{return nil,e}
 views["topology"],e=json.Marshal(nodes)
 return views,e
}

func (s *Store) operationSummary(ctx context.Context,tx *sql.Tx,blob []byte,now time.Time)(json.RawMessage,error){
 day,slot:=ispBucket(now)
 var summary []byte
 // Scope never leaves the server. Report only the number of qualified
 // cohorts by access type. Suppress membership and individual preferences.
 e:=tx.QueryRowContext(ctx,`WITH latest AS (
   SELECT DISTINCT ON (scope,access,provider,participant) scope,access,provider,day_no,vote
   FROM rx_isp_votes WHERE slot=$1 AND day_no BETWEEN $2::bigint-13 AND $2
   ORDER BY scope,access,provider,participant,day_no DESC
 ), qualified AS (
   SELECT access FROM latest GROUP BY scope,access,provider
   HAVING count(*)>=10 AND count(DISTINCT day_no)>=3 AND count(*) FILTER(WHERE day_no>=$2-1)>=3
   AND greatest(count(*) FILTER(WHERE vote=1), count(*) FILTER(WHERE vote=-1))*4>=count(*)*3
 )
 SELECT json_build_array(json_build_object(
   'fixed',(SELECT count(*) FROM qualified WHERE access='fixed'),
   'mobile',(SELECT count(*) FROM qualified WHERE access='mobile'),
   'regional',(SELECT count(*) FROM qualified WHERE access='regional'),
   'sent',sum(sent)::text,'received',sum(received)::text,
   'active',count(*) FILTER(WHERE expires>clock_timestamp()),
   'model',$3::boolean,'observed',$4::bigint,
   'recovery',(SELECT CASE WHEN paused THEN 'paused' WHEN scheduled THEN 'scheduled' ELSE 'manual' END
               FROM rx_fabric_heads WHERE authority=$5 AND snapshot=$6)))
 FROM rx_leases`,slot,day,s.model!=nil,now.Unix(),s.observation.key,blob).Scan(&summary)
 return summary,e
}

func (s *Store) metrics(w http.ResponseWriter,r *http.Request){
 w.Header().Set("Cache-Control","no-store")
 pin:=s.observation.fingerprint
 if pin==[32]byte{} || r.TLS==nil || len(r.TLS.VerifiedChains)==0 || len(r.TLS.PeerCertificates)==0 ||
  sha256.Sum256(r.TLS.PeerCertificates[0].Raw)!=pin{w.WriteHeader(http.StatusForbidden);return}
 if !s.telemetry.read.admit(w,2){return}
 defer s.telemetry.read.leave()
 ctx,cancel:=context.WithTimeout(r.Context(),2*time.Second)
 defer cancel()
 var sessions,leases,incidents,issued,atRisk,enabled int64
 if e:=s.db.QueryRowContext(ctx,`SELECT
 (SELECT count(*) FROM rx_sessions WHERE expires>now()),
 (SELECT count(*) FROM rx_leases WHERE expires>now()),
 (SELECT count(*) FROM rx_incidents a WHERE revision=1 AND NOT EXISTS
  (SELECT 1 FROM rx_incidents b WHERE b.id=a.id AND b.revision=3)),
 (SELECT count(*) FROM rx_enrollment WHERE used IS NOT NULL AND valid_until>now()),
 (SELECT count(*) FROM rx_enrollment WHERE used IS NOT NULL AND valid_until>now() AND valid_until<=now()+interval '2 hours'),
 (SELECT count(*) FROM rx_enrollment WHERE used IS NOT NULL AND valid_until>now() AND renew_until>now())`).Scan(&sessions,&leases,&incidents,&issued,&atRisk,&enabled);e!=nil{
  w.WriteHeader(http.StatusServiceUnavailable);return
 }
 now:=time.Now()
 blob:=s.currentPlan()
 nodes:=s.desired(blob,now)
 reports,err:=s.linkViews(ctx,s.db,blob,nodes,now)
 if err!=nil{w.WriteHeader(http.StatusServiceUnavailable);return}
 var fresh,recent,faults int64
 for _,row:=range reports{
  if row.Link!="missing" && row.Link!="stale"{fresh++}
  if row.Link=="recent"{recent++}
  switch row.Link {case "absent","unexpected","mismatch":faults++}
 }
 w.Header().Set("Content-Type","text/plain; version=0.0.4; charset=utf-8")
 gauge:=func(name,help string,value int64){
  fmt.Fprintf(w,"# HELP routerx_%s %s\n# TYPE routerx_%s gauge\nrouterx_%s %d\n",name,help,name,name,value)
 }
 counter:=func(name string,v uint64){
  fmt.Fprintf(w,"# HELP routerx_%s_total Cumulative discarded telemetry operations.\n# TYPE routerx_%s_total counter\nrouterx_%s_total %d\n",name,name,name,v)
 }
 drops,failed:=observe.Loss()
 counter("trace_dropped",drops)
 counter("trace_failed",failed)
 counter("scrape_rejected",s.telemetry.read.rejected.Load())
 counter("link_rejected",s.telemetry.links.rejected.Load())
 counter("isp_rejected",s.telemetry.votes.rejected.Load()+s.telemetry.erase.rejected.Load())
 s.transportDecisions.WriteMetrics(w)
 gauge("sessions","Unexpired account sessions.",sessions)
 gauge("leases","Unexpired game seat reservations.",leases)
 gauge("incidents","Open or monitored incidents.",incidents)
 gauge("node_certificates","Unexpired enrolled node certificates.",issued)
 gauge("node_certificates_at_risk","Enrolled certificates expiring within two hours.",atRisk)
 gauge("node_renewals_enabled","Unexpired node certificates with active renewal authorization.",enabled)
 gauge("fresh_link_reports","Assigned nodes reporting this generation within fifteen seconds.",fresh)
 gauge("recent_wire_handshakes","Fresh reports with a WireGuard handshake within 150 seconds at observation.",recent)
 gauge("wire_link_faults","Fresh reports of missing, unexpected or mismatched WireGuard interfaces.",faults)
 gauge("desired_nodes","Nodes in the current valid signed topology.",int64(len(nodes)))
 var expiry int64
 if len(nodes)>0{expiry=nodes[0].Expires.Unix()}
 gauge("topology_expiry_timestamp_seconds","Signed plan expiry or zero if unavailable.",expiry)
}
