package net.routerx.mobile

import androidx.test.platform.app.InstrumentationRegistry
import java.util.concurrent.CountDownLatch
import java.util.concurrent.FutureTask
import java.util.concurrent.TimeUnit
import org.junit.Test

class PaymentRecoveryTest {
    private val order="a".repeat(64)
    private val attempt="11111111-1111-4111-8111-111111111111"
    private val host="player.example"
    private val url="https://gateway.invalid/pay/abcdef0123456789"
    private var opens=0
    private var settled=false
    private var beforeStatus:()->Unit={}
    private val api=PlayerApi(host,{host}){_,action,input,cookie->
        val payer=cookie=="1".repeat(64)
        when(action){
            PlayerAction.Login->{
                val id=if(input.getString("Name")=="payer")"1" else "2"
                PlayerReply("true","__Host-rx="+id.repeat(64)+"; Path=/; Secure; HttpOnly; Max-Age=28800; SameSite=Strict")
            }
            PlayerAction.Identity->PlayerReply(if(payer)"""{"Role":"player","Name":"payer"}""" else """{"Role":"player","Name":"other"}""")
            PlayerAction.Logout->PlayerReply("true")
            PlayerAction.Center->{
                val rows=if(payer)"""[{"id":"$order","plan":"demo","created":1,"state":"${if(settled)"paid" else "reserved"}","toman":"100"}]""" else "[]"
                PlayerReply("""{"active":${payer && settled},"until":0,"seats":1,"alerts":false,"devices":[],"sessions":[],"leases":[],"notices":[],"plans":[],"orders":$rows}""")
            }
            PlayerAction.PaymentStatus->{
                if(!payer || input.getString("Order")!=order)throw PlayerDenied()
                beforeStatus()
                PlayerReply(if(settled)"""{"State":"paid"}""" else """{"State":"continue","Continuation":"$attempt"}""")
            }
            PlayerAction.PaymentTicket->{check(payer);PlayerReply("""{"Code":"${"b".repeat(64)}"}""")}
            PlayerAction.PaymentOpen->{check(payer);opens++;PlayerReply("""{"URL":"$url"}""")}
            else->error("unexpected payment action")
        }
    }
    private fun login(name:String)=api.authenticate(PlayerAction.Login,name,"1".repeat(16),"")

    @Test fun latePaymentCannotCrossLogin(){
        login("payer")
        check(api.paymentLink(order,true)==url)
        beforeStatus={throw java.net.SocketException("network changed")}
        check(runCatching{api.paymentState(order)}.exceptionOrNull() is java.net.SocketException)
        beforeStatus={}
        check(api.paymentState(order)=="continue")
        val waiting=CountDownLatch(1)
        val release=CountDownLatch(1)
        beforeStatus={waiting.countDown();check(release.await(15,TimeUnit.SECONDS))}
        settled=true
        val late=FutureTask<Throwable?> { runCatching{api.paymentState(order)}.exceptionOrNull() }
        Thread(late).start()
        try {
            check(waiting.await(10,TimeUnit.SECONDS))
            api.logout()
            login("other")
        } finally { release.countDown() }
        check(late.get(10,TimeUnit.SECONDS) is AccountConflict)
        check(runCatching{api.paymentState(order)}.exceptionOrNull() is AccountConflict)
        val view=api.center()
        check(!view.getBoolean("active") && view.getJSONArray("orders").length()==0 && opens==1)
    }

    @Test fun processBoundary(){
        val args=InstrumentationRegistry.getArguments()
        val app=InstrumentationRegistry.getInstrumentation().targetContext
        val phase=args.getString("paymentPhase")
        if(phase=="restart"){
            check(runCatching{api.center()}.exceptionOrNull() is PlayerDenied)
            check(app.getSharedPreferences("account_navigation",0).getInt("section",-1)==0)
            settled=true
            login("payer")
            val row=api.center().getJSONArray("orders").getJSONObject(0)
            check(row.getString("id")==order && row.getString("state")=="paid")
            repeat(2){check(api.paymentState(order)=="paid")}
            check(opens==0)
        }else{
            login("payer")
            check(api.center().getJSONArray("orders").getJSONObject(0).getString("state")=="reserved")
            check(api.paymentLink(order,true)==url && opens==1)
            if(phase=="handoff"){
                check(app.getSharedPreferences("account_navigation",0).edit().putInt("section",0).commit())
                check(java.io.File(app.filesDir,requireNotNull(args.getString("marker"))).createNewFile())
                Thread.sleep(90000)
                error("host never stopped the app")
            }
        }
    }
}
