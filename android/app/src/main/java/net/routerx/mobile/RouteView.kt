package net.routerx.mobile

import androidx.compose.ui.semantics.*
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.*
import androidx.compose.ui.unit.dp
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.sp


data class Traffic(val relayMicros: Long, val sent: Long, val received: Long, val changeMicros: Long, val lossBasisPoints: Long,
                   val secondSent: Long, val secondReceived: Long,
                   val destinations:List<Packets> = emptyList(), val measured:Int = -1)

@Composable
fun RouteCard(phase: Phase, game: String?, fa: Boolean) {
    fun tr(persian: String, english: String) = if (fa) persian else english
    val accent = when(phase) {
        Phase.Failed -> Color(0xFFFFA894)
        Phase.Forwarding -> Color(0xFF7EEEB6)
        else -> Color(0xFFFFCB78)
    }
    val context=androidx.compose.ui.platform.LocalContext.current
    val title by produceState<String?>(null,game) {
        value=null
        if(game!=null) value=kotlinx.coroutines.withContext(kotlinx.coroutines.Dispatchers.IO) {
            runCatching {
                val pm=context.packageManager
                pm.getApplicationLabel(pm.getApplicationInfo(game,0)).toString().take(72)
            }.getOrNull()
        }
    }
    val tall=androidx.compose.ui.platform.LocalConfiguration.current.screenHeightDp>=720
    Box(Modifier.fillMaxWidth().heightIn(min=if(tall) 238.dp else 132.dp).clip(RoundedCornerShape(10.dp))
        .background(Color(0xFF222320)),contentAlignment=Alignment.BottomStart) {
        if(game!=null) key(game) { Scene(game,Modifier.matchParentSize()) }
        PhaseTrace(phase,accent,Modifier.align(Alignment.BottomStart).fillMaxWidth().height(8.dp))
        Column(Modifier.padding(16.dp),verticalArrangement=Arrangement.spacedBy(4.dp)) {
            Row(Modifier.fillMaxWidth(),horizontalArrangement=Arrangement.SpaceBetween) {
                Text(tr("مسیر بازی","Game routing"),Modifier.weight(1f).semantics { heading() },color=Color.White,style=MaterialTheme.typography.titleMedium)
                if(phase==Phase.Waiting || phase==Phase.Forwarding) SessionClock(fa)
            }
            Text(when(phase){
                Phase.Idle -> tr("غیرفعال","Inactive")
                Phase.Connecting -> tr("در حال اتصال","Connecting")
                Phase.Waiting -> tr("در انتظار ترافیک بازی","Waiting for game traffic")
                Phase.Forwarding -> tr("ارسال و دریافت تأیید شد","Traffic confirmed")
                Phase.Failed -> tr("اتصال ناموفق بود","Connection failed")
            },modifier=Modifier.semantics { liveRegion=LiveRegionMode.Polite },color=accent,fontWeight=FontWeight.Bold,fontSize=if(game==null) 24.sp else 15.sp,lineHeight=if(game==null) 32.sp else 20.sp)
            if(tall && game!=null && title!=null && title!=game) Text(title.orEmpty(),color=Color.White,style=MaterialTheme.typography.headlineSmall)
            Text(game ?: when (phase) {
                Phase.Connecting -> tr("در حال بررسی بازی و اشتراک…","Checking game and subscription…")
                Phase.Failed -> tr("بازی، اشتراک و شبکه را بررسی کنید.","Check your game, subscription and network.")
                else -> tr("برای بازی‌های نصب‌شده پروفایل معتبر پیدا نشد.","No valid profile for an installed game.")
            },
                color=Color(0xFFF7F6F2),style=MaterialTheme.typography.bodyMedium)
        }
    }
}

@Composable
fun Measurements(fa: Boolean) {
    val current = Session.traffic
    val ms = current?.let { if (it.relayMicros<1000) "<1 ms" else "${it.relayMicros/1000} ms" } ?: "—"
    val count = current?.let { "${it.sent} / ${it.received}" } ?: "—"
    Row(Modifier.fillMaxWidth().height(IntrinsicSize.Min),horizontalArrangement=Arrangement.spacedBy(12.dp)) {
        listOf((if(fa) "رفت‌وبرگشت رله" else "Relay RTT") to ms,
            (if(fa) "بسته ارسالی / دریافتی" else "Packets sent / received") to count).forEach { (name,value) ->
            Column(Modifier.weight(1f).fillMaxHeight().clip(RoundedCornerShape(8.dp))
                .background(MaterialTheme.colorScheme.surfaceVariant).padding(8.dp),
                horizontalAlignment=Alignment.Start,verticalArrangement=Arrangement.SpaceBetween) {
                Text(name,color=MaterialTheme.colorScheme.onSurfaceVariant,fontSize=13.sp,lineHeight=18.sp)
                Text(reading(value,fa),color=MaterialTheme.colorScheme.onSurface,fontWeight=FontWeight.Bold,fontSize=21.sp,
                    style=MaterialTheme.typography.titleMedium.copy(textDirection=androidx.compose.ui.text.style.TextDirection.Ltr))
            }
        }
    }
}

// Prefer private document links over a packaged scene or installed app banner.
// Package names come from the verified assignment. Never fetch media or mirror a scene.
@Composable
private fun Scene(pkg:String, modifier:Modifier) {
    val context=androidx.compose.ui.platform.LocalContext.current
    val scene by produceState<ImageBitmap?>(null,pkg) {
        value=null
        if(pkg.matches(Regex("[A-Za-z0-9_]+(?:[.][A-Za-z0-9_]+)+"))) {
            value=kotlinx.coroutines.withContext(kotlinx.coroutines.Dispatchers.IO) {
                linkedArt(context,pkg,1280) ?: runCatching {
                    val path="android-scenes/$pkg.webp"
                    val options=android.graphics.BitmapFactory.Options().apply { inJustDecodeBounds=true }
                    context.assets.open(path).use { android.graphics.BitmapFactory.decodeStream(it,null,options) }
                    require(options.outWidth in 1..3840 && options.outHeight in 1..2160)
                    options.inJustDecodeBounds=false
                    while(options.outWidth/options.inSampleSize.coerceAtLeast(1)>1280) {
                        options.inSampleSize=options.inSampleSize.coerceAtLeast(1)*2
                    }
                    context.assets.open(path).use {
                        android.graphics.BitmapFactory.decodeStream(it,null,options)?.asImageBitmap()
                    }
                }.getOrNull() ?: runCatching {
                    val banner=context.packageManager.getApplicationBanner(pkg) ?: return@runCatching null
                    val image=android.graphics.Bitmap.createBitmap(640,360,android.graphics.Bitmap.Config.ARGB_8888)
                    banner.setBounds(0,0,640,360)
                    banner.draw(android.graphics.Canvas(image))
                    image.asImageBitmap()
                }.getOrNull()
            }
        }
    }
    scene?.let {
        androidx.compose.foundation.Image(it,null,modifier,contentScale=androidx.compose.ui.layout.ContentScale.Crop)
        Box(modifier.background(Brush.verticalGradient(listOf(Color(0xAA000000),Color(0xEE000000)))))
    }
}
