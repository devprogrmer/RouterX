package net.routerx.mobile

import androidx.compose.foundation.Canvas
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.semantics.*
import androidx.compose.ui.unit.dp

@Composable
internal fun RouteWarning(fa:Boolean, expired:Boolean, report:RouteReport?) {
    fun t(p:String,e:String)=if(fa)p else e
    val point=report?.takeIf { it.end==null }?.points?.lastOrNull()
    val warning=when {
        expired -> t("بیش از ۱۵ ثانیه از آخرین نمونه گذشته است.","Last sample is over 15 seconds old.")
        point==null -> return
        point.sample==null -> t("مسیر تغییر کرد. در انتظار آمار تازه هستیم.","Path changed. Waiting for fresh measurements.")
        point.sample.lossBasisPoints>0 -> t("در مسیر رله افت بسته دیده شد. ممکن است شبکه شلوغ باشد. اگر ادامه داشت، مسیر را تازه کنید.",
            "Relay loss observed. Possible congestion. Refresh the path if it persists.")
        report?.recovered()==true -> t("آمار مسیر دوباره در دسترس است.","Path measurements resumed.")
        else -> return
    }
    Text(warning,Modifier.semantics { liveRegion=LiveRegionMode.Polite },
        style=MaterialTheme.typography.bodyMedium,color=MaterialTheme.colorScheme.primary)
}

@Composable
internal fun RouteReports(fa:Boolean,reports:List<RouteReport>,clear:()->Unit) {
    if (reports.isEmpty()) return
    fun t(p:String,e:String)=if(fa)p else e
    fun digits(value:Any)=reading(value.toString(),fa)
    fun ms(value:Long?)=value?.let { digits("${it/1000.0} ms") } ?: "—"
    var selected by remember { mutableStateOf<Long?>(null) }
    val report=reports.firstOrNull { it.start==selected } ?: reports.first()
    val points=report.points
    val last=points.last()
    var pinned by remember(report.start) { mutableStateOf<Long?>(null) }
    val index=points.indexOfFirst { it.elapsedMs==pinned }.takeIf { it>=0 } ?: points.lastIndex
    val item=points[index]
    val loss=points.mapNotNull { it.sample?.lossBasisPoints?.takeIf { n -> n in 0L..10000L } }.maxOrNull()
    val peak=points.maxOf { it.sample?.relayMicros ?: 0L }.coerceAtLeast(1)
    val gaps=points.count { it.sample==null }
    val colors=MaterialTheme.colorScheme
    HorizontalDivider()
    Text(t("گزارش نشست‌ها","Session reports"),Modifier.semantics { heading() },style=MaterialTheme.typography.titleMedium)
    Row(Modifier.horizontalScroll(rememberScrollState()),horizontalArrangement=Arrangement.spacedBy(8.dp)) {
        reports.forEachIndexed { i,r ->
            FilterChip(selected=report.start==r.start,onClick={selected=r.start},label={
                Text(when {
                    r.end==null -> t("نشست فعلی","Current session")
                    i==0 -> t("آخرین نشست","Last session")
                    else -> t("نشست ","Session ")+digits(reports.size-i)
                })
            })
        }
    }
    val duration=report.end?.let { it-report.start } ?: last.elapsedMs
    Text(t("مدت به ثانیه · ","Duration in seconds · ")+digits(duration/1000)+
        t("   وقفه در آمار · ","   Gaps · ")+digits(gaps))
    Text(t("زمان رفت‌وبرگشت رله","Relay RTT by observation"),style=MaterialTheme.typography.labelLarge)
    // Chronology stays left to right. A dot marks a gap, never a zero RTT.
    Canvas(Modifier.fillMaxWidth().height(64.dp)) {
        val step=size.width/points.size
        points.forEachIndexed { i,point ->
            val x=step*(i+0.5f)
            val rtt=point.sample?.relayMicros
            if (rtt==null) drawCircle(colors.onSurfaceVariant,2.dp.toPx(),Offset(x,size.height-3.dp.toPx()))
            else drawLine(if(i==index) colors.primary else colors.onSurfaceVariant,Offset(x,size.height),
                Offset(x,size.height-(size.height*rtt/peak).coerceAtLeast(2.dp.toPx())),minOf(step*0.65f,8.dp.toPx()))
        }
    }
    val time=digits("${item.elapsedMs/1000.0} s")
    val detail=item.sample?.let {
        ms(it.relayMicros)+t(" · ارسال و دریافت "," · Sent / received ")+digits("${it.sent} / ${it.received}")
    } ?: t("بدون نمونه","No reading")
    val label=t("نمونهٔ اتصال","Connection sample")
    if(points.size>1) CompositionLocalProvider(
        androidx.compose.ui.platform.LocalLayoutDirection provides androidx.compose.ui.unit.LayoutDirection.Ltr
    ) {
        Slider(value=index.toFloat(),onValueChange={
            val i=(it+0.5f).toInt().coerceIn(points.indices)
            pinned=points[i].elapsedMs.takeUnless { i==points.lastIndex }
        },steps=points.size-2,valueRange=0f..points.lastIndex.toFloat(),
            modifier=Modifier.semantics { contentDescription=label;stateDescription="$time · $detail" })
    }
    Text("$time · $detail")
    Text(t("میانه ","Median ")+ms(report.percentile(50))+t("   صدک ۹۵ ","   P95 ")+ms(report.percentile(95)))
    Text(t("بیشترین افت بسته در QUIC · ","Peak QUIC loss · ")+(loss?.let { digits("${it/100.0}%") } ?: "—"))
    Text(t("هر نقطه نشانهٔ وقفه است. صدک ۹۵ به ۲۰ نمونه نیاز دارد. از هر یک از پنج نشست اخیر، حداکثر ۶۰ بررسی در حافظه می‌ماند.",
        "Dots mark gaps. P95 needs 20 samples. Up to 60 checks per session stay in memory for the last five sessions."),
        style=MaterialTheme.typography.bodySmall)
    TextButton(onClick=clear){Text(t("پاک کردن گزارش‌ها","Clear reports"))}
}
