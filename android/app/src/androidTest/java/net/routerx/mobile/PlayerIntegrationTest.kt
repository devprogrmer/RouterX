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
        val api=PlayerApi("player.example",{"player.example"}) { _,op,data,token->
            val url=URL("https://127.0.0.1:$port/v1/${op.path}")
            val c=url.openConnection(Proxy.NO_PROXY) as HttpsURLConnection
            // Only this test connection trusts the exact temporary server certificate.
            c.sslSocketFactory=tls.socketFactory
            playerExchange(c,op,data,token)
        }
        val name="android_player"
        val first=java.util.UUID.randomUUID().toString()
        val second=java.util.UUID.randomUUID().toString()
        val code=api.authenticate(PlayerAction.Register,name,first,"")
        check(api.authenticate(PlayerAction.Recover,name,second,code)!=code)
        check(runCatching { api.authenticate(PlayerAction.Login,name,first,"") }.exceptionOrNull() is PlayerDenied)
        check(api.authenticate(PlayerAction.Login,name,second,"")==name)
        api.requestManagedPhone(InstrumentationRegistry.getInstrumentation().targetContext)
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
                                    scope.launch{try{work()}finally{player.busy=false}}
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
            val ready = hasText(label) and hasClickAction() and isEnabled()
            // An HTTP result can arrive before Compose publishes its enabled semantics.
            waitForAction(step, "enabled") {
                !player.busy && ui.onAllNodes(ready).fetchSemanticsNodes().size == 1
            }
        }
        fun click(label: String) {
            awaitEnabled(label)
            val button = ui.onNode(hasText(label) and hasClickAction())
            if (label !in setOf("Player account", "My tickets", "Close")) {
                button.performScrollTo()
            }
            visible(button,label,false).assertIsEnabled().performClick()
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
    }
}
