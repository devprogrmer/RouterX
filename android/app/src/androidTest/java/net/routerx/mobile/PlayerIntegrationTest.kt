package net.routerx.mobile

import androidx.test.platform.app.InstrumentationRegistry
import org.junit.Test
import java.net.Proxy
import java.net.URL
import java.security.KeyStore
import java.security.cert.CertificateFactory
import javax.net.ssl.HttpsURLConnection
import javax.net.ssl.SSLContext
import javax.net.ssl.TrustManagerFactory

class PlayerIntegrationTest {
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
        check(firstSummary.open==0 && firstSummary.pending==0 && firstSummary.undelivered==0)
        api.submit("Hosted Android question",null)
        val ticket=api.messages().single()
        check(ticket.question=="Hosted Android question" && !ticket.closed)
        api.submit("Follow up",ticket.id)
        check(api.messages().single().thread.single()==(false to "Follow up"))
        check(api.summary().open==1)
        api.logout()
        check(runCatching { api.summary() }.exceptionOrNull() is PlayerDenied)
    }
}
