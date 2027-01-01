package net.routerx.mobile

import android.content.Context
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.style.TextDirection
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.unit.dp
import androidx.compose.ui.window.DialogProperties
import androidx.compose.ui.window.SecureFlagPolicy
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

internal class PlayerSession(val api:PlayerApi?){
    constructor(context:Context):this(AccountBootstrap.open(context.applicationContext))
    var name by mutableStateOf("")
    var busy by mutableStateOf(false)
}

@Composable
internal fun PlayerPanel(fa:Boolean,player:PlayerSession,support:Boolean){
    fun t(p:String,e:String)=if(fa)p else e
    var open by remember { mutableStateOf(false) }
    val title=if(support)t("درخواست‌های من","My tickets") else t("حساب بازیکن","Player account")
    OutlinedButton(onClick={open=true}) { Text(title) }
    val approval=if(!support)LocalPhoneApproval.current ?: rememberPhoneApproval(player) else null
    if(!open)return
    val scope=rememberCoroutineScope()
    var action by remember { mutableStateOf(PlayerAction.Login) }
    var name by remember { mutableStateOf("") }
    var password by remember { mutableStateOf("") }
    var recovery by remember { mutableStateOf("") }
    var code by remember { mutableStateOf("") }
    var message by remember { mutableStateOf("") }
    var usage by remember { mutableStateOf<UsageHistory?>(null) }
    var overview by remember { mutableStateOf<Overview?>(null) }
    var notices by remember { mutableStateOf<List<Notice>?>(null) }
    var tickets by remember { mutableStateOf<List<Conversation>?>(null) }
    var target by remember { mutableStateOf<Long?>(null) }
    var draft by remember { mutableStateOf("") }
    var draftVersion by remember { mutableLongStateOf(0L) }
    fun reset(){
        draftVersion=0L
        player.name=""
        notices=null
        overview=null
        tickets=null
        target=null
        draft=""
        password=""
        recovery=""
    }
    fun submit(work:suspend ()->Unit){
        if(player.busy)return
        usage=null
        player.busy=true
        message=""
        // Test and preview compositions may supply a non-UI dispatcher.
        // Resume on the owning looper after each blocking API operation.
        scope.launch(Dispatchers.Main.immediate) {
            try { work() }
            catch(e:CancellationException){throw e}
            catch(e:AccountConflict){message=t("درخواست رد شد. پیش از تلاش دوباره، اطلاعات حساب را تازه کنید.","Request declined. Refresh your account before trying again.")}
            catch(e:PlayerDenied){reset();message=t("درخواست پذیرفته نشد. دوباره وارد شوید.","Request denied. Sign in again.")}
            catch(e:HostChanged){reset();message=t("نشانی سرویس تغییر کرد. برنامه را دوباره باز کنید.","Service changed. Reopen the app.")}
            catch(e:IllegalArgumentException){message=t("اطلاعات واردشده را بررسی کنید.","Check your entries.")}
            catch(e:Exception){message=t("پاسخ قطعی دریافت نشد. پیش از تلاش دوباره وضعیت را بررسی کنید.","No confirmation. Check the result before retrying.")}
            finally{player.busy=false}
        }
    }
    val busy=player.busy
    val api=player.api
    AlertDialog(
        properties=DialogProperties(securePolicy=SecureFlagPolicy.SecureOn),
        onDismissRequest={if(!busy && code.isEmpty())open=false},
        title={Text(title)},
        confirmButton={TextButton(enabled=!busy,onClick={open=false}){
            Text(if(code.isEmpty())t("بستن","Close") else t("کد را ذخیره کردم","I saved the code"))
        }},
        text={
            Column(Modifier.fillMaxWidth().verticalScroll(rememberScrollState()),
                verticalArrangement=Arrangement.spacedBy(10.dp)){
                if(api==null){
                    Text(t("نشانی سرویس حساب برای این گوشی تنظیم نشده است. از مدیر سرویس بخواهید آن را تنظیم کند.",
                        "No account host is configured. Ask your service administrator to set it for this phone."))
                }else{
                    Text(api.host,style=MaterialTheme.typography.labelLarge.copy(textDirection=TextDirection.Ltr))
                    when {
                        code.isNotEmpty()->{
                            Text(t("کد بازیابی را در جای امنی نگه دارید. پس از بستن این صفحه دیگر نمایش داده نمی‌شود.",
                                "Store this recovery code privately. It disappears when you close this screen."))
                            Text(code,style=MaterialTheme.typography.bodyMedium.copy(textDirection=TextDirection.Ltr))
                        }
                        player.name.isEmpty()->{
                            var referral by remember(action){mutableStateOf("")}
                            if(action==PlayerAction.Register)OutlinedTextField(referral,{referral=it.take(23)},
                                enabled=!busy,singleLine=true,label={Text(t("کد معرفی (اختیاری)","Referral code (optional)"))})
                            val login=t("ورود","Sign in")
                            val register=t("ساخت حساب","Create account")
                            val recover=t("بازیابی حساب","Recover account")
                            val actions=mapOf(PlayerAction.Login to login,PlayerAction.Register to register,PlayerAction.Recover to recover)
                            OutlinedTextField(name,{name=it.take(32)},enabled=!busy,singleLine=true,
                                label={Text(t("نام کاربری","Username"))})
                            OutlinedTextField(password,{password=it.take(256)},enabled=!busy,singleLine=true,
                                keyboardOptions=KeyboardOptions(keyboardType=KeyboardType.Password),
                                visualTransformation=PasswordVisualTransformation(),
                                label={Text(if(action==PlayerAction.Recover)t("رمز تازه","New password") else t("رمز عبور","Password"))})
                            if(action==PlayerAction.Recover)OutlinedTextField(recovery,{recovery=it.take(64)},
                                enabled=!busy,singleLine=true,visualTransformation=PasswordVisualTransformation(),
                                keyboardOptions=KeyboardOptions(keyboardType=KeyboardType.Password),
                                label={Text(t("کد بازیابی","Recovery code"))})
                            Button(enabled=!busy && name.length>=3 && password.toByteArray().size in 12..256,
                                onClick={
                                    val sponsor=referral.trim()
                                    val pass=password
                                    val key=recovery
                                    password="";recovery=""
                                    submit {
                                        val result=withContext(Dispatchers.IO){api.authenticate(action,name,pass,key,sponsor)}
                                        if(action==PlayerAction.Login)player.name=result else code=result
                                    }
                                }){Text(actions.getValue(action))}
                            actions.forEach { (key,label)->
                                if(key!=action)TextButton(enabled=!busy,onClick={action=key;password="";recovery="";message=""}){Text(label)}
                            }
                        }
                        else->{
                            Text(player.name,style=MaterialTheme.typography.titleMedium)
                            if(approval!=null)PhoneControls(fa,approval,busy,::submit)
                            if(support){
                                OutlinedButton(enabled=!busy,onClick={submit{
                                    tickets=null
                                    val refreshed=withContext(Dispatchers.IO){api.messages()}
                                    tickets=refreshed
                                    if(draft.isBlank() && refreshed.none { it.id==target && !it.closed })target=null
                                }}){Text(t("دریافت پاسخ‌ها","Refresh replies"))}
                                if(tickets?.isEmpty()==true)Text(t("درخواستی ندارید.","No tickets yet."))
                                tickets?.forEach { ticket->
                                    HorizontalDivider()
                                    Text(ticket.question)
                                    if(ticket.reply.isNotEmpty())Text(ticket.reply,color=MaterialTheme.colorScheme.primary)
                                    ticket.thread.forEach { (staff,body)->
                                        Text(body,color=if(staff)MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.onSurface)
                                    }
                                    Text(if(ticket.closed)t("بسته شده","Closed") else t("باز","Open"),
                                        style=MaterialTheme.typography.labelMedium)
                                    if(!ticket.closed)TextButton(enabled=!busy,onClick={target=ticket.id}){
                                        Text(t("پیگیری","Follow up")+" #"+ticket.id)
                                    }
                                }
                                if(target!=null)TextButton(enabled=!busy,onClick={target=null}){Text(t("درخواست تازه","New ticket"))}
                                OutlinedTextField(draft,{draft=it.take(3000)},enabled=!busy,minLines=2,maxLines=5,
                                    label={Text(target?.let{"#$it"}?:t("پیام پشتیبانی","Support message"))})
                                Text(t("فقط متن پیام فرستاده می‌شود. رمز یا کلید خصوصی نفرستید.",
                                    "Only your message is sent. Leave out passwords and private keys."))
                                val canSend=target==null || tickets?.any { it.id==target && !it.closed }==true
                                if(!canSend)Text(t("پیش از پیگیری، وضعیت درخواست را بررسی کنید.",
                                    "Refresh and check that this ticket is still open."))
                                OutlinedButton(enabled=!busy,onClick={submit{
                                    val saved=withContext(Dispatchers.IO){api.loadDraft()}
                                    draftVersion=saved.third
                                    if(saved.third==0L)message=t("پیش‌نویس ذخیره‌شده‌ای ندارید.","No saved draft.")
                                    else {
                                        target=saved.first.takeIf{it>0}
                                        draft=saved.second
                                        message=t("پیش‌نویس بازیابی شد. پیش از ارسال، متن را بررسی کنید.","Draft restored. Review before sending.")
                                    }
                                }}){Text(t("بازیابی پیش‌نویس","Restore saved draft"))}
                                OutlinedButton(enabled=!busy&&canSend&&draft.isNotBlank()&&draft.trim().toByteArray().size<=3000,onClick={submit{
                                    val body=draft
                                    val id=target
                                    val previous=draftVersion
                                    draftVersion=withContext(Dispatchers.IO){api.saveDraft(id,body,previous)}
                                    message=t("پیش‌نویس در حساب ذخیره شد.","Draft saved in your account.")
                                }}){Text(if(draftVersion==0L)t("ذخیرهٔ پیش‌نویس در حساب","Save draft in account") else t("جایگزینی پیش‌نویس حساب","Replace draft in account"))}
                                if(draftVersion>0)TextButton(enabled=!busy,onClick={submit{
                                    val previous=draftVersion
                                    withContext(Dispatchers.IO){api.discardDraft(previous)}
                                    draftVersion=0L
                                    message=t("پیش‌نویس ذخیره‌شده حذف شد.","Saved draft deleted.")
                                }}){Text(t("حذف پیش‌نویس ذخیره‌شده","Delete saved draft"))}
                                Button(enabled=!busy&&canSend&&draft.isNotBlank()&&draft.trim().toByteArray().size<=3000,onClick={submit{
                                    val body=draft
                                    val id=target
                                    withContext(Dispatchers.IO){api.submit(body,id)}
                                    draft="";target=null;tickets=null
                                    message=t("پیام فرستاده شد.","Message sent.")
                                }}){Text(t("ارسال","Send"))}
                            }else{
                                Button(enabled=!busy,onClick={submit{
                                    overview=null
                                    overview=withContext(Dispatchers.IO){api.summary()}
                                }}){Text(t("بررسی اشتراک","Check subscription"))}
                                OutlinedButton(enabled=!busy,onClick={submit{
                                    overview=null
                                    usage=withContext(Dispatchers.IO){api.history()}
                                }}){Text(t("مصرف بازی‌ها","Game usage"))}
                                usage?.let { report->
                                    if(report.enabled){
                                        Text(t("حجم دادهٔ رله به بایت، بر پایهٔ تاریخ دریافت گزارش به وقت جهانی. ترافیک مستقیم و گزارش‌های نرسیده محاسبه نمی‌شوند.",
                                            "Relay payload in bytes by UTC report date. Direct traffic and missing reports are excluded."))
                                        if(report.games.isEmpty())Text(t("هنوز گزارشی از رله نرسیده است.","No relay reports yet."))
                                        val format=java.text.NumberFormat.getIntegerInstance(java.util.Locale(if(fa)"fa" else "en"))
                                        report.games.forEach { row->
                                            Text("\u2066"+row.game+"\u2069",style=MaterialTheme.typography.titleSmall)
                                            Text(t("۷ روز","7 days")+" · "+format.format(row.week))
                                            Text(t("۳۰ روز","30 days")+" · "+format.format(row.month))
                                        }
                                        if(report.more)Text(t("۲۰ بازی پرمصرف نمایش داده می‌شود.","Showing the 20 games with the most traffic."))
                                    }else{
                                        Text(t("شناسهٔ بازی و حجم دادهٔ رله برای نشست‌های جدید این حساب ذخیره شود؟ مصرف ۳۰ روز اخیر بر پایهٔ زمان جهانی نمایش داده می‌شود. هر زمان می‌توانید ثبت را متوقف و سابقه را پاک کنید.",
                                            "Save game IDs and relay payload totals for new sessions on this account? View the last 30 UTC days. You can stop and erase this history at any time."))
                                    }
                                    OutlinedButton(enabled=!busy,onClick={submit{
                                        usage=withContext(Dispatchers.IO){api.history(!report.enabled)}
                                    }}){Text(if(report.enabled)t("توقف ثبت و پاک کردن سابقهٔ مصرف","Stop and erase usage history")
                                        else t("فعال‌سازی سابقهٔ مصرف","Enable usage history"))}
                                }
                                overview?.let { data->
                                    Text(if(data.active)t("اشتراک فعال","Subscription active") else t("اشتراک غیرفعال","Subscription inactive"))
                                    val locale=java.util.Locale.forLanguageTag(if(fa)"fa" else "en")
                                    val numbers=java.text.NumberFormat.getIntegerInstance(locale)
                                    if(data.active)Text(t("اعتبار تا ","Valid until ")+java.text.DateFormat.getDateInstance(
                                        java.text.DateFormat.MEDIUM,locale).format(java.util.Date(data.until*1000)))
                                    Text(t("جایگاه‌های در حال استفاده ","Seats in use ")+numbers.format(data.leases)+" / "+numbers.format(data.seats))
                                    Text(t("دستگاه‌ها ","Devices ")+numbers.format(data.devices))
                                    Text(t("درخواست‌های باز ","Open tickets ")+numbers.format(data.open))
                                    data.pending?.let { Text(t("سفارش‌های در انتظار پرداخت ","Orders awaiting payment ")+numbers.format(it)) }
                                    data.lastToman?.let { amount->
                                        val state=when(data.lastPayment){
                                            "paid"->t("پرداخت شد","Paid")
                                            "reversed"->t("برگشت خورد","Reversed")
                                            else->t("در انتظار پرداخت","Awaiting payment")
                                        }
                                        Text(t("آخرین سفارش","Latest order")+" · "+numbers.format(amount)+t(" تومان"," toman")+" · "+state)
                                    }
                                    data.undelivered?.let { Text(t("اعلان‌های تحویل‌نشده ","Undelivered notices ")+numbers.format(it)) }
                                }
                                OutlinedButton(enabled=!busy && notices.isNullOrEmpty(),onClick={submit{
                                    overview=null
                                    notices=null
                                    notices=withContext(Dispatchers.IO){api.inbox()}
                                }}){Text(t("دریافت اعلان‌ها","Check notifications"))}
                                if(notices?.isEmpty()==true)Text(t("اعلان آمادهٔ تحویل ندارید.","No notifications ready for delivery."))
                                notices?.forEach { notice->
                                    Text(t(notice.persian,notice.english))
                                    TextButton(enabled=!busy,onClick={submit{
                                        overview=null
                                        withContext(Dispatchers.IO){api.acknowledge(notice.id)}
                                        notices=notices?.filterNot { it.id==notice.id }
                                    }}){Text(t("خواندم","Mark as read"))}
                                }
                            }
                            if(!support)AccountCenter(fa,api,busy,::submit)
                            TextButton(enabled=!busy,onClick={submit{
                                reset()
                                try { withContext(Dispatchers.IO){api.logout()} }
                                catch(e:Exception){message=t("از این گوشی خارج شدید. خروج از سرور تأیید نشد.",
                                    "Signed out on this phone. Server sign-out was not confirmed.")}
                            }}){Text(t("خروج از حساب","Sign out"))}
                        }
                    }
                    if(busy)LinearProgressIndicator(Modifier.fillMaxWidth())
                    if(message.isNotEmpty())Text(message,Modifier.semantics { liveRegion=LiveRegionMode.Polite })
                }
            }
        }
    )
}
