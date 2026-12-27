package platform

import (
    "context"
    "database/sql"
    "time"
)

// Calendar terms clamp to the final valid UTC day of the target month.
func addTerm(from time.Time,months int)time.Time{
    start:=from.AddDate(0,months,1-from.Day())
    day:=min(from.Day(),start.AddDate(0,1,-1).Day())
    return start.AddDate(0,0,day-1)
}

func configureCampaign(ctx context.Context,tx *sql.Tx,a account,p request)error{
    if a.Role!="admin"{return denied}
    if !p.Available{
        if _,err:=tx.ExecContext(ctx,"UPDATE rx_campaign SET enabled=false");err!=nil{return err}
        return audit(ctx,tx,a.ID,a.ID,"campaign_disabled")
    }
    if p.Starts.IsZero() || p.Ends.IsZero() || p.Inviter>106751 || p.Invited>106751{return denied}
    _,err:=tx.ExecContext(ctx,`INSERT INTO rx_campaign(enabled,starts,ends,minimum,plan,inviter,invited,monthly)
        VALUES(true,$1,$2,$3,nullif($4,''),$5,$6,$7)
        ON CONFLICT(singleton) DO UPDATE SET enabled=true,starts=excluded.starts,ends=excluded.ends,
        minimum=excluded.minimum,plan=excluded.plan,inviter=excluded.inviter,invited=excluded.invited,monthly=excluded.monthly`,
        p.Starts,p.Ends,p.Toman,p.Plan,p.Inviter,p.Invited,p.Monthly)
    if err!=nil{return err}
    return audit(ctx,tx,a.ID,a.ID,"campaign_configured")
}

func notice(ctx context.Context,tx *sql.Tx,id int64,event,en,fa string)error{
    _,err:=tx.ExecContext(ctx,`INSERT INTO rx_notices(account,event,en,fa)
        VALUES($1,$2,$3,$4) ON CONFLICT(account,event) DO NOTHING`,id,event,en,fa)
    return err
}

// The purchaser is locked by applyPayment. Invitations point to older
// accounts only. Serialize monthly quota checks on the inviter row.
func billingEvent(ctx context.Context,tx *sql.Tx,buyer int64,sponsor *int64,sale string,reverse bool)error{
    en,fa:="Payment confirmed","پرداخت تأیید شد"
    if reverse{en,fa="Payment reversed","وجه پرداختی برگشت خورد"}
    if err:=notice(ctx,tx,buyer,en+sale,en,fa);err!=nil{return err}
    if sponsor==nil{return nil}
    inviter:=*sponsor
    if inviter>=buyer{return denied}
    var blocked bool
    if err:=tx.QueryRowContext(ctx,"SELECT blocked FROM rx_accounts WHERE id=$1 FOR UPDATE",inviter).Scan(&blocked);err!=nil{return err}
    source:="referral:"+sale
    if reverse{
        res,err:=tx.ExecContext(ctx,`UPDATE rx_credits SET removed=clock_timestamp()
            WHERE source=$1 AND removed IS NULL`,source)
        if err!=nil{return err}
        n,err:=res.RowsAffected()
        if err!=nil || n==0{return err}
        en,fa="Referral reward withdrawn","پاداش معرفی لغو شد"
    }else{
        if blocked{return nil}
        var inviterDays,invitedDays int64
        err:=tx.QueryRowContext(ctx,`SELECT c.inviter,c.invited FROM rx_campaign c JOIN rx_orders o ON o.id=$1
            WHERE enabled AND o.paid>=starts AND o.paid<ends AND o.toman>=minimum
            AND (c.plan IS NULL OR c.plan=o.plan)
            AND NOT EXISTS(SELECT FROM rx_rewards WHERE invited=$2)
            AND (SELECT count(*) FROM rx_rewards WHERE inviter=$3
                AND date_trunc('month',earned AT TIME ZONE 'UTC')=date_trunc('month',o.paid AT TIME ZONE 'UTC'))<monthly
            FOR SHARE OF c`,sale,buyer,inviter).Scan(&inviterDays,&invitedDays)
        if err==sql.ErrNoRows{return nil}
        if err!=nil{return err}
        _,err=tx.ExecContext(ctx,"INSERT INTO rx_rewards(invited,inviter,sale) VALUES($1,$2,$3)",buyer,inviter,sale)
        if err!=nil{return err}
        for id,days:=range map[int64]int64{buyer:invitedDays,inviter:inviterDays}{
            if days==0{continue}
            _,err=tx.ExecContext(ctx,`INSERT INTO rx_credits(account,source,seconds,earned)
                SELECT $1,$2,$3,paid FROM rx_orders WHERE id=$4`,id,source,days*86400,sale)
            if err!=nil{return err}
        }
        en,fa="Referral reward earned","پاداش معرفی ثبت شد"
    }
    for _,id:=range []int64{buyer,inviter}{
        var exists bool
        if err:=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT FROM rx_credits WHERE account=$1 AND source=$2)",id,source).Scan(&exists);err!=nil{return err}
        if !exists{continue}
        if err:=notice(ctx,tx,id,en+sale,en,fa);err!=nil{return err}
        if id==inviter{
            if err:=projectPurchases(ctx,tx,inviter);err!=nil{return err}
            if reverse{
                if _,err:=tx.ExecContext(ctx,`UPDATE rx_leases SET expires=now() WHERE account=$1
                    AND expires>(SELECT active_until FROM rx_accounts WHERE id=$1)`,id);err!=nil{return err}
            }
        }
    }
    return nil
}
