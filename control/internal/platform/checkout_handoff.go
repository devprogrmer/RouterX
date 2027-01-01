package platform

import (
    "context"
    "database/sql"
    "net/url"
    "regexp"
    "time"
)

// Only an approved adapter can mint a browser navigation. The credential,
// reference and internal redemption proof never appear in a navigation URL.
// The adapter must bind its public locator to a single use and the deadline.
type checkoutNavigator interface {
    checkoutOrigin() string
    navigation(context.Context, checkoutIdentity, string, time.Time) (string,error)
}

type checkoutTicket struct {
    Code string
    Expires time.Time
}

var paymentPath=regexp.MustCompile("^/pay/[a-zA-Z0-9_-]{16,128}$")
var paymentHost=regexp.MustCompile("^[a-z0-9]+([.-][a-z0-9]+)+$")

func trustedPaymentURL(origin,link string)bool{
    u,e:=url.Parse(link)
    return e==nil && u.Scheme=="https" && paymentHost.MatchString(u.Host) &&
        origin=="https://"+u.Host && paymentPath.MatchString(u.Path) && link==origin+u.Path
}

func (s *Store) checkoutHandoff(ctx context.Context,raw string,p request,redeem bool)(any,error){
    ticket:=checkoutTicket{}
    var target checkoutIdentity
    var ref string
    var adapter checkoutNavigator
    err:=s.authorized(ctx,raw,false,func(tx *sql.Tx,a account)error{
        if a.Role!="player" || !checkoutAttempt.MatchString(p.RequestKey){return denied}
        // Lock both records before checking the current checkout terms.
        e:=tx.QueryRowContext(ctx,`SELECT c.sale,c.provider,c.attempt::text,o.toman,c.reference
            FROM rx_checkout c JOIN rx_orders o ON o.id=c.sale JOIN rx_gateways g ON g.provider=c.provider
            WHERE c.sale=$1 AND o.account=$2 AND c.attempt=$3 AND o.paid IS NULL AND o.reversed IS NULL
            AND c.provider_outcome IS NULL AND c.dispatched IS NOT NULL AND c.reference IS NOT NULL AND c.continue_until>clock_timestamp()
            AND g.enabled AND g.healthy_until>clock_timestamp() FOR UPDATE OF o,c`,p.Order,a.ID,p.RequestKey).
            Scan(&target.Order,&target.Provider,&target.Attempt,&target.Toman,&ref)
        if e!=nil{return denied}
        adapter,_=s.gatewayConfig.transports[target.Provider].(checkoutNavigator)
        if adapter==nil{return denied}
        if !redeem{
            ticket.Code=token()
            return tx.QueryRowContext(ctx,`UPDATE rx_checkout SET handoff_proof=$2,handoff_session=$3,
                handoff_toman=$4,handoff_until=least(continue_until,clock_timestamp()+interval '90 seconds')
                WHERE sale=$1 AND continue_until>clock_timestamp() RETURNING handoff_until`,
                p.Order,digest(ticket.Code),digest(raw),target.Toman).Scan(&ticket.Expires)
        }
        if len(p.Code)!=64{return denied}
        return tx.QueryRowContext(ctx,`UPDATE rx_checkout SET handoff_proof=NULL,handoff_session=NULL
            WHERE sale=$1 AND handoff_proof=$2 AND handoff_session=$3 AND handoff_toman=$4
            AND handoff_until>clock_timestamp() AND continue_until>clock_timestamp()
            RETURNING least(handoff_until,continue_until)`,p.Order,digest(p.Code),digest(raw),target.Toman).Scan(&ticket.Expires)
    })
    if err!=nil{return nil,denied}
    if !redeem{return ticket,nil}
    // Commit consumption before adapter I/O. Failure never repeats initiation.
    bounded,cancel:=context.WithDeadline(ctx,ticket.Expires)
    defer cancel()
    link,e:=adapter.navigation(bounded,target,ref,ticket.Expires)
    if e!=nil || bounded.Err()!=nil || !trustedPaymentURL(adapter.checkoutOrigin(),link){return nil,denied}
    return map[string]string{"URL":link},nil
}
