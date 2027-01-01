package net.routerx.mobile

import android.app.NotificationManager
import android.os.Build
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.layout.*
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalView
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.LifecycleEventObserver
import androidx.lifecycle.findViewTreeLifecycleOwner
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import org.json.JSONObject
import java.text.DateFormat
import java.text.NumberFormat
import java.util.Date
import java.util.Locale

private data class CenterChange(val action:PlayerAction,val value:String,val label:String)

@Composable
internal fun AccountCenter(fa:Boolean,api:PlayerApi,busy:Boolean,submit:(suspend ()->Unit)->Unit){
    fun t(p:String,e:String)=if(fa)p else e
    val context=LocalContext.current
    val prefs=remember(context){context.getSharedPreferences("account_navigation",0)}
    val pages=listOf(t("تمدید اشتراک","Renew subscription"),t("دستگاه‌ها و نشست‌ها","Devices and sessions"),t("مرکز اعلان‌ها","Notification center"))
    var resume by remember { mutableIntStateOf(prefs.getInt("section",-1)) }
    var page by remember { mutableIntStateOf(-1) }
    var data by remember(api) { mutableStateOf<JSONObject?>(null) }
    var pending by remember(api) { mutableStateOf<CenterChange?>(null) }
    val locale=remember(fa){Locale(if(fa)"fa" else "en")}
    val number=remember(locale){NumberFormat.getIntegerInstance(locale)}
    val dates=remember(locale){DateFormat.getDateTimeInstance(DateFormat.MEDIUM,DateFormat.SHORT,locale)}
    val manager=context.getSystemService(NotificationManager::class.java)
    var allowed by remember { mutableStateOf(manager.areNotificationsEnabled()) }
    val permission=rememberLauncherForActivityResult(ActivityResultContracts.RequestPermission()){
        allowed=manager.areNotificationsEnabled()
    }
    fun navigate(index:Int){
        pending=null
        page=index
        resume=index
        prefs.edit().putInt("section",index).apply()
    }
    var outcomes by remember(api){mutableStateOf<Map<String,String>>(emptyMap())}
    val owner=LocalView.current.findViewTreeLifecycleOwner()
    fun load(index:Int,change:CenterChange?=null){
        if(busy)return
        navigate(index)
        data=null
        submit {
            data=withContext(Dispatchers.IO){
                if(change?.action==PlayerAction.PaymentOpen){
                    val link=api.paymentLink(change.value,true)
                    withContext(Dispatchers.Main.immediate){
                        check(owner?.lifecycle?.currentState==Lifecycle.State.RESUMED)
                        context.startActivity(externalPayment(link))
                    }
                }else if(change!=null && change.action!=PlayerAction.PaymentStatus){
                    api.changeCenter(change.action,change.value,true)
                }
                api.center()
            }
            if(index==0){
                val orders=data?.getJSONArray("orders")?:return@submit
                val active=(0 until orders.length()).map{orders.getJSONObject(it)}.filter{it.getString("state")=="reserved"}
                val id=(active.firstOrNull{it.getString("id")==change?.value}?:active.firstOrNull())?.getString("id")
                if(id!=null){
                    val state=withContext(Dispatchers.IO){api.paymentState(id)}
                    outcomes=outcomes+(id to state)
                }
            }
        }
    }
    var foreground by remember{mutableStateOf(false)}
    DisposableEffect(owner){
        val observer=LifecycleEventObserver{_,event->
            if(event==Lifecycle.Event.ON_RESUME)foreground=true
            if(event==Lifecycle.Event.ON_PAUSE)foreground=false
        }
        owner?.lifecycle?.addObserver(observer)
        onDispose{owner?.lifecycle?.removeObserver(observer)}
    }
    var refreshDue by remember(api){mutableStateOf(resume==0)}
    LaunchedEffect(foreground,busy){
        if(!foreground && page==0)refreshDue=true
        if(foreground && !busy && refreshDue && resume==0 && pending==null){
            refreshDue=false
            load(0)
        }
    }
    if(page<0){
        if(resume in pages.indices) TextButton(enabled=!busy,onClick={load(resume)}){
            Text(t("ادامهٔ ","Resume ")+pages[resume])
        }
        pages.forEachIndexed { i,title->
            OutlinedButton(enabled=!busy,onClick={load(i)},modifier=Modifier.fillMaxWidth()){Text(title)}
        }
        return
    }
    Text(pages[page],style=MaterialTheme.typography.titleMedium)
    Row(horizontalArrangement=Arrangement.spacedBy(8.dp)){
        TextButton(enabled=!busy,onClick={navigate(-1);data=null}){Text(t("بازگشت","Back"))}
        TextButton(enabled=!busy,onClick={load(page)}){Text(t("تازه‌سازی","Refresh"))}
    }
    if(busy) LinearProgressIndicator(Modifier.fillMaxWidth())
    val view=data?:return
    val ask=pending
    if(ask!=null){
        Text(ask.label)
        OutlinedButton(enabled=!busy,onClick={pending=null}){Text(t("انصراف","Cancel"))}
        Button(enabled=!busy,onClick={load(page,ask)}){Text(t("تأیید","Confirm"))}
        return
    }
    fun rows(key:String)=view.getJSONArray(key).let {list->List(list.length()){list.getJSONObject(it)}}
    fun price(row:JSONObject)=number.format(row.getString("toman").toLong())+t(" تومان"," toman")
    val empty=t("هنوز موردی ثبت نشده است.","Nothing here yet.")
    val unread=rows("notices").count{!it.getBoolean("seen")}
    if(view.getBoolean("alerts") && unread>0 && page!=2){
        TextButton(enabled=!busy,onClick={load(2)}){
            Text(t("اعلان‌های خوانده‌نشده","Unread notifications")+" · "+number.format(unread))
        }
    }
    when(page){
        0->{
            TrialControls(fa,api,busy,submit)
            val colors=MaterialTheme.colorScheme
            val valid=view.getBoolean("active")
            val until=view.getLong("until")
            val validity=when{
                valid->t("معتبر تا ","Active until ")+dates.format(Date(until*1000))
                until>0->t("پایان اعتبار: ","Expired on ")+dates.format(Date(until*1000))
                else->t("اشتراک غیرفعال","Inactive subscription")
            }
            Text(validity+" · "+t("ظرفیت: ","Seats: ")+number.format(view.getInt("seats")),
                style=MaterialTheme.typography.bodyMedium,color=colors.onSurfaceVariant)
            val plans=rows("plans")
            val orders=rows("orders")
            if(plans.isEmpty())Text(empty)
            plans.forEach {p->
                val duration=if(p.getInt("months")>0) number.format(p.getInt("months"))+t(" ماه"," months") else number.format(p.getInt("days"))+t(" روز"," days")
                val code="\u2066"+p.getString("code")+"\u2069"
                val title=duration+" · "+t("ظرفیت: ","Seats: ")+number.format(p.getInt("seats"))
                val existing=orders.any{it.getString("plan")==p.getString("code") && it.getString("state") in listOf("pending","reserved")}
                val warning=if(existing)t("برای این طرح سفارش پرداخت‌نشده دارید. سفارش دیگری ثبت شود؟","You have an unpaid order for this plan. Create another?") else t("سفارش ثبت شود؟","Create this order?")
                Surface(color=colors.surfaceVariant,shape=MaterialTheme.shapes.large,modifier=Modifier.fillMaxWidth()){
                    Column(Modifier.padding(16.dp),verticalArrangement=Arrangement.spacedBy(6.dp)){
                        Text(code,style=MaterialTheme.typography.titleMedium)
                        Text(title,style=MaterialTheme.typography.bodyMedium,color=colors.onSurfaceVariant)
                        Text(price(p),style=MaterialTheme.typography.headlineSmall,color=colors.primary)
                        Button(modifier=Modifier.fillMaxWidth(),enabled=!busy,onClick={pending=CenterChange(PlayerAction.Order,p.getString("code"),warning+"\n"+code+" · "+price(p))}){Text(t("ثبت سفارش","Create order"))}
                    }
                }
            }
            Text(t("ثبت سفارش هزینه‌ای ندارد و به‌تنهایی اشتراک را تمدید نمی‌کند.","Creating an order does not charge you or extend access."),
                style=MaterialTheme.typography.bodySmall,color=colors.onSurfaceVariant)
            var expanded by remember {mutableStateOf(false)}
            if(orders.isNotEmpty())OutlinedButton(modifier=Modifier.fillMaxWidth(),enabled=!busy,onClick={expanded=!expanded}){
                Text(if(expanded)t("بستن فهرست سفارش‌ها","Hide orders") else t("مشاهدهٔ سفارش‌ها","View orders")+" · "+number.format(orders.size))
            }
            if(expanded)orders.forEach {o->
                HorizontalDivider()
                val state=when(o.getString("state")){
                    "pending"->t("در انتظار پرداخت","Awaiting payment")
                    "reserved"->t("درگاه رزرو شد، پرداخت نشده","Checkout reserved, unpaid")
                    "paid"->t("پرداخت شد","Paid")
                    else->t("برگشت خورد","Reversed")
                }
                val reference="\u2066#"+o.getString("id").takeLast(8)+"\u2069"
                Text(reference+" · "+dates.format(Date(o.getLong("created")*1000)),style=MaterialTheme.typography.bodySmall)
                Text("\u2066"+o.getString("plan")+"\u2069 · "+price(o))
                Text(state,color=colors.primary)
                if(o.getString("state")=="reserved"){
                    val id=o.getString("id")
                    val outcome=outcomes[id]
                    Text(when(outcome){
                        "continue"->t("آمادهٔ پرداخت","Ready to pay")
                        "failed"->t("پرداخت ناموفق","Payment failed")
                        "cancelled"->t("لغوشده","Cancelled")
                        "expired"->t("مهلت تمام شد","Expired")
                        "successful"->t("پرداخت تأیید شد","Verified")
                        else->t("در حال بررسی","Checking payment")
                    })
                    if(outcome=="continue"){
                        val label=t("ادامه در مرورگر","Continue in browser")
                        OutlinedButton(enabled=!busy,onClick={pending=CenterChange(PlayerAction.PaymentOpen,id,label+" · "+reference+" · "+price(o))}){Text(label)}
                    }
                    OutlinedButton(enabled=!busy,onClick={load(0,CenterChange(PlayerAction.PaymentStatus,id,""))}){Text(t("بررسی وضعیت پرداخت","Check payment status"))}
                }
                if(o.getString("state")=="pending"){
                    val label=t("رزرو درگاه پرداخت","Reserve checkout")
                    OutlinedButton(enabled=!busy,onClick={pending=CenterChange(PlayerAction.Checkout,o.getString("id"),label+" · "+t("انتخاب خودکار درگاه","Automatic gateway selection")+" · "+reference+" · "+price(o))}){Text(label)}
                }
            }
        }
        1->{
            val devices=rows("devices")
            val leases=rows("leases")
            if(devices.isEmpty())Text(empty)
            devices.forEach {device->
                val ref=device.getString("ref")
                HorizontalDivider()
                Text(ref.take(12))
                leases.filter{it.getString("device")==ref}.forEach {lease->
                    val label=t("پایان بازی","End play")
                    Text(dates.format(Date(lease.getLong("expires")*1000)))
                    OutlinedButton(enabled=!busy,onClick={pending=CenterChange(PlayerAction.StopPlay,lease.getString("ref"),label+" · "+ref.take(12))}){Text(label)}
                }
                val label=t("لغو دسترسی دستگاه","Revoke device")
                OutlinedButton(enabled=!busy,onClick={pending=CenterChange(PlayerAction.Revoke,ref,label+" · "+ref.take(12))}){Text(label)}
            }
            Text(t("نشست‌های ورود","Sign-in sessions"),style=MaterialTheme.typography.titleMedium)
            rows("sessions").forEach {session->
                val ref=session.getString("ref")
                Text(ref.take(10)+" · "+dates.format(Date(session.getLong("expires")*1000)))
                if(session.getBoolean("current"))Text(t("نشست فعلی","This session"))
                else{
                    val label=t("پایان نشست","End session")
                    OutlinedButton(enabled=!busy,onClick={pending=CenterChange(PlayerAction.SignOut,ref,label+" · "+ref.take(10))}){Text(label)}
                }
            }
        }
        2->{
            Text(t("نمایش یادآوری هنگام باز کردن بخش‌های حساب","Show unread reminders when you open account sections"))
            val on=view.getBoolean("alerts")
            val label=if(on)t("غیرفعال‌سازی هشدارهای حساب","Disable account alerts") else t("اجازهٔ هشدارهای حساب","Allow account alerts")
            OutlinedButton(enabled=!busy,onClick={pending=CenterChange(PlayerAction.Alerts,if(on)"off" else "on",label)}){Text(label)}
            Text(if(allowed)t("اعلان‌های برنامه مجازند.","App notifications allowed.") else t("اعلان‌های برنامه غیرفعال‌اند.","App notifications disabled."))
            if(!allowed && Build.VERSION.SDK_INT>=33){
                TextButton(enabled=!busy,onClick={permission.launch(android.Manifest.permission.POST_NOTIFICATIONS)}){Text(t("درخواست مجوز اندروید","Request Android permission"))}
            }
            val notices=rows("notices")
            if(notices.isEmpty())Text(empty)
            notices.forEach {n->
                HorizontalDivider()
                Text(n.getString(if(fa)"fa" else "en"))
                if(n.getBoolean("seen"))Text(t("خوانده‌شده","Read"))
                else TextButton(enabled=!busy,onClick={load(page,CenterChange(PlayerAction.ReadNotice,n.getLong("id").toString(),""))}){Text(t("خواندم","Mark as read"))}
            }
        }
    }
}

