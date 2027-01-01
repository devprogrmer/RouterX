package net.routerx.mobile

import androidx.test.platform.app.InstrumentationRegistry
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.asAndroidBitmap
import androidx.compose.ui.platform.LocalLayoutDirection
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.unit.LayoutDirection
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.launch
import androidx.compose.ui.test.*
import androidx.compose.ui.test.junit4.createComposeRule
import org.junit.Rule
import org.junit.Test
import java.net.Proxy
import java.net.URL
import java.security.KeyStore
import java.security.cert.CertificateFactory
import javax.net.ssl.HttpsURLConnection
import javax.net.ssl.SSLContext
import javax.net.ssl.TrustManagerFactory

class PlayerIntegrationTest {
    @get:Rule val ui = createComposeRule()

    @Test fun offlinePersonalRestart(){
        val args=InstrumentationRegistry.getArguments()
        val phase=args.getString("rxOffline") ?: return
        val app=InstrumentationRegistry.getInstrumentation().targetContext
        val file=java.io.File(app.noBackupFilesDir,"account-authority.v1")
        val before=if(phase=="restart") file.readBytes() else null
        val session=PlayerSession(app)
        check(session.api?.host=="player.example" && session.name.isEmpty())
        if (before!=null) check(file.readBytes().contentEquals(before))
        else check(phase=="fresh" && file.isFile)
        ui.setContent { MaterialTheme { PlayerPanel(false,session,false) } }
        ui.onNodeWithText("Player account").performClick()
        ui.onNodeWithText("player.example").assertExists()
        ui.onNodeWithText("Sign in").assertIsNotEnabled()
    }

    @Test fun accountAuthorityRotation(){
        val app=InstrumentationRegistry.getInstrumentation().targetContext
        val policy=android.os.Bundle()
        val host="player.example"
        fun resolve()=AccountBootstrap.resolve(policy,host)
        val personal=requireNotNull(resolve())
        check(!personal.managed && personal.host==host)
        check(AccountBootstrap.resolve(policy,"")==null)
        val accountKey="routerx_account_host"
        policy.putString("routerx_device_v1","relay.example")
        check(resolve()==personal)
        var calls=0
        val original=PlayerApi(host,{resolve()?.takeIf { it==personal }?.host}) { _,_,_,_->
            calls++
            error("unexpected credential delivery")
        }
        policy.putString(accountKey,host)
        check(resolve()==AccountAuthority(host,true))
        check(runCatching { original.authenticate(PlayerAction.Login,"fixture","fixture-password","") }
            .exceptionOrNull() is HostChanged && calls==0)
        policy.putString(accountKey,"office.example")
        val managed=requireNotNull(resolve())
        check(managed==AccountAuthority("office.example",true))
        for (bad in listOf("", "https://other.example","evil.example/a","a.example:80","a.example@evil.test","127.0.0.1")) {
            policy.putString(accountKey,bad)
            check(resolve()==null)
        }
        policy.putInt(accountKey,1)
        check(resolve()==null)
        policy.remove(accountKey)
        policy.putBoolean("restrictions_pending",true)
        check(resolve()==null)
        policy.clear()
        check(resolve()==personal)
        // Use the real Keystore and no-backup file without making a network request.
        AccountBootstrap.bind(app,personal)
        val file=java.io.File(app.noBackupFilesDir,"account-authority.v1")
        val saved=file.readBytes()
        check(!saved.decodeToString().contains(host))
        AccountBootstrap.bind(app,personal)
        check(saved.contentEquals(file.readBytes()))
        AccountBootstrap.bind(app,managed)
        check(!saved.contentEquals(file.readBytes()))
        AccountBootstrap.bind(app,personal)
        val good=file.readBytes()
        try {
            file.writeBytes(good.copyOf().also { it[it.lastIndex]=(it.last().toInt() xor 1).toByte() })
            check(runCatching { AccountBootstrap.bind(app,personal) }.isFailure)
        } finally { file.writeBytes(good) }
    }

