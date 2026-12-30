package net.routerx.mobile

import androidx.test.platform.app.InstrumentationRegistry
import androidx.compose.foundation.layout.Column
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
        ui.setContent {
            Column {
                PlayerPanel(fa = false, player = player, support = false)
                PlayerPanel(fa = false, player = player, support = true)
            }
        }
        fun click(label: String) {
            val button = ui.onNode(hasText(label) and hasClickAction())
            if (label !in setOf("Player account", "My tickets", "Close")) {
                button.performScrollTo()
            }
            button.assertIsDisplayed().assertIsEnabled().performClick()
            ui.waitUntil(15_000) { !player.busy }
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
        ui.onNodeWithText("Create order").performScrollTo().assertIsDisplayed()
        click("Back")
        click("Devices and sessions")
        ui.onNodeWithText("This session").performScrollTo().assertIsDisplayed()
        click("Back")
        click("Notification center")
        click("Allow account alerts")
        click("Confirm")
        click("Disable account alerts")
        click("Confirm")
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
            ui.onNodeWithText(label).performScrollTo().assertIsDisplayed()
        }
        click("Stop and erase usage history")
        ui.onNodeWithText("Enable usage history").assertExists()
        click("Close")
        click("My tickets")
        click("Refresh replies")
        ui.onNodeWithText("Hosted Android question").assertExists()
        ui.onNodeWithText("Follow up").assertExists()
        click("Follow up #${ticket.id}")
        ui.onNodeWithText("New ticket").assertExists()
        ui.onNode(hasSetTextAction()).performTextReplacement("From the secure panel")
        click("Send")
        ui.onNodeWithText("Message sent.").performScrollTo().assertIsDisplayed()
        click("Refresh replies")
        ui.onNodeWithText("From the secure panel").assertExists()
        click("Sign out")
        check(player.name.isEmpty())
        ui.onNodeWithText("Hosted Android question").assertDoesNotExist()
        ui.onNodeWithText("Sign in").assertIsNotEnabled()
        check(runCatching { api.messages() }.exceptionOrNull() is PlayerDenied)
    }
}
