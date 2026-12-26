package net.routerx.mobile

import androidx.compose.foundation.Canvas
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
import kotlin.math.*

data class Traffic(val relayMicros: Long, val sent: Long, val received: Long, val changeMicros: Long, val lossBasisPoints: Long,
                   val secondSent: Long, val secondReceived: Long)

@Composable
fun RouteCard(phase: Phase, game: String?, fa: Boolean) {
    fun tr(persian: String, english: String) = if (fa) persian else english
    val accent = when(phase) {
        Phase.Failed -> Color(0xFFFFB49A)
        Phase.Forwarding -> Color(0xFF55F5CB)
        else -> Color(0xFF6CEBF7)
    }
    Column(
        Modifier.fillMaxWidth().clip(RoundedCornerShape(24.dp))
            .background(Brush.linearGradient(listOf(Color(0xFF202C50),Color(0xFF131A2B),Color(0xFF101728))))
    ) {
        // Static relief keeps decorative rendering out of the game loop.
        Canvas(Modifier.fillMaxWidth().height(64.dp)) {
            val ink = Brush.horizontalGradient(listOf(Color(0xFF9582FF),accent))
            repeat(24) { j ->
                val path = Path()
                for (i in 0..96) {
                    val x = i / 96f
                    val crest = exp(-((x - .60f + .006f*j) * 5).pow(2))
                    val y = .49f + .019f*j - .38f*crest + .09f*sin(14f*x + .18f*j)
                    if(i==0) path.moveTo(0f,y*size.height)
                    else path.lineTo(x*size.width,y*size.height)
                }
                drawPath(path,ink,alpha=.92f-.028f*j,style=androidx.compose.ui.graphics.drawscope.Stroke(.85.dp.toPx()))
            }
        }
        Column(Modifier.padding(start=20.dp,end=20.dp,bottom=20.dp),verticalArrangement=Arrangement.spacedBy(6.dp)) {
            Text(when(phase){
                Phase.Idle -> tr("غیرفعال","Inactive")
                Phase.Connecting -> tr("در حال اتصال","Connecting")
                Phase.Waiting -> tr("در انتظار ترافیک بازی","Waiting for game traffic")
                Phase.Forwarding -> tr("ارسال و دریافت تأیید شد","Traffic confirmed")
                Phase.Failed -> tr("اتصال ناموفق بود","Connection failed")
            },color=accent,fontWeight=FontWeight.Bold,fontSize=24.sp,lineHeight=32.sp)
            Text(game ?: when (phase) {
                Phase.Connecting -> tr("در حال بررسی بازی و اشتراک…","Checking game and subscription…")
                Phase.Failed -> tr("بازی، اشتراک و شبکه را بررسی کنید.","Check your game, subscription and network.")
                else -> tr("برای بازی‌های نصب‌شده پروفایل معتبر پیدا نشد.","No valid profile for an installed game.")
            },
                color=Color(0xFFD8E1F7),style=MaterialTheme.typography.bodyMedium)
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
            Column(Modifier.weight(1f).fillMaxHeight().clip(RoundedCornerShape(16.dp))
                .background(MaterialTheme.colorScheme.surfaceVariant).padding(14.dp),
                horizontalAlignment=Alignment.Start,verticalArrangement=Arrangement.SpaceBetween) {
                Text(name,color=MaterialTheme.colorScheme.onSurfaceVariant,fontSize=13.sp,lineHeight=18.sp)
                Text(value,color=MaterialTheme.colorScheme.onSurface,fontWeight=FontWeight.Bold,fontSize=21.sp,
                    style=MaterialTheme.typography.titleMedium.copy(textDirection=androidx.compose.ui.text.style.TextDirection.Ltr))
            }
        }
    }
}