    @Test fun trialConsentAndStatus(){
        val app=InstrumentationRegistry.getInstrumentation().targetContext
        var grants=0
        val api=PlayerApi("player.example",{"player.example"}){_,action,data,_->
            when(action){
                PlayerAction.Login->PlayerReply("true","__Host-rx="+"1".repeat(64)+"; Path=/; Secure; HttpOnly; Max-Age=28800; SameSite=Strict")
                PlayerAction.Identity->PlayerReply("""{"Role":"player","Name":"trial_player"}""")
                PlayerAction.PhoneChallenge->PlayerReply(org.json.JSONObject().put("challenge","2".repeat(64)).toString())
                PlayerAction.TrialClaim->{
                    check(data.getBoolean("Consent") && data.getString("Signature").isNotEmpty())
                    check(data.getString("RequestKey").matches(Regex("[0-9a-f]{64}")))
                    grants++
                    PlayerReply("""{"State":"review","Until":0}""")
                }
                PlayerAction.TrialStatus->PlayerReply("""{"State":"queued","Until":1700000000}""")
                else->error("unexpected operation")
            }
        }
        api.authenticate(PlayerAction.Login,"trial_player",java.util.UUID.randomUUID().toString(),"")
        check(runCatching{api.trial(app,PlayerAction.TrialClaim,false)}.isFailure)
        check(runCatching{api.trial(app,PlayerAction.TrialConvert,false)}.isFailure)
        check(grants==0)
        check(api.trial(app,PlayerAction.TrialClaim,true).first=="review" && grants==1)
        check(api.trial(app,PlayerAction.TrialStatus,false).first=="queued" && grants==1)
    }

    @Test fun paymentReturnCannotAuthorizeOrRepeat(){
        val attempt="11111111-1111-4111-8111-111111111111"
        val order="a".repeat(64)
        val url="https://gateway.invalid/pay/abcdef0123456789"
        val returning=android.content.Intent(android.content.Intent.ACTION_VIEW,android.net.Uri.parse("https://player.example/payment-return/"+attempt))
        repeat(2){check(checkoutReturn(returning,"player.example"))}
        check(!checkoutReturn(returning,"another.example"))
        returning.data=android.net.Uri.parse("https://player.example/payment-return/"+attempt+"?paid=true")
        check(!checkoutReturn(returning,"player.example"))
        check(!validPaymentLink("https://gateway.invalid@other.example/pay/abcdef0123456789"))
        var host="player.example"
        var opens=0
        val api=PlayerApi(host,{host}){_,action,p,_->
            when(action){
                PlayerAction.Login->PlayerReply("true","__Host-rx="+"1".repeat(64)+"; Path=/; Secure; HttpOnly; Max-Age=28800; SameSite=Strict")
                PlayerAction.Identity->PlayerReply("""{"Role":"player","Name":"payer"}""")
                PlayerAction.PaymentStatus->{
                    if(p.getString("Order")!=order)throw PlayerDenied()
                    PlayerReply("""{"State":"continue","Continuation":"$attempt"}""")
                }
                PlayerAction.PaymentTicket->PlayerReply(org.json.JSONObject().put("Code","b".repeat(64)).toString())
                PlayerAction.PaymentOpen->{opens++;PlayerReply(org.json.JSONObject().put("URL",url).toString())}
                else->error("unexpected initiation")
            }
        }
        api.authenticate(PlayerAction.Login,"payer","1".repeat(16),"")
        check(api.paymentLink(order,true)==url && opens==1)
        repeat(2){check(api.paymentState(order)=="continue")}
        check(runCatching{api.paymentLink("c".repeat(64),true)}.isFailure)
        host="another.example"
        check(runCatching{api.paymentLink(order,true)}.isFailure && opens==1)
        check(runCatching{launchStorePayment(order,null)}.isFailure)
        var requested=""
        launchStorePayment(order){requested=it}
        check(requested==order)
    }

