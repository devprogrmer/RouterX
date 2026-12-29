package net.routerx.mobile

import android.app.NotificationManager
import android.os.PowerManager
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.platform.LocalContext
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.LifecycleEventObserver

@Composable
internal fun DeviceHealth(fa:Boolean) {
    val context=LocalContext.current
    val owner=context as MainActivity
    var notifications by remember { mutableStateOf(false) }
    var restricted by remember { mutableStateOf(false) }
    var saver by remember { mutableStateOf(false) }
    DisposableEffect(owner) {
        val observer=LifecycleEventObserver { _,event ->
            if(event==Lifecycle.Event.ON_RESUME) {
                val manager=context.getSystemService(NotificationManager::class.java)
                notifications=manager.areNotificationsEnabled() &&
                    manager.getNotificationChannel("gaming")?.importance!=NotificationManager.IMPORTANCE_NONE
                restricted=context.getSystemService(android.app.ActivityManager::class.java).isBackgroundRestricted
                saver=context.getSystemService(PowerManager::class.java).isPowerSaveMode
            }
        }
        owner.lifecycle.addObserver(observer)
        onDispose { owner.lifecycle.removeObserver(observer) }
    }
    fun t(p:String,e:String)=if(fa)p else e
    Text(if(notifications)t("اعلان‌ها فعال‌اند","Notifications enabled") else t("اعلان‌ها خاموش‌اند","Notifications off"))
    Text(if(restricted)t("فعالیت پس‌زمینه محدود است","Background activity restricted") else t("فعالیت پس‌زمینه مجاز است","Background activity allowed"))
    if(saver) Text(t("ذخیرهٔ باتری روشن است","Battery Saver is on"))
}

@Composable
internal fun SessionClock(fa:Boolean) {
    val start=Session.started
    if(start==0L) return
    val owner=LocalContext.current as MainActivity
    var visible by remember { mutableStateOf(false) }
    DisposableEffect(owner) {
        val observer=LifecycleEventObserver { _,_ -> visible=owner.lifecycle.currentState.isAtLeast(Lifecycle.State.STARTED) }
        owner.lifecycle.addObserver(observer)
        onDispose { owner.lifecycle.removeObserver(observer) }
    }
    val elapsed by produceState(0L,start,visible) {
        if(visible) while(true) {
            value=(android.os.SystemClock.elapsedRealtime()-start).coerceAtLeast(0L)/1000L
            kotlinx.coroutines.delay(1000)
        }
    }
    val clock=String.format(java.util.Locale.ROOT,"%02d:%02d:%02d",elapsed/3600,elapsed/60%60,elapsed%60)
    Text(reading(clock,fa),style=MaterialTheme.typography.labelLarge,color=androidx.compose.ui.graphics.Color.White)
}
