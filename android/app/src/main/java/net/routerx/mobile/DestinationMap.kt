package net.routerx.mobile

import android.animation.ValueAnimator
import android.os.PowerManager
import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.FastOutSlowInEasing
import androidx.compose.animation.core.tween
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.selection.selectableGroup
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.*
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalWindowInfo
import androidx.compose.ui.semantics.*
import androidx.compose.ui.unit.LayoutDirection
import androidx.compose.ui.unit.dp

data class Packets(val sent:Long,val received:Long)

internal fun destinationTraffic(micros:Long,delta:Long,loss:Long,count:Long,source:Long,slots:List<Packets>):Traffic? {
    if(count !in 1L..4L || source !in 0L until count || slots.size!=4) return null
    if(micros<0 || delta < -1 || loss !in -1L..10000L) return null
    if(slots.any { it.sent !in 0L..Long.MAX_VALUE/4 || it.received !in 0L..Long.MAX_VALUE/4 }) return null
    if(slots.drop(count.toInt()).any { it.sent!=0L || it.received!=0L }) return null
    val rows=slots.take(count.toInt())
    return Traffic(micros,rows.sumOf { it.sent },rows.sumOf { it.received },delta,loss,
        rows.getOrNull(1)?.sent ?: 0L,rows.getOrNull(1)?.received ?: 0L,rows,source.toInt())
}

// One short status change. No timer, frame loop or animation on a traffic update.
@Composable
internal fun PhaseTrace(phase:Phase,ink:Color,modifier:Modifier) {
    if(phase==Phase.Idle) return
    val focus=LocalWindowInfo.current.isWindowFocused
    val context=LocalContext.current
    val reveal=remember { Animatable(1f) }
    LaunchedEffect(phase,focus) {
        if(focus && phase!=Phase.Forwarding && ValueAnimator.areAnimatorsEnabled() &&
            context.getSystemService(PowerManager::class.java)?.isPowerSaveMode==false &&
            !context.displayPrefs().getBoolean("slow",false)) {
            reveal.snapTo(0f)
            reveal.animateTo(1f,tween(260,easing=FastOutSlowInEasing))
        } else reveal.snapTo(1f)
    }
    Canvas(modifier) {
        val step=size.width/3
        val gap=3.dp.toPx()
        val reached=when(phase){ Phase.Connecting->1; Phase.Waiting->2; Phase.Forwarding->3; else->0 }
        repeat(3) { i ->
            val start=if(layoutDirection==LayoutDirection.Rtl)size.width-i*step else i*step
            val delta=if(layoutDirection==LayoutDirection.Rtl)gap-step else step-gap
            val y=center.y
            drawLine(ink.copy(alpha=0.24f),Offset(start,y),Offset(start+delta,y),2.dp.toPx())
            if(i<reached || phase==Phase.Failed) {
                val amount=if(i==reached-1 || phase==Phase.Failed)reveal.value else 1f
                drawLine(ink,Offset(start,y),Offset(start+delta*amount,y),2.dp.toPx())
            }
        }
    }
}

@Composable
internal fun DestinationMap(sample:Traffic,fa:Boolean) {
    val rows=sample.destinations
    if(sample.measured !in rows.indices) return
    var choice by remember(rows.size) { mutableIntStateOf(-1) }
    val selected=if(choice in rows.indices)choice else sample.measured
    val packets=rows[selected]
    fun t(p:String,e:String)=if(fa)p else e
    fun name(i:Int)=t("مقصد ","Destination ")+reading((i+1).toString(),fa)
    val palette=MaterialTheme.colorScheme
    Row(Modifier.fillMaxWidth().height(IntrinsicSize.Min),verticalAlignment=Alignment.CenterVertically) {
        Canvas(Modifier.weight(0.32f).fillMaxHeight()) {
            val rtl=layoutDirection==LayoutDirection.Rtl
            fun x(portion:Float)=size.width*if(rtl)1f-portion else portion
            val y=center.y
            val stroke=2.dp.toPx()
            for(i in rows.indices) {
                val target=(i+0.5f)*size.height/rows.size
                val line=Path().apply {
                    moveTo(x(.14f),y)
                    cubicTo(x(.56f),y,x(.5f),target,x(.9f),target)
                }
                val color=if(i==selected)palette.primary else palette.onSurfaceVariant
                drawPath(line,color,style=Stroke(if(i==selected)stroke else stroke/2))
                drawCircle(color,if(i==selected)stroke*2 else stroke,Offset(x(.9f),target))
            }
            drawCircle(palette.surface,stroke*4,Offset(x(.14f),y))
            drawCircle(palette.primary,stroke*4,Offset(x(.14f),y),style=Stroke(stroke))
            drawCircle(palette.primary,stroke,Offset(x(.14f),y))
        }
        Column(Modifier.weight(.68f).heightIn(min=(56*rows.size).dp).selectableGroup()) {
            rows.indices.forEach { i ->
                Row(Modifier.fillMaxWidth().weight(1f).heightIn(min=56.dp).selectable(
                    selected=i==selected,role=Role.RadioButton,onClick={choice=i}
                ).padding(horizontal=4.dp),verticalAlignment=Alignment.CenterVertically) {
                    RadioButton(selected=i==selected,onClick=null)
                    Spacer(Modifier.width(6.dp))
                    Text(name(i),style=MaterialTheme.typography.titleSmall)
                }
            }
        }
    }
    Text(name(selected)+t(" · ارسال و دریافت "," · Sent / received ")+
        reading("${packets.sent} / ${packets.received}",fa),
        style=MaterialTheme.typography.bodyMedium)
    Text(t("انتخاب مقصد فقط برای مشاهده است. زمان رله برای این مقصد اندازه‌گیری شد: ",
        "Inspection only. Relay timing comes from ")+name(sample.measured),
        style=MaterialTheme.typography.bodySmall)
}
