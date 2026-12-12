package net.routerx.mobile

import android.app.Activity
import android.content.Intent
import android.net.VpnService
import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.compose.setContent
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalLayoutDirection
import androidx.compose.ui.unit.LayoutDirection
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext

class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContent {
            var fa by rememberSaveable { mutableStateOf(getPreferences(MODE_PRIVATE).getBoolean("fa",true)) }
            var game by remember { mutableStateOf<String?>(null) }
            var refresh by remember { mutableIntStateOf(0) }
            val phase = Session.phase
            val running = phase != Phase.Idle && phase != Phase.Failed
            LaunchedEffect(refresh,phase) {
                game = withContext(Dispatchers.IO) { Signed.installed(applicationContext)?.split(' ')?.get(1) }
            }
            fun connect() {
                startForegroundService(Intent(this@MainActivity,GameService::class.java).setAction(GameService.START))
            }
            val consent = rememberLauncherForActivityResult(ActivityResultContracts.StartActivityForResult()) {
                if (it.resultCode == Activity.RESULT_OK) connect()
            }
            fun tr(persian: String, english: String) = if (fa) persian else english
            CompositionLocalProvider(LocalLayoutDirection provides if(fa) LayoutDirection.Rtl else LayoutDirection.Ltr) {
                MaterialTheme(colorScheme=darkColorScheme(primary=Color(0xFF44E8F4),surface=Color(0xFF080B12))) {
                    Surface(Modifier.fillMaxSize()) {
                        Column(Modifier.safeDrawingPadding().verticalScroll(rememberScrollState()).padding(24.dp),
                            verticalArrangement=Arrangement.spacedBy(20.dp)) {
                            Row(Modifier.fillMaxWidth(),horizontalArrangement=Arrangement.SpaceBetween,verticalAlignment=Alignment.CenterVertically) {
                                Text("ROUTERX",style=MaterialTheme.typography.headlineSmall,color=MaterialTheme.colorScheme.primary)
                                TextButton(onClick={
                                    fa=!fa
                                    getPreferences(MODE_PRIVATE).edit().putBoolean("fa",fa).apply()
                                }) { Text(tr("English","فارسی")) }
                            }
                            Spacer(Modifier.height(32.dp))
                            Text(tr("مسیر بازی","Game routing"),style=MaterialTheme.typography.displaySmall)
                            Card(Modifier.fillMaxWidth()) {
                                Column(Modifier.padding(20.dp), verticalArrangement=Arrangement.spacedBy(12.dp)) {
                                    Text(when(phase){
                                        Phase.Idle -> tr("غیرفعال","Inactive")
                                        Phase.Connecting -> tr("در حال اتصال","Connecting")
                                        Phase.Waiting -> tr("در انتظار ترافیک بازی","Waiting for game traffic")
                                        Phase.Forwarding -> tr("ارسال و دریافت تأیید شد","Traffic confirmed")
                                        Phase.Failed -> tr("اتصال ناموفق بود","Connection failed")
                                    },style=MaterialTheme.typography.headlineSmall)
                                    Text(game ?: tr("برای بازی‌های نصب‌شده پروفایل معتبر پیدا نشد.","No valid profile for an installed game."))
                                }
                            }
                            Button(modifier=Modifier.fillMaxWidth(),enabled=running||game!=null,onClick={
                                if(running) startService(Intent(this@MainActivity,GameService::class.java).setAction(GameService.STOP))
                                else VpnService.prepare(this@MainActivity)?.let { consent.launch(it) } ?: connect()
                            }) { Text(if(running) tr("قطع اتصال","Disconnect") else tr("اتصال بازی","Boost game")) }
                            OutlinedButton(onClick={refresh++},enabled=!running,modifier=Modifier.fillMaxWidth()) {
                                Text(tr("بررسی دوباره","Check again"))
                            }
                            Text(tr("فقط بازی تأییدشده و مقصد مشخص آن وارد مسیر بازی می‌شوند.","Only the approved game and its designated destination enter the tunnel."))
                        }
                    }
                }
            }
        }
    }
}

