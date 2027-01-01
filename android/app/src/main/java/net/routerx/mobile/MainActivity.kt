package net.routerx.mobile

import android.app.Activity
import android.content.Intent
import android.net.VpnService
import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.SystemBarStyle
import androidx.activity.enableEdgeToEdge
import androidx.compose.foundation.background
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
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.LayoutDirection
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import kotlinx.coroutines.launch

private val separators = Regex("[\\s\u200c_-]+")
internal fun searchKey(value: String) = value.lowercase().replace(separators," ").trim()
    .replace('ي','ی').replace('ى','ی').replace('ك','ک')
    .map { it.digitToIntOrNull()?.digitToChar() ?: it }.joinToString("")

internal fun filterGames(games: List<GameChoice>, query: String): List<GameChoice> {
    val term = searchKey(query)
    if (term.isEmpty()) return games
    return games.filter { option ->
        listOf(option.game,option.region,option.pkg,option.search,option.signer.split(':').getOrNull(1).orEmpty())
            .any { searchKey(it).contains(term) }
    }
}

class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        // A repeat link can only select the subscription view. Never persist
        // the URI, account or payment result. Re-read the signed-in account.
        if(checkoutReturn(intent,BuildConfig.ACCOUNT_HOST)){
            getSharedPreferences("account_navigation",MODE_PRIVATE).edit().putInt("section",0).apply()
        }
        // Keep both system bars on the same ink backdrop after a modal closes.
        val bars=SystemBarStyle.dark(0xFF080B12.toInt())
        enableEdgeToEdge(statusBarStyle=bars,navigationBarStyle=bars)
        setContent {
            var fa by rememberSaveable { mutableStateOf(getPreferences(MODE_PRIVATE).getBoolean("fa",true)) }
            var light by rememberSaveable { mutableStateOf(displayPrefs().getBoolean("light",false)) }
            var slow by rememberSaveable { mutableStateOf(displayPrefs().getBoolean("slow",false)) }
            var details by rememberSaveable { mutableStateOf(false) }
            var compare by rememberSaveable { mutableStateOf(false) }
            var approval by remember { mutableStateOf<Pair<String,Boolean>?>(null) }
            val game = approval?.first
            val paired = approval?.second == true
            var syncStatus by remember { mutableIntStateOf(2) }
            var syncing by remember { mutableStateOf(true) }
            var needsSetup by remember { mutableStateOf(false) }
            var refresh by remember { mutableIntStateOf(0) }
            val scope = rememberCoroutineScope()
            var reservation by remember { mutableStateOf<String?>(null) }
            var confirming by remember { mutableStateOf<String?>(null) }
            var releaseFailed by remember { mutableStateOf(false) }
            var games by remember { mutableStateOf<List<GameChoice>>(emptyList()) }
            var choosing by remember { mutableStateOf(false) }
            var pending by remember { mutableStateOf<GameChoice?>(null) }
            var bookingFailed by remember { mutableStateOf(false) }
            var pairing by remember { mutableStateOf(false) }
            var exportFailed by remember { mutableStateOf(false) }
            val exportDevice = rememberLauncherForActivityResult(
                ActivityResultContracts.CreateDocument("application/octet-stream")
            ) { uri ->
                if (uri != null) scope.launch {
                    exportFailed = !withContext(Dispatchers.IO) {
                        runCatching {
                            val publicKey = DeviceKey.prepare(applicationContext)
                            requireNotNull(contentResolver.openOutputStream(uri)).use { it.write(publicKey) }
                        }.isSuccess
                    }
                }
            }
            val phase = Session.phase
            val running = phase != Phase.Idle && phase != Phase.Failed
            LaunchedEffect(phase,Session.game) {
                val pkg=Session.game
                if(phase==Phase.Forwarding && pkg!=null) {
                    val prefs=displayPrefs()
                    val prior=prefs.getString("recentGames","").orEmpty().split(',').filter { it.isNotBlank() }
                    prefs.edit().putString("recentGames",(listOf(pkg)+prior).distinct().take(6).joinToString(",")).apply()
                }
            }
            LaunchedEffect(refresh,phase) {
                if (!running) {
                    syncing=true
                    confirming=null
                    reservation=null
                    games=emptyList()
                    pending=null
                    choosing=false
                    // Draw the actual Home controls before loading JNI and accessing
                    // AndroidKeyStore. Approval stays unavailable throughout this check.
                    if (refresh==0 && approval==null) withFrameNanos { }
                    val (status,missingLeaf)=withContext(Dispatchers.IO) {
                        val result=Signed.sync(applicationContext)
                        result to !java.io.File(applicationContext.gameHome(),"leaf.der").exists()
                    }
                    needsSetup=missingLeaf
                    syncStatus=status
                    if (syncStatus==0) {
                        val options=withContext(Dispatchers.IO) { Signed.choices(applicationContext) }
                        if (options==null) syncStatus=-1 else games=options
                    }
                    if (syncStatus==1) reservation=Signed.reference()
                }
                approval = withContext(Dispatchers.IO) {
                    if (!running && syncStatus<=0) null
                    else Signed.installed(applicationContext)?.split(' ')?.let { it[1] to (it[0]=="routerx/android/2") }
                }
                syncing=false
            }
            // Save only the opaque approval ID across system permission UI.
            // A lost request must never fall back to another assignment.
            var request by rememberSaveable { mutableStateOf<String?>(null) }
            var cancelled by rememberSaveable { mutableStateOf(false) }
            fun finishConsent(granted: Boolean) {
                val id=request ?: return
                request=null
                cancelled=!granted
                if (granted && !running) {
                    val service=Intent(this@MainActivity,GameService::class.java)
                        .setAction(GameService.START)
                        .putExtra("compare",id.isEmpty() && compare)
                    if (id.isNotEmpty()) service.putExtra("choice",id)
                    runCatching { checkNotNull(startForegroundService(service)) }
                        .onFailure { Session.phase=Phase.Failed }
                }
                compare=false
            }
            val consent = rememberLauncherForActivityResult(ActivityResultContracts.StartActivityForResult()) {
                finishConsent(it.resultCode == Activity.RESULT_OK)
            }
            fun initiate(id: String) {
                if (request!=null || running) return
                cancelled=false
                bookingFailed=false
                request=id
                runCatching {
                    VpnService.prepare(this@MainActivity)?.let { consent.launch(it) } ?: finishConsent(true)
                }.onFailure { request=null; compare=false; Session.phase=Phase.Failed }
            }
            fun tr(persian: String, english: String) = if (fa) persian else english
            fun categories(option: GameChoice) = when(option.secondary) {
                "voice" -> tr("بازی و گفت‌وگوی صوتی","Gameplay and voice")
                "authentication" -> tr("بازی و احراز هویت","Gameplay and authentication")
                "matchmaking" -> tr("بازی و حریف‌یابی","Gameplay and matchmaking")
                else -> tr("بازی","Gameplay")
            }
            CompositionLocalProvider(LocalLayoutDirection provides if(fa) LayoutDirection.Rtl else LayoutDirection.Ltr) {
                val colors=remember(light) { frameColors(light) }
                MaterialTheme(colorScheme=colors,typography=remember(fa){frameType(fa)}) {
                    val choice=pending
                    if (pairing && !running && !syncing) PhoneSetup(fa) { success ->
                        pairing = false
                        if (success) refresh++
                    }
                    if (choosing && !syncing && !running && games.isNotEmpty()) {
                        var query by remember(games) { mutableStateOf("") }
                        val results = remember(games,query) {
                            filterGames(games,query)
                        }
                        AlertDialog(
                            onDismissRequest={choosing=false},
                            title={Text(tr("انتخاب بازی و منطقه","Choose game and region"))},
                            text={
                                Column(Modifier.verticalScroll(rememberScrollState())) {
                                    OutlinedTextField(value=query,onValueChange={query=it.take(96)},
                                        singleLine=true,modifier=Modifier.fillMaxWidth(),
                                        label={Text(tr("جست‌وجوی بازی یا منطقه","Search games or regions"))})
                                    if (results.isEmpty()) Text(tr("نتیجه‌ای پیدا نشد.","No matches."))
                                    results.forEach { option ->
                                        OutlinedButton(modifier=Modifier.fillMaxWidth(),onClick={pending=option;choosing=false}) {
                                            Column {
                                                Text("${option.game} · ${option.region}")
                                                Text(option.pkg,style=MaterialTheme.typography.bodySmall)
                                                option.signer.split(':').getOrNull(1)?.let { version ->
                                                    Text(tr("نسخه","Version")+" "+version,style=MaterialTheme.typography.bodySmall)
                                                }
                                                Text(categories(option),style=MaterialTheme.typography.bodySmall)
                                            }
                                        }
                                    }
                                }
                            },
                            confirmButton={TextButton(onClick={choosing=false}) { Text(tr("انصراف","Cancel")) }}
                        )
                    }
                    if (choice!=null && !syncing && !running && choice in games) {
                        AlertDialog(
                            onDismissRequest={pending=null},
                            title={Text("${choice.game} · ${choice.region}")},
                            text={
                                Column(Modifier.verticalScroll(rememberScrollState())) {
                                    Text(choice.pkg,style=MaterialTheme.typography.bodyMedium.copy(
                                        textDirection=androidx.compose.ui.text.style.TextDirection.Ltr))
                                    Text(categories(choice))
                                    Text(tr("اتصال خودکار یک جایگاه از اشتراک رزرو می‌کند و آن را هنگام بازی تمدید می‌کند. رزرو جداگانه تا دو دقیقه معتبر است.",
                                        "Auto reserves a subscription seat and renews it during play. Reserve only to hold a seat for up to two minutes."))
                                }
                            },
                            dismissButton={TextButton(onClick={pending=null}) { Text(tr("انصراف","Cancel")) }},
                            confirmButton={Column {
                                Button(onClick={ pending=null; initiate(choice.id) }) {
                                    Text(tr("اتصال خودکار","Auto connect"))
                                }
                                TextButton(onClick={
                                    pending=null
                                    syncing=true
                                    scope.launch {
                                        bookingFailed=!withContext(Dispatchers.IO) { Signed.reserve(applicationContext,choice) }
                                        refresh++
                                    }
                                }) { Text(tr("رزرو جایگاه","Reserve seat")) }
                            }}
                        )
                    }
                    val selected=confirming
                    if (selected!=null && selected==reservation && !running && !syncing) {
                        AlertDialog(
                            onDismissRequest={confirming=null},
                            title={Text(tr("آزاد کردن ظرفیت بازی؟","Release this seat?"))},
                            text={Text(tr("مسیرهای این بازی بسته می‌شوند. برای بازی دوباره باید اتصال جدیدی درخواست کنید. اشتراک شما باقی می‌ماند.",
                                "This ends the game reservation. You will need a new assignment to play again. Your subscription stays active."))},
                            dismissButton={TextButton(onClick={confirming=null}) { Text(tr("انصراف","Cancel")) }},
                            confirmButton={TextButton(onClick={
                                confirming=null
                                syncing=true
                                releaseFailed=false
                                scope.launch {
                                    val result=withContext(Dispatchers.IO) {
                                        runCatching { Signed.release(applicationContext.gameHome().absolutePath,selected) }.getOrDefault(-1)
                                    }
                                    releaseFailed=result!=1
                                    refresh++
                                }
                            }) { Text(tr("تأیید آزادسازی","Confirm release")) }}
                        )
                    }
                    if(details) Details(fa,light,slow,paired,
                        { light=it; displayPrefs().edit().putBoolean("light",it).apply() },
                        { slow=it; displayPrefs().edit().putBoolean("slow",it).apply() },
                        { details=false })
                    val unconfigured = !running && !syncing && game == null && needsSetup
                    FrameShell(fa,games,running,{ pending=it },account={
                        Text(when {
                            syncing -> tr("در حال بررسی…","Checking…")
                            running -> tr("نشست بازی در حال اجراست.","Game session in progress.")
                            reservation!=null -> tr("یک جایگاه رزرو شده است.","One seat reserved.")
                            unconfigured -> tr("این گوشی هنوز اضافه نشده است.","This phone has not been added.")
                            syncStatus<0 -> tr("وضعیت دستگاه تأیید نشد.","Device status unverified.")
                            else -> tr("جایگاه رزروشده‌ای برای این گوشی پیدا نشد.","No seat reservation found for this phone.")
                        })
                        if(unconfigured) Button(onClick={pairing=true}) { Text(tr("افزودن گوشی","Add this phone")) }
                        if(!unconfigured && !running && !syncing && java.io.File(filesDir,"personal").isDirectory)
                            OutlinedButton(onClick={pairing=true}) { Text(tr("تمدید گواهی گوشی","Renew phone certificate")) }
                        if(reservation!=null && !running && !syncing) OutlinedButton(onClick={confirming=reservation}) {
                            Text(tr("آزادسازی ظرفیت","Release seat"))
                        }
                            if (unconfigured) {
                                OutlinedButton(onClick={ exportDevice.launch("routerx-device.spki") },
                                    modifier=Modifier.fillMaxWidth().heightIn(min=48.dp)) {
                                    Text(tr("ذخیره کلید عمومی دستگاه","Save device public key"))
                                }
                                Text(if (exportFailed) tr("ذخیره کلید انجام نشد.","Could not save your public key.")
                                    else tr("کلید عمومی را فقط به مدیر سرویس بدهید تا گواهی دستگاه صادر شود.",
                                        "Share this public key only with your provider to request a device certificate."))
                            }
                    },language={
                        fa=!fa
                        getPreferences(MODE_PRIVATE).edit().putBoolean("fa",fa).apply()
                    },details={details=true}) {
                            val window=androidx.compose.ui.platform.LocalConfiguration.current
                            val wideSetup=unconfigured && window.screenWidthDp>=540 &&
                                window.screenHeightDp<480
                            if(wideSetup) {
                                Row(Modifier.fillMaxWidth(),horizontalArrangement=Arrangement.spacedBy(16.dp),
                                    verticalAlignment=Alignment.CenterVertically) {
                                    Box(Modifier.weight(3f)) { RouteCard(phase,null,fa) }
                                    Button(onClick={pairing=true},modifier=Modifier.weight(2f).heightIn(min=56.dp)) {
                                        Text(tr("افزودن گوشی","Add this phone"))
                                    }
                                }
                            } else RouteCard(phase,Session.game ?: game,fa)
                            if (cancelled && !running) Text(tr("اتصال لغو شد","Connection cancelled"))
                            if(running) {
                                Measurements(fa)
                                RouteWarning(fa,Session.expired,Session.reports.firstOrNull())
                            }
                            else IdleRouteSummary(
                                tr("رفت‌وبرگشت رله","Relay RTT") to
                                    (Session.traffic?.let { reading("${it.relayMicros/1000.0} ms",fa) } ?: "—"),
                                tr("منطقه","Region") to
                                    (games.map { it.region }.distinct().singleOrNull() ?: tr("نامشخص","N/A")),
                                tr("مسیر","Route") to
                                    (if(game!=null) tr("تأییدشده","Verified") else tr("ندارد","None"))
                            )
                            if (!running && game!=null && !displayPrefs().getBoolean("onDemand",false)) {
                                if(compare) Text(tr("در بازی‌های پشتیبانی‌شده، سرور بازی نشانی مستقیم شما را می‌بیند.","Supported games see your direct address during comparison."),style=MaterialTheme.typography.bodySmall)
                                TextButton(onClick={compare=!compare}) {
                                    Text(if(compare) tr("لغو مقایسه با اتصال مستقیم","Cancel direct comparison")
                                         else tr("مقایسه با اتصال مستقیم در صورت پشتیبانی","Compare with direct if supported"))
                                }
                            }
                            if (running) Session.comparison?.let { values ->
                                val choice=when(recommendation(values)){
                                    1L->tr("رله فعلی","Current relay")
                                    2L->tr("رله دوم","Alternate relay")
                                    0L->tr("مستقیم","Direct")
                                    else->tr("دادهٔ ناکافی","Insufficient evidence")
                                }
                                fun ms(us:Long)=if(us<0) "—" else if(us<1000) reading("<1 ms",fa) else reading("${us/1000} ms",fa)
                                Text(tr("پیشنهاد برای بازی بعدی","Next match")+" · "+choice)
                                Text(tr("رفت‌وبرگشت مستقیم بازی","Direct game RTT")+" "+ms(values[1])+
                                    " · "+tr("از طریق رله","Routed game RTT")+" "+ms(values[2]))
                                if(values[3]>=0) Text(tr("رله دوم","Alternate RTT")+" "+ms(values[3]))
                                Text(tr("پاسخ بازی","Session response")+" "+ms(values[4]))
                            }
                            if (unconfigured && !wideSetup) Button(shape=androidx.compose.foundation.shape.RoundedCornerShape(28.dp),onClick={ pairing=true },
                                modifier=Modifier.fillMaxWidth().heightIn(min=56.dp)) {
                                Text(tr("افزودن گوشی","Add this phone"))
                            }
                            if (running || syncStatus!=0) Button(shape=androidx.compose.foundation.shape.RoundedCornerShape(28.dp),modifier=Modifier.fillMaxWidth().heightIn(min=56.dp),enabled=running||(!syncing&&game!=null),onClick={
                                if(running) startService(Intent(this@MainActivity,GameService::class.java).setAction(GameService.STOP))
                                else initiate("")
                            }) { Text(if(running) tr("قطع اتصال","Disconnect") else tr("اتصال بازی","Boost game")) }
                            if (phase == Phase.Forwarding) OutlinedButton(
                                onClick={ Session.refresh.set(true) },
                                modifier=Modifier.fillMaxWidth().heightIn(min=48.dp)
                            ) { Text(tr("نوسازی مسیر","Refresh path")) }
                            if (!running) Row(Modifier.fillMaxWidth(),horizontalArrangement=Arrangement.spacedBy(8.dp)) {
                                TextButton(enabled=!syncing,onClick={releaseFailed=false;bookingFailed=false;refresh++},modifier=Modifier.weight(1f).heightIn(min=48.dp),contentPadding=PaddingValues(horizontal=4.dp)) {
                                    Text(tr("بررسی دوباره","Check again"))
                                }
                                if (games.isNotEmpty()) Button(enabled=!syncing,onClick={choosing=true},modifier=Modifier.weight(1f).heightIn(min=48.dp),contentPadding=PaddingValues(horizontal=4.dp)) {
                                    Text(tr("انتخاب بازی","Choose game"))
                                }
                                if (reservation!=null) TextButton(enabled=!syncing,onClick={confirming=reservation},modifier=Modifier.weight(1f).heightIn(min=48.dp),contentPadding=PaddingValues(horizontal=4.dp)) {
                                    Text(tr("آزادسازی ظرفیت","Release seat"))
                                }
                            }
                            if (!running && bookingFailed && !syncing && syncStatus!=1) Text(
                                tr("رزرو تأیید نشد. مجوز و ظرفیت اشتراک را بررسی کنید.","Reservation unconfirmed. Check approval and available seats."),
                                color=MaterialTheme.colorScheme.error
                            )
                            if (!running && releaseFailed && !syncing) Text(
                                tr("آزادسازی تأیید نشد. وضعیت اتصال را دوباره بررسی کنید.","Release was not confirmed. Check the current assignment again."),
                                color=MaterialTheme.colorScheme.error
                            )
                            if(!unconfigured || syncStatus<0) Text(when {
                                phase==Phase.Connecting -> tr("در انتظار تأیید مسیر بازی","Waiting for route verification")
                                syncing && !running -> tr("در حال دریافت پروفایل بازی…","Checking for a game profile…")
                                !running && syncStatus<0 -> tr("دریافت پروفایل تأییدشده ممکن نشد.","Could not verify the current game profile.")
                                !running && syncStatus==0 -> tr("برای این دستگاه اتصال فعالی ثبت نشده است.","No game session is assigned to this device.")
                                paired -> tr("فقط دو مقصد تأییدشدهٔ بازی از تونل می‌گذرند.","Only the two approved game destinations use this tunnel.")
                                game != null -> tr("فقط مقصد تأییدشدهٔ بازی از تونل می‌گذرد.","Only the approved game destination uses this tunnel.")
                                else -> tr("برای اتصال، بازی باید پروفایل معتبر داشته باشد.","A verified game profile is required to connect.")
                            })
                            if (!running && !syncing && syncStatus==0 && games.isEmpty()) Text(
                                tr("در بخش دستگاه‌های حساب، شروع بازی را تأیید کنید و سپس «بررسی دوباره» را بزنید.",
                                    "Approve this phone under Devices, then tap Check again.")
                            )
                    }
                }
            }
        }
    }
}

@Composable
internal fun IdleRouteSummary(vararg fields: Pair<String,String>) {
    BoxWithConstraints(Modifier.fillMaxWidth()) {
        val stacked = maxWidth < 324.dp * LocalDensity.current.fontScale
        if (stacked) {
            Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                fields.forEach { (label, value) ->
                    Row(Modifier.fillMaxWidth().semantics(mergeDescendants = true) {},
                        horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                        Text(label, Modifier.weight(1f), style = MaterialTheme.typography.bodySmall)
                        Text(value, Modifier.weight(1f))
                    }
                }
            }
        } else {
            Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                fields.forEach { (label, value) ->
                    Column(Modifier.weight(1f).semantics(mergeDescendants = true) {}) {
                        Text(label, style = MaterialTheme.typography.bodySmall)
                        Text(value)
                    }
                }
            }
        }
    }
}
