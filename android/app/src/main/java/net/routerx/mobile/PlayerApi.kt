package net.routerx.mobile

import android.content.Context
import android.content.RestrictionsManager
import java.net.CookieHandler
import java.net.Proxy
import java.net.URL
import javax.net.ssl.HttpsURLConnection
import org.json.JSONObject

internal fun accountHost(input: String?): String? = input?.takeIf { name ->
    name.length in 4..253 && '.' in name && name.last().isLetter() &&
        name.split('.').all { part ->
            part.length in 1..63 && part.first()!='-' && part.last()!='-' &&
                part.all { it in 'a'..'z' || it in '0'..'9' || it=='-' }
        }
}

internal fun managedAccountHost(context: Context): String? =
    accountHost(context.getSystemService(RestrictionsManager::class.java)
        ?.applicationRestrictions?.getString("routerx_account_host"))

private val secret = Regex("[0-9a-f]{64}")
internal fun sessionCookie(value: String): String {
    val parts=value.split(';').map(String::trim)
    val token=parts.first().substringAfter("__Host-rx=", "")
    require(parts.first()=="__Host-rx=$token" && secret.matches(token))
    val attributes=parts.drop(1).map { it.lowercase() }
    require(attributes.size==5 && attributes.toSet()==setOf(
        "path=/","secure","httponly","max-age=28800","samesite=strict"))
    return token
}

internal enum class PlayerAction(val path:String) {
    PhoneChallenge("phone-challenge"), PhoneProve("phone-prove"), PhoneSetup("phone-install"), PhoneStatus("phone-status"),
    Login("login"), Register("register"), Recover("recover"), Identity("me"),
    History("player-history"), EnableHistory("history-enable"), EraseHistory("history-erase"),
    Summary("player-summary"), Ticket("ticket"), FollowUp("follow-up"),
    LoadDraft("player-draft"), SaveDraft("player-save"), DiscardDraft("player-discard"),
    Center("player-center"), ReadNotice("player-read"), Alerts("player-alerts"), Revoke("player-revoke"),
    SignOut("player-signout"), StopPlay("player-stop"), Order("order"), Checkout("checkout"),
    TrialStatus("trial-status"),TrialClaim("trial-android"),TrialConvert("trial-activate-paid"),
    PaymentStatus("checkout-status"), PaymentTicket("checkout-ticket"), PaymentOpen("checkout-open"),
    Inbox("inbox"), Ack("ack"), Messages("dashboard"), Logout("logout")
}

internal class PlayerDenied: Exception()
internal class AccountConflict: Exception()
internal class HostChanged: Exception()
internal class PlayerReply(val body:String, val cookie:String?=null)
internal class Overview(val active:Boolean,val until:Long,val seats:Int,val devices:Int,val leases:Int,val open:Int,
    val pending:Int?,val undelivered:Int?,val lastPayment:String?,val lastToman:Long?)
internal class GameUsage(val game:String,val week:java.math.BigInteger,val month:java.math.BigInteger)
internal class UsageHistory(val enabled:Boolean,val more:Boolean,val games:List<GameUsage>)
internal class Notice(val id:Long,val english:String,val persian:String)
internal class Conversation(val id:Long,val question:String,val reply:String,val closed:Boolean,val thread:List<Pair<Boolean,String>>)

