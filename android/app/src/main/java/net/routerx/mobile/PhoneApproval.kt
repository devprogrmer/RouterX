package net.routerx.mobile

import android.content.Context
import android.os.SystemClock
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalView
import androidx.compose.ui.semantics.*
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.LifecycleEventObserver
import androidx.lifecycle.findViewTreeLifecycleOwner
import kotlinx.coroutines.*
import java.io.IOException
import java.security.MessageDigest

internal val LocalPhoneApproval=compositionLocalOf<PhoneApproval?> { null }

internal class PhoneApproval(private val app:Context,private val account:String,private val api:PlayerApi){
    private val file=android.util.AtomicFile(java.io.File(app.noBackupFilesDir,"phone-request.v1"))
    private val identity=MessageDigest.getInstance("SHA-256").digest((api.host+"\n"+account).toByteArray())
    private var ref=""
    var status by mutableStateOf("")
        private set
    private var last=-10000L
    private var working=false
    var restoring by mutableStateOf(true)
        private set

    private fun save(id:String){
        val out=file.startWrite()
        try{
            out.write(identity)
            out.write(id.toByteArray())
            file.finishWrite(out)
        }catch(e:Exception){file.failWrite(out);throw e}
    }

    suspend fun restore(){
        try { restoreReference() } finally { restoring=false }
    }

    private suspend fun restoreReference(){
        ref=withContext(Dispatchers.IO){
            val data=try{file.readFully()}catch(_:java.io.FileNotFoundException){return@withContext ""}
            if(data.size!=68 || !MessageDigest.isEqual(identity,data.copyOf(32))){
                file.delete()
                return@withContext ""
            }
            try{java.util.UUID.fromString(data.decodeToString(32)).toString()}
            catch(_:IllegalArgumentException){file.delete();""}
        }
        if(ref.isNotEmpty()){status="pending";refresh()}
    }

    fun recover(){status=if(ref.isEmpty())"" else "failed"}

    suspend fun request(){
        if(ref.isNotEmpty())return
        ref=withContext(Dispatchers.IO){api.requestManagedPhone(app)}
        status="pending"
        withContext(Dispatchers.IO){save(ref)}
    }

    suspend fun refresh(){
        val now=SystemClock.elapsedRealtime()
        if(ref.isEmpty() || working || now-last<4000)return
        last=now
        working=true
        try{
            for(attempt in 0..2){
                try{
                    status=withContext(Dispatchers.IO){api.managedStatus(app,ref)}
                    if(status in setOf("rejected","expired","revoked")){
                        ref=""
                        withContext(Dispatchers.IO){file.delete()}
                    }
                    break
                }catch(e:IOException){
                    if(attempt==2){status="failed";break}
                    delay(500L shl attempt)
                }
            }
        }finally{working=false}
    }

    suspend fun install(){
        check(status=="approved" && ref.isNotEmpty())
        status="installing"
        try{
            withContext(Dispatchers.IO){
                val setup=api.managedSetup(app,ref)
                ensureActive()
                Enrollment.pair(app,setup.first,setup.second)
                file.delete()
            }
            ref=""
            status="installed"
        }finally{if(status=="installing")status="failed"}
    }
}

@Composable
internal fun rememberPhoneApproval(player:PlayerSession):PhoneApproval? {
    val app=LocalContext.current.applicationContext
    val owner=LocalView.current.findViewTreeLifecycleOwner()
    val api=player.api ?: return null
    val account=player.name
    if(account.isEmpty())return null
    val approval=remember(account,api){PhoneApproval(app,account,api)}
    var foreground by remember(owner){mutableStateOf(false)}
    DisposableEffect(owner){
        val observer=LifecycleEventObserver { _,event ->
            if(event==Lifecycle.Event.ON_RESUME)foreground=true
            if(event==Lifecycle.Event.ON_PAUSE)foreground=false
        }
        owner?.lifecycle?.addObserver(observer)
        onDispose{owner?.lifecycle?.removeObserver(observer)}
    }
    LaunchedEffect(approval,foreground){
        if(!foreground)return@LaunchedEffect
        withContext(Dispatchers.Main.immediate){
            try{
                if(approval.status.isEmpty())approval.restore()
                else if(approval.status in setOf("pending","failed"))approval.refresh()
            }catch(e:CancellationException){throw e}
            catch(e:HostChanged){player.name=""}
            catch(e:PlayerDenied){player.name=""}
            catch(_:Exception){approval.recover()}
        }
    }
    return approval
}

@Composable
internal fun PhoneControls(fa:Boolean,approval:PhoneApproval,busy:Boolean,submit:(suspend ()->Unit)->Unit){
    fun t(p:String,e:String)=if(fa)p else e
    if(approval.restoring)return
    val state=approval.status
    val label=when(state){
        "approved"->t("درخواست تأیید شد. تنظیمات آمادهٔ نصب است.","Approved. Configuration ready to install.")
        "pending"->t("در انتظار تأیید مدیر","Awaiting administrator approval")
        "rejected"->t("درخواست رد شد.","Request rejected.")
        "expired"->t("مهلت درخواست پایان یافت.","Request expired.")
        "revoked"->t("مجوز گوشی لغو شد.","Device authorization revoked.")
        "installing"->t("در حال نصب تنظیمات…","Installing configuration…")
        "installed"->t("تنظیمات روی این گوشی نصب شد.","Configuration installed on this device.")
        "failed"->t("دوباره وضعیت درخواست را بررسی کنید.","Check approval status again.")
        else->""
    }
    if(label.isNotEmpty())Text(label,Modifier.semantics{liveRegion=LiveRegionMode.Polite})
    if(state in setOf("pending","failed","approved")){
        OutlinedButton(enabled=!busy,onClick={submit{approval.refresh()}}){
            Text(t("بررسی وضعیت تأیید","Check approval status"))
        }
        if(state=="approved")Button(enabled=!busy,onClick={submit{approval.install()}}){
            Text(t("نصب تنظیمات روی همین گوشی","Install configuration on this device"))
        }
    }else if(state!="installing"){
        OutlinedButton(enabled=!busy,onClick={submit{approval.request()}}){
            Text(t("درخواست ثبت مدیریتی گوشی","Request managed phone enrollment"))
        }
    }
}