@Composable
private fun TrialControls(fa:Boolean,api:PlayerApi,busy:Boolean,submit:(suspend ()->Unit)->Unit){
    val context=LocalContext.current
    fun t(f:String,e:String)=if(fa)f else e
    var status by remember(api){mutableStateOf<Pair<String,Long>?>(null)}
    var confirming by remember(api){mutableStateOf(false)}
    fun request(action:PlayerAction){
        val consent=confirming
        confirming=false
        status=null
        submit{status=withContext(Dispatchers.IO){api.trial(context,action,consent)}}
    }
    TextButton(enabled=!busy,onClick={request(PlayerAction.TrialStatus)}){
        Text(t("بررسی دورهٔ آزمایشی","Check trial status"))
    }
    val (state,end)=status?:return
    val label=when(state){
        "available"->t("شرایط هنگام درخواست بررسی می‌شود.","Eligibility is checked on request.")
        "active","granted"->t("دورهٔ آزمایشی فعال","Active trial")
        "review"->t("در انتظار بررسی دستی","Pending manual review")
        "declined"->t("درخواست رد شد. با پشتیبانی تماس بگیرید.","Request declined. Contact support.")
        "queued"->t("اشتراک پس از پایان دوره شروع می‌شود.","Your paid plan starts when the trial ends.")
        "converted"->t("اشتراک فعال شد.","Paid plan activated.")
        "expired"->t("دوره پایان یافت.","Trial ended.")
        "limit"->t("ظرفیت تکمیل است.","Trial capacity reached.")
        else->t("دورهٔ آزمایشی در دسترس نیست.","Trial unavailable.")
    }
    Text(label)
    if(end>0)Text(DateFormat.getDateTimeInstance(DateFormat.MEDIUM,DateFormat.SHORT,
        Locale(if(fa)"fa" else "en")).format(Date(end*1000)))
    if(state!="available" && state!="queued")return
    val convert=state=="queued"
    if(confirming){
        Text(if(convert)t("زمان باقی‌ماندهٔ دوره از دست می‌رود. مدت کامل اشتراک از امروز شروع می‌شود.",
            "You lose remaining trial time. Your full paid term starts today.")
        else t("برای بررسی دستگاه مشترک، نشانه‌های مستعار شناسهٔ تصادفی نصب و کلید ثبت‌شده مقایسه می‌شوند.",
            "Pseudonymous signals from a random installation ID and registered key are compared for shared device review."))
        TextButton(enabled=!busy,onClick={confirming=false}){Text(t("انصراف","Cancel"))}
        Button(enabled=!busy,onClick={request(if(convert)PlayerAction.TrialConvert else PlayerAction.TrialClaim)}){
            Text(if(convert)t("پایان دوره و شروع اشتراک","End trial and activate paid plan") else t("موافقم، دوره شروع شود","Agree and start trial"))
        }
    }else OutlinedButton(enabled=!busy,onClick={confirming=true}){
        Text(if(convert)t("شروع فوری اشتراک","Start paid plan now")else t("درخواست دوره","Request trial"))
    }
}