// One instance per foreground Frame. No cookies in saved state, preferences,
// intents or logs. A phone enrollment certificate is not a player login.
internal class PlayerApi(
    val host:String,
    private val current:()->String?,
    private val send:(String,PlayerAction,JSONObject,String?)->PlayerReply = ::playerPost
) {
    @Volatile private var token:String?=null
    private fun checkHost(){
        if(accountHost(host)==null || host!=current()){token=null;throw HostChanged()}
    }
    private fun call(action:PlayerAction, data:JSONObject=JSONObject()):PlayerReply {
        checkHost()
        val guest=action in listOf(PlayerAction.Login,PlayerAction.Register,PlayerAction.Recover)
        val session=if(guest)null else token ?: throw PlayerDenied()
        if(action==PlayerAction.Logout)token=null
        val reply=try { send(host,action,data,session) }
        catch(e:PlayerDenied){
            if(session!=null && action!=PlayerAction.Logout && session!=token)throw AccountConflict()
            // A stale target and an expired cookie both return 403. Probe identity
            // once on the same managed host, never replay the rejected action.
            if(session!=null && action in setOf(PlayerAction.SaveDraft,PlayerAction.DiscardDraft,
                    PlayerAction.Revoke,PlayerAction.StopPlay,PlayerAction.SignOut,PlayerAction.Alerts,
                    PlayerAction.ReadNotice,PlayerAction.Order,PlayerAction.Checkout,PlayerAction.FollowUp,
                    PlayerAction.TrialClaim,PlayerAction.TrialConvert,
                    PlayerAction.PaymentStatus,PlayerAction.PaymentTicket,PlayerAction.PaymentOpen,
                    PlayerAction.PhoneProve,PlayerAction.PhoneSetup,PlayerAction.PhoneStatus)){
                checkHost()
                val identity=try {send(host,PlayerAction.Identity,JSONObject(),session)}
                    catch(expired:PlayerDenied){if(token==session)token=null;throw expired}
                checkHost()
                if(JSONObject(identity.body).optString("Role")=="player")throw AccountConflict()
            }
            token=null
            throw e
        }
        checkHost()
        if(session!=null && action!=PlayerAction.Logout && session!=token)throw AccountConflict()
        return reply
    }
    fun authenticate(action:PlayerAction,name:String,password:String,recovery:String):String {
        require(action in listOf(PlayerAction.Login,PlayerAction.Register,PlayerAction.Recover))
        require(name.matches(Regex("[a-z0-9][a-z0-9_-]{2,31}")) && password.toByteArray().size in 12..256)
        require(if(action==PlayerAction.Recover) secret.matches(recovery) else recovery.isEmpty())
        token=null
        val result=call(action,JSONObject().put("Name",name).put("Password",password).put("Recovery",recovery))
        if(action!=PlayerAction.Login)return JSONObject(result.body).getString("recovery").also { require(secret.matches(it)) }
        token=sessionCookie(requireNotNull(result.cookie))
        try {
            val identity=JSONObject(call(PlayerAction.Identity).body)
            if(identity.getString("Role")!="player" || identity.getString("Name")!=name)throw PlayerDenied()
            return name
        } catch(e:Exception) {
            if(token!=null)runCatching { logout() }
            token=null
            throw e
        }
    }
    fun history(enable:Boolean?=null):UsageHistory {
        val action=when(enable){
            null->PlayerAction.History
            true->PlayerAction.EnableHistory
            false->PlayerAction.EraseHistory
        }
        val input=JSONObject()
        if(enable!=null)input.put("Consent",true)
        val result=JSONObject(call(action,input).body)
        val enabled=result.get("enabled") as Boolean
        val more=result.get("more") as Boolean
        val rows=result.getJSONArray("games")
        require((enable==null || enabled==enable) && rows.length()<=20 &&
            (enabled || rows.length()==0) && (!more || rows.length()==20))
        val seen=mutableSetOf<String>()
        val games=List(rows.length()){ i->
            val row=rows.getJSONObject(i)
            val game=row.get("game") as String
            require(game.matches(Regex("[a-z0-9][a-z0-9._-]{0,62}")) && seen.add(game))
            fun bytes(key:String):java.math.BigInteger {
                val n=row.get(key) as String
                require(n.matches(Regex("0|[1-9][0-9]{0,39}")))
                return n.toBigInteger()
            }
            val week=bytes("week")
            val month=bytes("month")
            require(month.signum()>0 && week<=month)
            GameUsage(game,week,month)
        }
        return UsageHistory(enabled,more,games)
    }
    fun summary():Overview {
        val o=JSONObject(call(PlayerAction.Summary).body)
        fun count(key:String):Int? {
            if(!o.has(key))return null
            val n=o.get(key)
            require(n is Int && n>=0)
            return n
        }
        val state=if(o.has("lastPayment"))o.getString("lastPayment") else null
        val amount=if(o.has("lastToman"))o.getString("lastToman").toLong() else null
        require((state==null && amount==null) ||
            (state in listOf("paid","pending","reversed") && amount!=null && amount>0))
        return Overview(o.getBoolean("active"),o.getLong("until"),o.getInt("seats"),
            o.getInt("devices"),o.getInt("leases"),o.getInt("open"),count("pending"),count("undelivered"),state,amount).also {
            require(it.seats in 1..10 && it.until in 0L..253402300799L &&
                minOf(it.devices,it.leases,it.open)>=0)
        }
    }
    fun submit(message:String,target:Long?){
        val text=message.trim()
        require(text.isNotEmpty() && text.toByteArray().size<=3000 && '\u0000' !in text)
        val data=JSONObject().put("Text",text)
        if(target!=null){ require(target>0); data.put("Target",target) }
        val action=if(target==null)PlayerAction.Ticket else PlayerAction.FollowUp
        check(call(action,data).body.trim()=="true")
    }
    fun messages():List<Conversation>{
        val response=JSONObject(call(PlayerAction.Messages).body)
        val tickets=response.getJSONArray("tickets")
        val messages=response.getJSONArray("messages")
        require(tickets.length()<=50 && messages.length()<=100)
        return List(tickets.length()) { i ->
            val t=tickets.getJSONObject(i)
            val id=t.getLong("id")
            val thread=(messages.length()-1 downTo 0).mapNotNull { j ->
                val m=messages.getJSONObject(j)
                if(m.getLong("ticket")==id)m.getBoolean("staff") to m.getString("message") else null
            }
            Conversation(id,t.getString("question"),if(t.isNull("reply"))"" else t.getString("reply"),
                !t.isNull("resolved"),thread)
        }
    }
    fun loadDraft():Triple<Long,String,Long>{
        val draft=JSONObject(call(PlayerAction.LoadDraft).body)
        if(draft.length()==0)return Triple(0,"",0)
        val target=draft.getLong("target")
        val version=draft.getLong("version")
        val body=draft.getString("text")
        require(target>=0 && version>0 && body.toByteArray().size in 1..3000)
        return Triple(target,body,version)
    }
    fun saveDraft(target:Long?,text:String,version:Long):Long {
        val body=text.trim()
        require(body.toByteArray().size in 1..3000 && version>=0)
        val payload=JSONObject().put("Target",target?:0L).put("Text",body).put("Version",version).put("Consent",true)
        return call(PlayerAction.SaveDraft,payload).body.trim().toLong().also{require(it>0)}
    }
    fun discardDraft(version:Long){
        require(version>0)
        check(call(PlayerAction.DiscardDraft,JSONObject().put("Version",version).put("Consent",true)).body.trim()=="true")
    }
    fun center():JSONObject {
        val view=JSONObject(call(PlayerAction.Center).body)
        require(view.getInt("seats") in 1..10 && view.getLong("until") in 0..253402300799L)
        require(view.get("active") is Boolean && view.get("alerts") is Boolean)
        for((name,limit) in mapOf("devices" to 5,"sessions" to 50,"leases" to 10,"orders" to 20,"plans" to 50,"notices" to 50)){
            val rows=view.getJSONArray(name)
            require(rows.length()<=limit)
            repeat(rows.length()){ index->
                val row=rows.getJSONObject(index)
                when(name){
                    "devices","sessions","leases" -> {
                        require(secret.matches(row.getString("ref")))
                        if(name=="sessions")require(row.get("current") is Boolean)
                        if(name=="leases")require(secret.matches(row.getString("device")))
                        if(name!="devices")require(row.getLong("expires") in 1..253402300799L)
                    }
                    "plans","orders" -> {
                        require(row.getString("toman").toLong() in 1..1000000000L)
                        if(name=="plans"){
                            require(row.getString("code").length in 1..128)
                            require(row.getInt("days") in 1..366 && row.getInt("months") in 0..12 && row.getInt("seats") in 1..10)
                        }else{
                            require(secret.matches(row.getString("id")) && row.getString("plan").isNotBlank())
                            require(row.getLong("created") in 1..253402300799L)
                            require(row.getString("state") in listOf("pending","paid","reserved","reversed"))
                        }
                    }
                    "notices" -> require(row.getLong("id")>0 && row.get("seen") is Boolean &&
                        listOf("fa","en").all {row.getString(it).toByteArray().size in 1..512})
                }
            }
        }
        return view
    }

    fun changeCenter(action:PlayerAction,value:String,consent:Boolean){
        val data=JSONObject()
        when(action){
            PlayerAction.ReadNotice->data.put("Target",value.toLong().also{require(it>0)})
            PlayerAction.Alerts->{
                require(value=="off" || (consent && value=="on"))
                data.put("Scope",value).put("Consent",consent)
            }
            PlayerAction.Revoke,PlayerAction.SignOut,PlayerAction.StopPlay->{
                require(consent && secret.matches(value))
                data.put("Reservation",value).put("Consent",true)
            }
            PlayerAction.Order->{
                require(consent && value.length in 1..128)
                data.put("Plan",value).put("RequestKey",java.util.UUID.randomUUID().toString())
            }
            PlayerAction.Checkout->{require(consent && secret.matches(value));data.put("Order",value).put("Platform","android")}
            else->error("unsupported account action")
        }
        val body=call(action,data).body.trim()
        when(action){
            PlayerAction.Order->JSONObject(body).also{require(secret.matches(it.getString("order")) && it.getLong("toman")>0)}
            PlayerAction.Checkout->require(org.json.JSONTokener(body).nextValue().let{it is String && it.isNotBlank()})
            else->check(body=="true")
        }
    }
    private fun payment(order:String):JSONObject{
        require(secret.matches(order))
        return JSONObject(call(PlayerAction.PaymentStatus,JSONObject().put("Order",order)).body)
    }
    fun paymentState(order:String)=payment(order).getString("State")
    fun paymentLink(order:String,consent:Boolean):String{
        require(consent)
        val session=token?:throw PlayerDenied()
        val view=payment(order)
        check(view.getString("State")=="continue")
        val attempt=view.getString("Continuation")
        require(java.util.UUID.fromString(attempt).toString()==attempt)
        val body=JSONObject().put("Order",order).put("RequestKey",attempt)
        val code=JSONObject(call(PlayerAction.PaymentTicket,body).body).getString("Code")
        require(secret.matches(code) && token==session)
        val link=JSONObject(call(PlayerAction.PaymentOpen,body.put("Code",code)).body).getString("URL")
        require(token==session && validPaymentLink(link))
        return link
    }
    fun inbox():List<Notice> {
        val batch=org.json.JSONArray(call(PlayerAction.Inbox).body)
        require(batch.length()<=20)
        val seen=mutableSetOf<Long>()
        return List(batch.length()){ i ->
            val item=batch.getJSONObject(i)
            val raw=item.get("ID")
            require(raw is Int || raw is Long)
            val id=(raw as Number).toLong()
            require(id>0 && seen.add(id))
            fun text(key:String)=(item.get(key) as String).also { require(it.isNotBlank() && it.toByteArray().size<=512) }
            Notice(id,text("English"),text("Persian"))
        }
    }
    fun acknowledge(id:Long){
        require(id>0)
        val reply=call(PlayerAction.Ack,JSONObject().put("Target",id))
        check(java.time.Instant.parse(org.json.JSONTokener(reply.body).nextValue() as String).epochSecond>0)
    }
    fun trial(context:Context,action:PlayerAction,confirmed:Boolean):Pair<String,Long>{
        require(action==PlayerAction.TrialStatus || confirmed)
        val reply=when(action){
            PlayerAction.TrialStatus->call(action)
            PlayerAction.TrialConvert->{
                require(call(action,JSONObject().put("Consent",true)).body.trim()=="true")
                call(PlayerAction.TrialStatus)
            }
            PlayerAction.TrialClaim->{
                val prefs=context.getSharedPreferences("trial",Context.MODE_PRIVATE)
                val installation=prefs.getString("installation",null)?:ByteArray(32).also {
                    java.security.SecureRandom().nextBytes(it)
                }.joinToString(""){"%02x".format(java.util.Locale.ROOT,it.toInt() and 255)}.also {
                    check(prefs.edit().putString("installation",it).commit())
                }
                val data=phoneData(context)
                val nonce=JSONObject(call(PlayerAction.PhoneChallenge,data).body).getString("challenge")
                val proof=DeviceKey.proveTrial(nonce,installation)
                call(action,data.put("Consent",true).put("RequestKey",installation).put("Challenge",nonce)
                    .put("Signature",android.util.Base64.encodeToString(proof,android.util.Base64.NO_WRAP)))
            }
            else->error("trial action")
        }
        val result=JSONObject(reply.body)
        val state=result.getString("State")
        val until=result.getLong("Until")
        require(state in setOf("active","available","unavailable","expired","converted","queued","review","declined",
            "limit","granted","ineligible") && until in 0..253402300799L)
        return state to until
    }

    private fun phoneData(context:Context,ref:String?=null):JSONObject {
        val key=android.util.Base64.encodeToString(DeviceKey.prepare(context),android.util.Base64.NO_WRAP)
        return JSONObject().put("Device",key).also { if(ref!=null)it.put("Pair",ref) }
    }
    private fun provePhone(context:Context,ref:String?):JSONObject {
        val data=phoneData(context,ref)
        val nonce=JSONObject(call(PlayerAction.PhoneChallenge,data).body).getString("challenge")
        val signature=DeviceKey.proveManagedEnrollment(nonce,ref)
        return data.put("Challenge",nonce).put("Signature",android.util.Base64.encodeToString(signature,android.util.Base64.NO_WRAP))
    }
    fun managedSetup(context:Context,ref:String):Pair<ByteArray,String>{
        val response=JSONObject(call(PlayerAction.PhoneSetup,provePhone(context,ref)).body)
        return android.util.Base64.decode(response.getString("File"),android.util.Base64.NO_WRAP) to response.getString("Code")
    }
    fun managedStatus(context:Context,ref:String):String {
        val result=call(PlayerAction.PhoneStatus,phoneData(context,ref))
        return (org.json.JSONTokener(result.body).nextValue() as String).also {
            require(it in setOf("pending","approved","expired","revoked","rejected"))
        }
    }
    fun requestManagedPhone(context:Context):String {
        val result=call(PlayerAction.PhoneProve,provePhone(context,null))
        return java.util.UUID.fromString(org.json.JSONTokener(result.body).nextValue() as String).toString()
    }
    fun logout(){check(call(PlayerAction.Logout).body.trim()=="true")}
}