    @Test fun managedApprovalRecovery(){
        val app=InstrumentationRegistry.getInstrumentation().targetContext
        val pending=android.util.AtomicFile(java.io.File(app.noBackupFilesDir,"phone-request.v1"))
        pending.delete()
        val state=java.util.concurrent.atomic.AtomicReference("pending")
        val reads=java.util.concurrent.atomic.AtomicInteger()
        val installs=java.util.concurrent.atomic.AtomicInteger()
        val user=java.util.concurrent.atomic.AtomicReference("first_phone")
        val api=PlayerApi("player.example",{"player.example"}){_,action,_,_->
            when(action){
                PlayerAction.Login->PlayerReply("true","__Host-rx="+"1".repeat(64)+"; Path=/; Secure; HttpOnly; Max-Age=28800; SameSite=Strict")
                PlayerAction.Identity->PlayerReply(org.json.JSONObject().put("Name",user.get()).put("Role","player").toString())
                PlayerAction.PhoneChallenge->PlayerReply(org.json.JSONObject().put("challenge","2".repeat(64)).toString())
                PlayerAction.PhoneProve->PlayerReply(org.json.JSONObject.quote(java.util.UUID.randomUUID().toString()))
                PlayerAction.PhoneStatus->{
                    reads.incrementAndGet()
                    if(state.get()=="offline")throw java.io.IOException()
                    PlayerReply(org.json.JSONObject.quote(state.get()))
                }
                PlayerAction.PhoneSetup->{installs.incrementAndGet();throw java.io.IOException()}
                else->error("unexpected operation")
            }
        }
        val player=PlayerSession(api)
        fun login()=api.authenticate(PlayerAction.Login,user.get(),java.util.UUID.randomUUID().toString(),"")
        player.name=login()
        var showing by mutableStateOf(true)
        ui.setContent { MaterialTheme { if(showing)PlayerPanel(false,player,false) } }
        fun press(text:String){
            val target=hasText(text) and hasClickAction() and isEnabled()
            ui.waitUntil(12000){!player.busy && ui.onAllNodes(target).fetchSemanticsNodes().size==1}
            if(text!="Player account")ui.onNode(target).performScrollTo()
            ui.onNode(target).performClick()
            ui.waitForIdle()
            ui.waitUntil(12000){!player.busy}
            ui.waitForIdle()
        }
        fun awaitState(phase:String,condition:()->Boolean){
            try{ui.waitUntil(10000){condition()}}
            catch(e:androidx.compose.ui.test.ComposeTimeoutException){
                throw AssertionError("Approval phase $phase, checks="+reads.get()+", installs="+installs.get()+", pending="+pending.baseFile.exists(),e)
            }
        }
        fun enter(){
            ui.runOnIdle{showing=false}
            awaitState("leave"){ui.onAllNodesWithText("Player account").fetchSemanticsNodes().isEmpty()}
            ui.runOnIdle{showing=true}
            press("Player account")
        }
        try{
            press("Player account")
            check(reads.get()==0)
            val request="Request managed phone enrollment"
            val refresh="Check approval status"
            press(request)
            state.set("offline")
            press(refresh)
            check(reads.get()==3 && installs.get()==0)
            press(refresh)
            check(reads.get()==3)
            state.set("approved")
            enter()
            press("Install configuration on this device")
            check(installs.get()==1)
            ui.onNodeWithText("Check approval status again.").assertExists()
            state.set("revoked")
            enter()
            awaitState("revoked"){ui.onAllNodesWithText("Device authorization revoked.").fetchSemanticsNodes().isNotEmpty()}
            for((result,label) in listOf("rejected" to "Request rejected.","expired" to "Request expired.")){
                state.set(result)
                press(request)
                enter()
                awaitState(result){ui.onAllNodesWithText(label).fetchSemanticsNodes().isNotEmpty()}
            }
            press(request)
            val before=reads.get()
            user.set("second_phone")
            val second=login()
            ui.runOnIdle{player.name=second}
            awaitState("account-change"){!pending.baseFile.exists()}
            check(reads.get()==before && installs.get()==1)
            ui.onNodeWithText("Install configuration on this device").assertDoesNotExist()
        }finally{pending.delete()}
    }

