package net.routerx.mobile

import android.content.Context
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.selection.toggleable
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.style.TextDirection
import androidx.compose.ui.unit.dp
import java.util.Locale

internal fun Context.displayPrefs() = getSharedPreferences("display",Context.MODE_PRIVATE)

@Composable
private fun Choice(label:String,checked:Boolean,set:(Boolean)->Unit) {
    Row(Modifier.fillMaxWidth().heightIn(min=52.dp)
        .toggleable(value=checked,role=Role.Switch,onValueChange=set),
        verticalAlignment=Alignment.CenterVertically,horizontalArrangement=Arrangement.spacedBy(12.dp)) {
        Text(label,Modifier.weight(1f))
        Switch(checked,null)
    }
}

@Composable
fun Details(fa:Boolean,light:Boolean,slow:Boolean,theme:(Boolean)->Unit,pace:(Boolean)->Unit,close:()->Unit) {
    fun tr(persian:String,english:String) = if(fa)persian else english
    val prefs=androidx.compose.ui.platform.LocalContext.current.displayPrefs()
    var saver by remember { mutableStateOf(prefs.getBoolean("onDemand",false)) }
    val current=Session.traffic
    val delta=current?.changeMicros?.takeIf{it>=0}?.let{String.format(Locale.ROOT,"%.2f ms",it/1000.0)}?:"—"
    val lost=current?.lossBasisPoints?.takeIf{it in 0L..10000L}?.let{String.format(Locale.ROOT,"%.2f%%",it/100.0)}?:"—"
    AlertDialog(
        onDismissRequest=close,
        title={ Text(tr("جزئیات اتصال","Connection details")) },
        text={
            Column(Modifier.fillMaxWidth().verticalScroll(rememberScrollState()),
                verticalArrangement=Arrangement.spacedBy(8.dp)) {
                listOf(tr("تغییر زمان رفت‌وبرگشت","RTT change") to delta,
                    tr("اتلاف بسته‌های QUIC","QUIC loss") to lost).forEach { (name,value) ->
                    Row(Modifier.fillMaxWidth(),horizontalArrangement=Arrangement.spacedBy(10.dp)) {
                        Text(name,Modifier.weight(1f))
                        Text(value,style=MaterialTheme.typography.titleMedium.copy(textDirection=TextDirection.Ltr))
                    }
                }
                Text(tr("این داده‌ها مربوط به ارتباط با رله هستند. پینگ سرور بازی جداست.",
                    "These measurements cover the relay connection. Game server latency can differ."),
                    style=MaterialTheme.typography.bodySmall)
                HorizontalDivider()
                Choice(tr("پوسته روشن","Light theme"),light,theme)
                Choice(tr("کاهش مصرف داده","Data saver"),saver) {
                    saver=it
                    prefs.edit().putBoolean("onDemand",it).apply()
                }
                if(saver) Text(tr("اتصال بعدی با یک کانال آغاز می‌شود. باز کردن کانال‌های بیشتر ممکن است کمی طول بکشد.",
                    "Next session starts with one connection. Additional connections may take a moment to open."),
                    style=MaterialTheme.typography.bodySmall)
                Choice(tr("به‌روزرسانی کم‌مصرف","Slower refresh"),slow,pace)
                Text(if(slow) tr("آمار هر پنج ثانیه به‌روز می‌شود.","Statistics update every five seconds.")
                    else tr("آمار هر ثانیه به‌روز می‌شود.","Statistics update every second."),
                    style=MaterialTheme.typography.bodySmall)
            }
        },
        confirmButton={ TextButton(onClick=close){ Text(tr("بستن","Done")) } }
    )
}