private fun playerPost(host:String,action:PlayerAction,data:JSONObject,session:String?):PlayerReply{
    val c=URL("https://$host/v1/${action.path}").openConnection(Proxy.NO_PROXY) as HttpsURLConnection
    return playerExchange(c,action,data,session)
}

internal fun playerExchange(c:HttpsURLConnection,action:PlayerAction,data:JSONObject,session:String?):PlayerReply{
    // Reject ambient cookie handling and redirects. A failed write is never replayed by the UI.
    check(CookieHandler.getDefault()==null)
    val bytes=data.toString().toByteArray()
    require(bytes.size<=8192)
    try {
        c.instanceFollowRedirects=false
        c.useCaches=false
        c.connectTimeout=5000
        c.readTimeout=7000
        c.requestMethod="POST"
        c.doOutput=true
        c.setFixedLengthStreamingMode(bytes.size)
        c.setRequestProperty("Content-Type","application/json")
        c.setRequestProperty("X-RouterX","1")
        if(session!=null)c.setRequestProperty("Cookie","__Host-rx=$session")
        c.outputStream.use { it.write(bytes) }
        val status=c.responseCode
        if(status==403 || status==401)throw PlayerDenied()
        check(status==200 && c.contentType?.substringBefore(';')=="application/json")
        val limit=if(action==PlayerAction.PhoneSetup)90000 else if(action==PlayerAction.LoadDraft)20480 else if(action==PlayerAction.Center)4*1024*1024 else if(action==PlayerAction.Messages)1024*1024 else 16384
        val body=c.inputStream.use { stream ->
            val buf=ByteArray(limit+1)
            var n=0
            while(n<=limit){
                val count=stream.read(buf,n,buf.size-n)
                if(count<0)break
                check(count>0)
                n+=count
            }
            check(n<=limit)
            String(buf,0,n,Charsets.UTF_8)
        }
        val cookie=if(action==PlayerAction.Login)c.headerFields.entries
            .filter { it.key.equals("Set-Cookie",true) }.flatMap { it.value }.single() else null
        return PlayerReply(body,cookie)
    }finally{c.disconnect()}
}