    @Test fun playerContract(){
        val args=InstrumentationRegistry.getArguments()
        val leaf=args.getString("rxLeaf")
        if(leaf==null){
            // The regular device matrix must reject calls without an active policy.
            val noPolicy=PlayerApi("player.example",{null})
            check(runCatching { noPolicy.summary() }.exceptionOrNull() is HostChanged)
            return
        }
        val port=requireNotNull(args.getString("rxPort")).toInt()
        require(port in 1024..65535 && leaf.length in 100..4096)
        val der=leaf.chunked(2).map { it.toInt(16).toByte() }.toByteArray()
        val cert=CertificateFactory.getInstance("X.509").generateCertificate(der.inputStream())
        val store=KeyStore.getInstance(KeyStore.getDefaultType()).apply {
            load(null,null)
            setCertificateEntry("disposable",cert)
        }
        val managers=TrustManagerFactory.getInstance(TrustManagerFactory.getDefaultAlgorithm()).apply { init(store) }
        val tls=SSLContext.getInstance("TLS").apply { init(null,managers.trustManagers,null) }
        val app=InstrumentationRegistry.getInstrumentation().targetContext
        val personal=requireNotNull(AccountBootstrap.current(app))
        check(personal==AccountAuthority("player.example",false))
        check(PlayerSession(app).api?.host==personal.host)
        var delivered:Pair<ByteArray,String>?=null
        val api=PlayerApi(personal.host,{AccountBootstrap.current(app)?.takeIf { it==personal }?.host}) { host,op,data,token->
            check(host==personal.host)
            val url=URL("https://127.0.0.1:$port/v1/${op.path}")
            val c=url.openConnection(Proxy.NO_PROXY) as HttpsURLConnection
            // Only this test connection trusts the exact temporary server certificate.
            c.sslSocketFactory=tls.socketFactory
            playerExchange(c,op,data,token).also { reply ->
                if(op==PlayerAction.PhoneSetup){
                    val result=org.json.JSONObject(reply.body)
                    delivered=android.util.Base64.decode(result.getString("File"),android.util.Base64.NO_WRAP) to result.getString("Code")
                }
            }
        }
        val name="android_player"
        val first=java.util.UUID.randomUUID().toString()
        val second=java.util.UUID.randomUUID().toString()
        val code=api.authenticate(PlayerAction.Register,name,first,"")
        check(api.authenticate(PlayerAction.Recover,name,second,code)!=code)
        check(runCatching { api.authenticate(PlayerAction.Login,name,first,"") }.exceptionOrNull() is PlayerDenied)
        check(api.authenticate(PlayerAction.Login,name,second,"")==name)
        val firstSummary=api.summary()
        check(firstSummary.open==0 && firstSummary.pending==1 && firstSummary.undelivered==1)
        check(firstSummary.lastPayment=="pending" && firstSummary.lastToman==12000L)
        val notice=api.inbox().single()
        check(notice.english=="Order created" && notice.persian=="سفارش ثبت شد")
        api.acknowledge(notice.id)
        check(api.summary().undelivered==0 && api.inbox().isEmpty())
        check(runCatching {api.acknowledge(0)}.exceptionOrNull() is IllegalArgumentException)
        api.submit("Hosted Android question",null)
        val ticket=api.messages().single()
        check(ticket.question=="Hosted Android question" && !ticket.closed)
        api.submit("Follow up",ticket.id)
        check(api.messages().single().thread.single()==(false to "Follow up"))
        check(api.summary().open==1)
        api.logout()
        check(runCatching { api.summary() }.exceptionOrNull() is PlayerDenied)

        // Use the same HTTPS connection policy, now through the real secure dialogs.
        // Credentials stay in the test process. No screenshots or semantic tree dumps.
        val player = PlayerSession(api)
        var planOnly by mutableStateOf(false)
        var persian by mutableStateOf(false)
        var light by mutableStateOf(false)
        ui.setContent {
            if(planOnly){
                // This review surface contains only the hosted plan. Never capture a secure dialog.
                val scope=rememberCoroutineScope()
                CompositionLocalProvider(LocalLayoutDirection provides if(persian)LayoutDirection.Rtl else LayoutDirection.Ltr){
                    MaterialTheme(colorScheme=frameColors(light),typography=frameType(persian)){
                        Surface(Modifier.fillMaxSize().windowInsetsPadding(WindowInsets.safeDrawing).testTag("planReview")){
                            Column(Modifier.verticalScroll(rememberScrollState()).padding(20.dp),
                                verticalArrangement=Arrangement.spacedBy(10.dp)){
                                Text(if(persian)"حساب بازیکن" else "Player account",style=MaterialTheme.typography.titleLarge)
                                AccountCenter(persian,api,player.busy){work->
                                    player.busy=true
                                    scope.launch(kotlinx.coroutines.Dispatchers.Main.immediate){try{work()}finally{
                                        check(android.os.Looper.myLooper()==android.os.Looper.getMainLooper())
                                        player.busy=false
                                    }}
                                }
                            }
                        }
                    }
                }
            }else Column {
                PlayerPanel(fa = false, player = player, support = false)
                PlayerPanel(fa = false, player = player, support = true)
            }
        }
        // Report the step only. A semantics dump could contain account input.
        fun visible(node:SemanticsNodeInteraction,step:String,scroll:Boolean=true):SemanticsNodeInteraction {
            try {
                if(scroll)node.performScrollTo()
                ui.waitForIdle()
                return node.assertIsDisplayed()
            } catch(e:AssertionError){
                throw AssertionError("U05 visibility failed at "+step,e)
            }
        }
        // Report only the action index. Labels can include server identifiers.
        fun waitForAction(index: Int, phase: String, ready: () -> Boolean) {
            try {
                ui.waitUntil(15_000) { ready() }
            } catch (failure: androidx.compose.ui.test.ComposeTimeoutException) {
                throw AssertionError("Player action $index timed out waiting for $phase", failure)
            }
        }
        var step = 0
        fun awaitEnabled(label: String) {
            step++
            val target = hasText(label) and hasClickAction()
            val ready = target and isEnabled()
            // Allow the dialog to settle after its contents change height.
            // Observe the same semantics tree that will receive the click.
            try {
                ui.waitUntil(15_000) {
                    ui.waitForIdle()
                    ui.onAllNodes(ready).fetchSemanticsNodes().size==1 && !player.busy
                }
            } catch(failure:androidx.compose.ui.test.ComposeTimeoutException){
                val matches=ui.onAllNodes(target).fetchSemanticsNodes().size
                val enabled=ui.onAllNodes(ready).fetchSemanticsNodes().size
                throw AssertionError("Player action $step busy="+player.busy+" matches="+matches+" enabled="+enabled,failure)
            }
        }
        fun click(label: String) {
            awaitEnabled(label)
            val button = ui.onNode(hasText(label) and hasClickAction())
            if (label !in setOf("Player account", "My tickets", "Close")) {
                button.performScrollTo()
            }
            visible(button,label,false).assertIsEnabled().performClick()
            ui.waitForIdle()
            waitForAction(step, "completion") { !player.busy }
            ui.waitForIdle()
        }
        click("Player account")
        val inputs = ui.onAllNodes(hasSetTextAction())
        inputs.assertCountEquals(2)
        inputs[0].performTextReplacement(name)
        inputs[1].performTextReplacement(second)
        click("Sign in")
        check(player.name == name)
        click("Renew subscription")
        visible(ui.onNodeWithText("Create order"),"renewal")
        click("Create order")
        click("Confirm")
        check(api.center().getJSONArray("orders").length()==2)
        click("Back")
        click("Devices and sessions")
        visible(ui.onNodeWithText("This session"),"session list")
        click("End play")
        click("Confirm")
        click("Revoke device")
        click("Confirm")
        click("End session")
        click("Confirm")
        check(runCatching {api.changeCenter(PlayerAction.Revoke,"a".repeat(64),true)}.exceptionOrNull() is AccountConflict)
        val updated=api.center()
        check(updated.getJSONArray("devices").length()==0 && updated.getJSONArray("sessions").length()==1)
        click("Back")
        click("Notification center")
        click("Allow account alerts")
        click("Confirm")
        click("Disable account alerts")
        click("Confirm")
        awaitEnabled("Allow account alerts")
        ui.onNodeWithText("Allow account alerts").assertIsEnabled()
        click("Back")
        click("Check subscription")
        ui.onNodeWithText("Open tickets 1").assertExists()
        ui.onNodeWithText("Undelivered notices 0").assertExists()
        click("Game usage")
        click("Enable usage history")
        ui.onNodeWithText("No relay reports yet.").assertExists()
        click("Game usage")
        for(label in listOf("\u2066arena\u2069","7 days · 14","30 days · 39")){
            visible(ui.onNodeWithText(label),"usage")
        }
        click("Stop and erase usage history")
        ui.onNodeWithText("Enable usage history").assertExists()
        click("Close")
        ui.runOnIdle { planOnly=true }
        ui.waitForIdle()
        click("Renew subscription")
        for(fa in listOf(false,true))for(bright in listOf(false,true)){
            ui.runOnIdle {persian=fa;light=bright}
            ui.waitForIdle()
            visible(ui.onNodeWithText(if(fa)"ثبت سفارش" else "Create order"),"plan capture fa=$fa light=$bright")
            visible(ui.onNodeWithText(if(fa)"حساب بازیکن" else "Player account"),"review heading")
            val image=ui.onNodeWithTag("planReview").captureToImage().asAndroidBitmap()
            val file="account-"+(if(fa)"fa" else "en")+"-"+(if(bright)"light" else "dark")+".png"
            val resolver=InstrumentationRegistry.getInstrumentation().targetContext.contentResolver
            val values=android.content.ContentValues().apply{
                put(android.provider.MediaStore.MediaColumns.DISPLAY_NAME,file)
                put(android.provider.MediaStore.MediaColumns.MIME_TYPE,"image/png")
                put(android.provider.MediaStore.MediaColumns.RELATIVE_PATH,"Download/RouterX")
            }
            val uri=requireNotNull(resolver.insert(android.provider.MediaStore.Downloads.EXTERNAL_CONTENT_URI,values))
            requireNotNull(resolver.openOutputStream(uri)).use{check(image.compress(android.graphics.Bitmap.CompressFormat.PNG,100,it))}
        }
        click("بازگشت")
        ui.runOnIdle {planOnly=false}
        ui.waitForIdle()
        click("My tickets")
        click("Refresh replies")
        ui.onNodeWithText("Hosted Android question").assertExists()
        ui.onNodeWithText("Follow up").assertExists()
        click("Follow up #${ticket.id}")
        ui.onNodeWithText("New ticket").assertExists()
        ui.onNode(hasSetTextAction()).performTextReplacement("From the secure panel")
        click("Save draft in account")
        click("Close")
        click("My tickets")
        click("Restore saved draft")
        ui.onNodeWithText("From the secure panel").assertExists()
        click("Refresh replies")
        click("Delete saved draft")
        click("Send")
        visible(ui.onNodeWithText("Message sent."),"follow-up")
        click("Refresh replies")
        ui.onNodeWithText("From the secure panel").assertExists()
        click("Sign out")
        check(player.name.isEmpty())
        ui.onNodeWithText("Hosted Android question").assertDoesNotExist()
        ui.onNodeWithText("Sign in").assertIsNotEnabled()
        check(runCatching { api.messages() }.exceptionOrNull() is PlayerDenied)
        click("Close")
        click("Player account")
        inputs[0].performTextReplacement(name)
        inputs[1].performTextReplacement(second)
        click("Sign in")
        click("Request managed phone enrollment")
        click("Check approval status")
        check(delivered==null)
        click("Install configuration on this device")
        ui.onNodeWithText("Configuration installed on this device.").assertExists()
        val setup=requireNotNull(delivered)
        check(runCatching { Enrollment.pair(app,setup.first,"0".repeat(32)) }.isFailure)
        check(Enrollment.sync(app))
        val original=java.io.File(app.gameHome(),"leaf.der").readBytes()
        check(runCatching { Enrollment.pair(app,setup.first,setup.second) }.isFailure)
        check(java.io.File(app.gameHome(),"leaf.der").readBytes().contentEquals(original))
        api.logout()
    }
}
