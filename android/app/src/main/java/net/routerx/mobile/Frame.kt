package net.routerx.mobile

import android.content.Intent
import android.provider.Settings
import androidx.activity.compose.BackHandler

import androidx.compose.foundation.*
import androidx.compose.foundation.selection.selectableGroup
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.foundation.lazy.grid.*
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.*
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.semantics.*
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.*
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext

internal fun frameColors(light:Boolean) = if(light) lightColorScheme(
    secondaryContainer=Color(0xFF191A18),onSecondaryContainer=Color.White,
    primary=Color(0xFF873C05), onPrimary=Color.White, surface=Color(0xFFF8F6F1),
    onSurface=Color(0xFF191A18), surfaceVariant=Color.White, onSurfaceVariant=Color(0xFF575952),
    outlineVariant=Color(0xFFCECEC7), surfaceContainerHigh=Color.White
) else darkColorScheme(
    secondaryContainer=Color(0xFFF7F6F2),onSecondaryContainer=Color(0xFF191A18),
    primary=Color(0xFFFFBE52), onPrimary=Color(0xFF19160F), surface=Color(0xFF151615),
    onSurface=Color(0xFFF7F6F2), surfaceVariant=Color(0xFF222320), onSurfaceVariant=Color(0xFFBCBDB6),
    outlineVariant=Color(0xFF393A37), surfaceContainerHigh=Color(0xFF222320)
)

@Composable
private fun FrameGlyph(index:Int, tint:Color) {
    Canvas(Modifier.size(24.dp)) {
        val u=size.width/24
        val factor=size.width/40
        fun line(x:Int,y:Int,a:Int,b:Int) = drawLine(tint,Offset(x*u,y*u),Offset(a*u,b*u),1.8f*u,StrokeCap.Round)
        when(index) {
            0 -> { line(2,11,12,3); line(12,3,22,11); line(5,9,5,21); line(5,21,19,21); line(19,21,19,9); line(12,16,12,21) }
            1 -> {
                line(4,6,20,6); line(4,6,1,18); line(20,6,23,18)
                line(1,18,4,19); line(23,18,20,19); line(4,19,8,15); line(20,19,16,15)
                line(8,15,16,15); line(6,11,10,11); line(8,9,8,13)
                drawCircle(tint,u,Offset(15*u,11*u)); drawCircle(tint,u,Offset(18*u,10*u))
            }
            2 -> {
                line(5,12,10,12); line(10,6,10,18); line(10,6,18,6); line(10,18,18,18)
                for(p in listOf(Offset(3*u,12*u),Offset(20*u,6*u),Offset(20*u,18*u))) drawCircle(tint,2*u,p,style=Stroke(1.7f*u))
            }
            3 -> { line(2,13,7,13); line(7,13,10,5); line(10,5,14,19); line(14,19,17,11); line(17,11,22,11) }
            4 -> for(y in listOf(6,12,18)) line(3,y,21,y)
            else -> drawPath(Path().apply {
                moveTo(2f,6f); lineTo(25f,6f); lineTo(7f,34f); lineTo(0f,34f)
                lineTo(12f,14f); lineTo(2f,14f); close()
                moveTo(30f,6f); lineTo(39f,6f); lineTo(29f,21f); lineTo(38f,34f)
                lineTo(27f,34f); lineTo(19f,22f); close()
                transform(Matrix().apply { scale(factor,factor) })
            },tint)
        }
    }
}

@Composable
internal fun FrameShell(
    fa:Boolean, games:List<GameChoice>, running:Boolean, choose:(GameChoice)->Unit,
    account:@Composable ()->Unit, language:()->Unit, details:()->Unit, home:@Composable ColumnScope.()->Unit
) {
    val context=LocalContext.current
    fun t(p:String,e:String)=if(fa)p else e
    // Discard the dialog and its inputs on any managed policy transition.
    var policyEpoch by remember(context) { mutableIntStateOf(0) }
    DisposableEffect(context) {
        val receiver = object : android.content.BroadcastReceiver() {
            override fun onReceive(c:android.content.Context, intent:Intent) {
                if (intent.action == Intent.ACTION_APPLICATION_RESTRICTIONS_CHANGED) policyEpoch++
            }
        }
        context.registerReceiver(receiver, android.content.IntentFilter(Intent.ACTION_APPLICATION_RESTRICTIONS_CHANGED))
        onDispose { context.unregisterReceiver(receiver) }
    }
    val session=remember(context,policyEpoch) { lazy { PlayerSession(context) } }
    val recent by produceState(emptyList<String>(),context,Session.phase,Session.game) {
        value=withContext(Dispatchers.IO) {
            context.displayPrefs().getString("recentGames","").orEmpty().split(',').filter { it.isNotBlank() }
        }
    }
    val labels=listOf(t("خانه","Home"),t("کتابخانه","Library"),t("چندمسیره","Multipath"),t("شبکه","Network"),t("منو","Menu"))
    var page by rememberSaveable { mutableIntStateOf(0) }
    var section by rememberSaveable { mutableIntStateOf(0) }
    val colors=MaterialTheme.colorScheme
    val player by key(session) {
        produceState<PlayerSession?>(null,page==3 || page==4) {
            if (page==3 || page==4) value=withContext(Dispatchers.IO) { session.value }
        }
    }
    val managedApproval=player?.let { rememberPhoneApproval(it) }
    CompositionLocalProvider(LocalPhoneApproval provides managedApproval) {
    BackHandler(page!=0) { if(section!=0) section=0 else page=0 }
    Surface(Modifier.fillMaxSize().background(Color(0xFF151615)).safeDrawingPadding()) {
        Column(Modifier.imePadding()) {
            Row(Modifier.fillMaxWidth().padding(horizontal=16.dp),verticalAlignment=Alignment.CenterVertically) {
                FrameGlyph(5,colors.primary)
                if(LocalDensity.current.fontScale>1.3f && androidx.compose.ui.platform.LocalConfiguration.current.screenWidthDp<400) {
                    Spacer(Modifier.weight(1f).semantics { contentDescription="RouterX" })
                } else Text("RouterX",
                    Modifier.weight(1f).padding(horizontal=8.dp).semantics { heading() },
                    style=MaterialTheme.typography.titleMedium,fontWeight=FontWeight.Bold,
                    fontSize=with(LocalDensity.current){17.dp.toSp()},maxLines=1)
                TextButton(onClick=details,contentPadding=PaddingValues(4.dp)) { Text(t("جزئیات","Details")) }
                TextButton(onClick=language,contentPadding=PaddingValues(4.dp)) { Text(t("English","فارسی")) }
                IconButton(onClick={page=4;section=1},modifier=Modifier.semantics { contentDescription=t("حساب","Account") }) {
                    Canvas(Modifier.size(24.dp)) {
                        val u=size.width/24
                        drawCircle(colors.onSurface,4*u,Offset(12*u,7*u),style=Stroke(1.7f*u))
                        drawArc(colors.onSurface,180f,180f,false,Offset(4*u,14*u),androidx.compose.ui.geometry.Size(16*u,14*u),style=Stroke(1.7f*u))
                    }
                }
            }
            if(managedApproval?.status=="approved"){
                TextButton(onClick={page=4;section=1},modifier=Modifier.semantics { liveRegion=LiveRegionMode.Polite }){
                    Text(t("گوشی تأیید شد. برای نصب به حساب بازیکن بروید.","Phone approved. Open Player account to install."))
                }
            }
            Box(Modifier.weight(1f).fillMaxWidth().semantics { paneTitle=labels[page] },contentAlignment=Alignment.TopCenter) {
                if(page==1) Library(fa,games,running) { page=0; choose(it) }
                else key(page,section) {
                    Column(Modifier.widthIn(max=760.dp).fillMaxWidth().verticalScroll(rememberScrollState()).padding(horizontal=16.dp,vertical=6.dp),
                        verticalArrangement=Arrangement.spacedBy(8.dp)) {
                        if(page!=0) Text(labels[page],Modifier.semantics { heading() },style=MaterialTheme.typography.headlineSmall)
                        when(page) {
                            0 -> {
                                home()
                                if(recent.isNotEmpty()) {
                                    Text(t("بازی‌های اخیر","Recent games"),fontWeight=FontWeight.Bold)
                                    LazyRow(horizontalArrangement=Arrangement.spacedBy(12.dp)) {
                                        items(recent.size) { i ->
                                            val pkg=recent[i]
                                            Column(Modifier.width(136.dp).heightIn(min=48.dp).clickable(role=Role.Button) { page=1 }) {
                                                AppArt(pkg)
                                                Text(pkg,style=MaterialTheme.typography.bodySmall.copy(textDirection=androidx.compose.ui.text.style.TextDirection.Ltr))
                                            }
                                        }
                                    }
                                }
                                TextButton(onClick={page=1}) { Text(t("مرور بازی‌های اندروید","Browse Android games")) }
                            }
                            2 -> {
                                Text(t("مسیرهای بازی","Game paths"),style=MaterialTheme.typography.headlineMedium)
                                val sample=Session.traffic
                                if(sample!=null) key(Session.started) { DestinationMap(sample,fa) }
                                Text(t("رله، مسیر جایگزین و اتصال مستقیم را در صورت پشتیبانی پیش از بازی مقایسه کنید.",
                                    "Compare the relay, alternate and direct routes before play when supported."))
                                if(Session.comparison==null) Text(t(
                                    "مقایسهٔ تازه‌ای ندارید. پیش از اتصال، مقایسه را در خانه فعال کنید. پس از سه پاسخ معتبر در لابی بازیِ پشتیبانی‌شده، نتیجه ده ثانیه نمایش داده می‌شود.",
                                    "No fresh comparison. Opt in on Home before connecting. After three eligible lobby replies, a supported game shows results here for ten seconds."))
                                if (sample!=null) {
                                    HorizontalDivider()
                                    Text(t("گوشی، رله، مقصد بازی","Phone, relay, game destination"),style=MaterialTheme.typography.titleMedium)
                                    Text(t("زمان رفت‌وبرگشت تا رله · ","RTT to relay · ")+reading("${sample.relayMicros/1000.0} ms",fa))
                                    Text(t("بسته‌های بازی · ارسال و دریافت ","Game packets · sent / received ")+reading("${sample.sent} / ${sample.received}",fa))
                                    Session.region?.let { region ->
                                        Text(t("منطقهٔ درخواستی · ","Requested region · ")+"\u2066"+region+"\u2069")
                                    }
                                    Text(t("برای دیدن روند تأخیر و وقفه‌ها، بخش شبکه را باز کنید.","Open Network for latency trends and gaps."),
                                        style=MaterialTheme.typography.bodySmall)
                                    TextButton(onClick={page=3}) { Text(t("مشاهدهٔ گزارش‌ها","View reports")) }
                                }
                                Text(t("تعداد مسیرهای هم‌زمان در دسترس نیست.","Concurrent path count unavailable."))
                                Session.comparison?.let { values ->
                                    val enough=recommendation(values)!=null
                                    val reason=when {
                                        !enough->t("داده برای پیشنهاد مسیر کافی نیست.","Insufficient evidence for a recommendation.")
                                        values[0]==0L->t("مستقیم · برتری پایدار رله تأیید نشد.","Direct · no consistent relay advantage.")
                                        values[0]==1L->t("رلهٔ فعلی · برتری در دست‌کم ۷ آزمون از ۸ آزمون","Current relay · faster in at least 7 of 8 probes")
                                        else->t("رلهٔ دوم · برتری در دست‌کم ۷ آزمون از ۸ آزمون","Alternate relay · faster in at least 7 of 8 probes")
                                    }
                                    Text(reason,style=MaterialTheme.typography.titleMedium)
                                    Text(if(enough)t("اطمینان محدود است. مقایسه بر پایهٔ هشت آزمون انجام شد.","Limited confidence · one set of eight probes.")
                                        else t("اطمینان نامشخص است.","Confidence unavailable."))
                                    Text(t("پژواک بازی با مجوز امضاشده · کمتر از ۱۰ ثانیه پیش","Signed game echo · under 10 seconds old"))
                                    listOf(t("مستقیم","Direct"),t("رله","Relay"),t("رله دوم","Alternate")).forEachIndexed { i,name ->
                                        val us=values[i+1]
                                        val jitter=values[5+i*2]
                                        val missed=values[6+i*2]
                                        HorizontalDivider()
                                        Text(name+"   "+reading(if(us<0)"—" else "${us/1000.0} ms",fa))
                                        if(missed>=0){
                                            Text(t("نوسان ","Jitter ")+reading(if(jitter<0)"—" else "${jitter/1000.0} ms",fa)+
                                                t(" · پژواک بی‌پاسخ "," · Missed echoes ")+reading("$missed / 8",fa),
                                                style=MaterialTheme.typography.bodySmall)
                                        }
                                    }
                                }
                                OutlinedButton(onClick={page=0}) { Text(t("مدیریت اتصال","Manage connection")) }
                            }
                            3 -> {
                                Text(t("آمار نشست","Session statistics"),style=MaterialTheme.typography.headlineSmall)
                                Measurements(fa)
                                val traffic=Session.traffic
                                val readings=listOf(
                                    t("تغییر زمان رفت‌وبرگشت","RTT change") to traffic?.changeMicros?.takeIf{it>=0}?.let{"${it/1000.0} ms"},
                                    t("اتلاف بسته‌های QUIC","QUIC loss") to traffic?.lossBasisPoints?.takeIf{it in 0..10000}?.let{"${it/100.0}%"}
                                )
                                readings.forEach { (name,value) ->
                                    HorizontalDivider()
                                    Row(Modifier.fillMaxWidth().padding(vertical=6.dp)) {
                                        Text(name,Modifier.weight(1f))
                                        Text(reading(value?:"—",fa),fontWeight=FontWeight.Bold)
                                    }
                                }
                                val status=when(Session.phase){
                                    Phase.Idle->t("متوقف","Stopped")
                                    Phase.Failed->t("اتصال ناموفق بود. دسترسی شبکه را بررسی کنید.","Connection failed. Check network access.")
                                    Phase.Connecting->t("در حال اتصال","Connecting")
                                    Phase.Waiting->t("در انتظار پاسخ بازی","Waiting for a game reply")
                                    Phase.Forwarding->t("در حال انتقال","Forwarding")
                                }
                                Text(t("وضعیت سرویس · ","Service · ")+status)
                                RouteWarning(fa,Session.expired,Session.reports.firstOrNull())
                                if(traffic==null && Session.reports.isEmpty()) Text(t("آمار پس از شروع نشست نمایش داده می‌شود.","Statistics appear when you start a session."))
                                Text(t("زمان رفت‌وبرگشت رله با پینگ بازی فرق دارد.","Relay RTT measures the path to the relay. Game latency can differ."),
                                    style=MaterialTheme.typography.bodySmall)
                                player?.let {
                                    PlayerPanel(fa,it,true)
                                    PlayerPanel(fa,it,false)
                                }
                                if(Session.phase==Phase.Forwarding) OutlinedButton(onClick={Session.refresh.set(true)}) { Text(t("نوسازی مسیر","Refresh path")) }
                                TextButton(onClick={page=0}) { Text(t("مدیریت نشست","Manage session")) }
                                RouteReports(fa,Session.reports,Session::clearReports)
                            }
                            else -> player?.let { Menu(fa,section,{section=it},{page=0;section=0},details,account,it) }
                        }
                    }
                }
            }
            HorizontalDivider()
            FrameDestinations(labels, page) { page=it; section=0 }
        }
    }
    }
}

@Composable
internal fun FrameDestinations(labels: List<String>, selected: Int, navigate: (Int) -> Unit) {
    val colors = MaterialTheme.colorScheme
    BoxWithConstraints(Modifier.fillMaxWidth().selectableGroup().padding(vertical=4.dp)) {
        // Preserve logical traversal order when enlarged labels need a second row.
        val split = maxWidth < 290.dp * LocalDensity.current.fontScale
        val rows = if (split) listOf(0..1, 2..labels.lastIndex) else listOf(labels.indices)
        Column {
            for (indices in rows) {
                Row(Modifier.fillMaxWidth()) {
                    for (i in indices) {
                        val active = selected == i
                        val bg = if (active) colors.onSurface else colors.surface
                        val ink = if (active) colors.surface else colors.onSurface
                        Column(Modifier.weight(if (split && i==2) 1.25f else 1f).background(bg,RoundedCornerShape(10.dp))
                            .selectable(selected=active,role=Role.Tab) { navigate(i) }
                            .heightIn(min=56.dp).padding(vertical=5.dp),
                            horizontalAlignment=Alignment.CenterHorizontally) {
                            FrameGlyph(i,ink)
                            Text(labels[i],Modifier.fillMaxWidth(),color=ink,fontSize=11.sp,lineHeight=17.sp,
                                textAlign=androidx.compose.ui.text.style.TextAlign.Center)
                        }
                    }
                }
            }
        }
    }
}

@Composable
private fun Menu(fa:Boolean,section:Int,open:(Int)->Unit,home:()->Unit,details:()->Unit,account:@Composable ()->Unit,player:PlayerSession) {
    val context=LocalContext.current
    fun t(p:String,e:String)=if(fa)p else e
    val sections=listOf(t("حساب و اشتراک","Account and subscription"),t("پشتیبانی","Support"),
        t("باتری و اعلان‌ها","Battery and notifications"),t("تنظیمات","Settings"))
    var error by remember { mutableStateOf(false) }
    fun settings(intent:Intent) {
        error=runCatching { context.startActivity(intent) }.isFailure
    }
    if(section==0) sections.forEachIndexed { index,title ->
        TextButton(onClick={if(index==3) details() else open(index+1)},modifier=Modifier.fillMaxWidth().heightIn(min=56.dp)) {
            Text(title,Modifier.fillMaxWidth(),style=MaterialTheme.typography.titleMedium)
        }
        HorizontalDivider()
        if(index==sections.lastIndex)LocalCatalog(fa)
    } else {
        Text(sections[section-1],style=MaterialTheme.typography.headlineSmall)
        when(section) {
            1 -> {
                account()
                PlayerPanel(fa,player,false)
                Button(onClick=home) { Text(t("مدیریت دستگاه و نشست","Manage device and session")) }
            }
            2 -> {
                Text(t("اتصال اینترنت و مجوز بازی را بررسی کنید. اگر مسیر قطع شد، از خانه دوباره تلاش کنید. کلید خصوصی یا پروندهٔ اتصال را برای کسی نفرستید.",
                    "Check internet access and game approval. Retry from Home if the route drops. Keep private keys and connection files confidential."))
                TextButton(onClick=details) { Text(t("آمار اتصال","Connection statistics")) }
                var report by remember { mutableStateOf<String?>(null) }
                OutlinedButton(onClick={
                    val sample=Session.traffic
                    report=listOf("RouterX · Android API ${android.os.Build.VERSION.SDK_INT}",
                        "State · ${Session.phase}",
                        "Relay RTT · "+(sample?.relayMicros?.takeIf{it>=0}?.let{"${it/1000.0} ms"}?:"—"),
                        "QUIC loss · "+(sample?.lossBasisPoints?.takeIf{it in 0..10000}?.let{"${it/100.0}%"}?:"—")
                    ).joinToString("\n")
                }) { Text(t("تهیهٔ گزارش محلی","Prepare local report")) }
                PlayerPanel(fa,player,true)
                report?.let { summary ->
                    Text(t("گزارش فقط روی گوشی نمایش داده می‌شود.","Only shown on this phone."),style=MaterialTheme.typography.bodySmall)
                    androidx.compose.foundation.text.selection.SelectionContainer {
                        Text(summary,style=MaterialTheme.typography.bodyMedium.copy(textDirection=androidx.compose.ui.text.style.TextDirection.Ltr))
                    }
                }
            }
            3 -> {
                DeviceHealth(fa)
                Text(t("برای کاهش مصرف باتری، به‌روزرسانی کم‌مصرف را در تنظیمات فعال کنید. محدودیت فعالیت پس‌زمینه ممکن است اتصال را قطع کند.",
                    "Choose slower refresh in Settings to conserve battery. Background restrictions may interrupt play."))
                OutlinedButton(onClick={ settings(Intent(Settings.ACTION_APPLICATION_DETAILS_SETTINGS,android.net.Uri.parse("package:"+context.packageName))) }) {
                    Text(t("تنظیمات برنامه و باتری","App and battery settings"))
                }
                OutlinedButton(onClick={settings(Intent(Settings.ACTION_APP_NOTIFICATION_SETTINGS).putExtra(Settings.EXTRA_APP_PACKAGE,context.packageName))}) {
                    Text(t("اعلان‌های اتصال","Connection notifications"))
                }
                Text(t("از بخش ویرایش تنظیمات سریع، کاشی RouterX را اضافه کنید.","Add RouterX from Edit in Quick Settings."))
                if(error) Text(t("تنظیمات را از صفحهٔ برنامه باز کنید.","Open Settings from the app’s system page."))
            }
        }
        TextButton(onClick={open(0)}) { Text(t("بازگشت","Back")) }
    }
}

internal data class Entry(val pkg:String,val title:String,val choices:List<GameChoice>,val installed:Boolean,
    val aliases:String,val publisher:String)

@Suppress("DEPRECATION")
internal fun discover(context:android.content.Context,games:List<GameChoice>,
    local:List<LocalTitle> = imported(context)):List<Entry> {
    val pm=context.packageManager
    val known=games.groupBy { it.pkg }
    // Directory metadata is never passed to Signed.reserve or the service.
    val rows=context.assets.open("android-games.json").bufferedReader().use { org.json.JSONArray(it.readText()) }
    val titles=(0 until rows.length()).map { rows.getJSONObject(it) }.associateBy { it.getString("pkg") }
    val installed=pm.queryIntentActivities(Intent(Intent.ACTION_MAIN).addCategory(Intent.CATEGORY_LAUNCHER),0)
        .map { it.activityInfo.applicationInfo }
        .filter { it.category==android.content.pm.ApplicationInfo.CATEGORY_GAME || it.packageName in known || it.packageName in titles }
        .associate { it.packageName to it.loadLabel(pm).toString().filterNot { c -> c.isISOControl() || c in '\u202a'..'\u202e' }.take(90) }
    val canonical=titles.values.map { it.getString("Game") }.toSet()
    val extra=local.filter { it.id !in canonical }.map {
        Entry("local:"+it.id,it.name,emptyList(),false,"","")
    }
    return (extra+(known.keys+installed.keys+titles.keys).map { pkg ->
        val row=titles[pkg]
        val name=row?.getString("Name") ?: known[pkg]?.firstOrNull()?.game ?: installed.getValue(pkg)
        val aliases=listOfNotNull(row?.optString("Persian"),row?.optString("Alias"),installed[pkg]).joinToString(" ")
        Entry(pkg,name,known[pkg].orEmpty(),pkg in installed,aliases,row?.optString("Publisher").orEmpty())
    }).sortedBy { it.title.lowercase() }
}

@Composable
internal fun AppArt(pkg:String) {
    val context=LocalContext.current
    val art by produceState<ImageBitmap?>(null,pkg) {
        value=withContext(Dispatchers.IO) {
            runCatching {
                val icon=context.packageManager.getApplicationIcon(pkg)
                val image=android.graphics.Bitmap.createBitmap(192,192,android.graphics.Bitmap.Config.ARGB_8888)
                icon.setBounds(0,0,192,192)
                icon.draw(android.graphics.Canvas(image))
                image.asImageBitmap()
            }.getOrNull()
        }
    }
    art?.let { Image(it,null,Modifier.size(76.dp)) }
}

@Composable
private fun Library(fa:Boolean,games:List<GameChoice>,running:Boolean,choose:(GameChoice)->Unit) {
    val context=LocalContext.current
    fun t(p:String,e:String)=if(fa)p else e
    val prefs=context.displayPrefs()
    var query by rememberSaveable { mutableStateOf("") }
    var filter by rememberSaveable { mutableIntStateOf(0) }
    var selected by remember { mutableStateOf<Entry?>(null) }
    var stars by remember { mutableStateOf(prefs.getStringSet("stars",emptySet()).orEmpty().toSet()) }
    var pins by remember { mutableStateOf(prefs.getStringSet("pins",emptySet()).orEmpty().toSet()) }
    var mediaVersion by remember { mutableIntStateOf(0) }
    var compact by rememberSaveable { mutableStateOf(prefs.getBoolean("compact",false)) }
    var retry by remember { mutableIntStateOf(0) }
    val catalog by produceState<Result<List<Entry>>?>(null,games,retry) {
        value=null
        value=withContext(Dispatchers.IO) { runCatching { discover(context,games) } }
    }
    val entries=remember(catalog,query,filter,stars,pins) {
        catalog?.getOrNull().orEmpty().filter {
            (when(filter){1->it.choices.isNotEmpty();2->it.pkg in stars;3->it.pkg in pins;4->it.installed;else->true}) &&
                (searchKey(it.title+" "+it.aliases).contains(searchKey(query)) || searchKey(it.pkg).contains(searchKey(query)) ||
                    filterGames(it.choices,query).isNotEmpty())
        }.sortedWith(compareByDescending<Entry> { searchKey(it.title)==searchKey(query) }
            .thenByDescending { it.pkg in pins }.thenByDescending { it.choices.isNotEmpty() }
            .thenByDescending { it.installed })
    }
    LazyVerticalGrid(if(compact) GridCells.Fixed(1) else GridCells.Adaptive(140.dp * LocalDensity.current.fontScale.coerceAtLeast(1f)),contentPadding=PaddingValues(14.dp),
        horizontalArrangement=Arrangement.spacedBy(10.dp),verticalArrangement=Arrangement.spacedBy(10.dp)) {
        item(span={GridItemSpan(maxLineSpan)}) {
            Row(Modifier.fillMaxWidth(),verticalAlignment=Alignment.CenterVertically) {
                Text(t("کتابخانه","Library"),Modifier.weight(1f).semantics { heading() },style=MaterialTheme.typography.headlineSmall)
                if(LocalDensity.current.fontScale<=1.2f) Text(reading(entries.size.toString(),fa)+" "+t("عنوان","titles"),style=MaterialTheme.typography.bodySmall)
                TextButton(onClick={compact=!compact;prefs.edit().putBoolean("compact",compact).apply()}) {
                    Text(if(compact)t("شبکه‌ای","Grid") else t("فهرست","List"))
                }
            }
        }
        item(span={GridItemSpan(maxLineSpan)}) {
            OutlinedTextField(query,{query=it.take(96)},Modifier.fillMaxWidth(),singleLine=true,shape=RoundedCornerShape(28.dp),
                label={Text(t("جست‌وجوی بازی یا منطقه","Search games or regions"))})
        }
        item(span={GridItemSpan(maxLineSpan)}) {
            Row(Modifier.horizontalScroll(rememberScrollState()),horizontalArrangement=Arrangement.spacedBy(8.dp)) {
                listOf(t("همه","All"),t("مجاز","Approved"),t("محبوب‌ها","Favorites"),t("سنجاق‌شده","Pinned"),t("نصب‌شده","Installed")).forEachIndexed { i,name ->
                    FilterChip(filter==i,{filter=i},{Text(name)},modifier=Modifier.sizeIn(minWidth=48.dp,minHeight=48.dp))
                }
            }
        }
        if(entries.isEmpty()) item(span={GridItemSpan(maxLineSpan)}) {
            Column {
                Text(when {
                    catalog==null -> t("در حال بررسی بازی‌ها…","Checking games…")
                    catalog?.isFailure==true -> t("فهرست در دسترس نیست.","Library unavailable.")
                    catalog?.getOrNull().isNullOrEmpty() -> t("بازی اندرویدی پیدا نشد. پس از نصب بازی دوباره بررسی کنید.","No Android games found. Check again after installing a game.")
                    else -> t("نتیجه‌ای پیدا نشد.","No matches.")
                },Modifier.semantics { liveRegion=LiveRegionMode.Polite })
                if (catalog != null) {
                    val filtered = query.isNotBlank() || filter != 0
                    TextButton(onClick={query="";filter=0;retry++}) {
                        Text(if (filtered && catalog?.isSuccess == true) t("پاک کردن فیلترها","Clear filters")
                             else t("بررسی دوباره","Check again"))
                    }
                }
            }
        }
        items(entries,key={it.pkg}) { entry ->
            Column(Modifier.background(MaterialTheme.colorScheme.surfaceVariant,RoundedCornerShape(12.dp)).padding(12.dp)) {
                Column(Modifier.fillMaxWidth().clickable(role=Role.Button,onClickLabel=t("نمایش جزئیات","Show details")) { selected=entry }.heightIn(min=if(compact)48.dp else 70.dp),verticalArrangement=Arrangement.spacedBy(6.dp)) {
                    if(!compact) Cover(entry.pkg,entry.installed,mediaVersion)
                    Text(entry.title,style=MaterialTheme.typography.titleMedium.copy(textDirection=androidx.compose.ui.text.style.TextDirection.ContentOrLtr))
                    Text(when { entry.pkg.startsWith("local:")->t("فقط نمایش","Listing only"); entry.choices.isNotEmpty()->t("مجاز","Approved"); entry.installed->t("نصب‌شده","Installed"); else->"Android" },style=MaterialTheme.typography.bodySmall)
                }
                TextButton(onClick={
                    stars=togglePackage(stars,entry.pkg)
                    prefs.edit().putStringSet("stars",stars).apply()
                },modifier=Modifier.semantics {
                    contentDescription=entry.title
                    stateDescription=if (entry.pkg in stars) t("در محبوب‌ها","In favorites") else t("در محبوب‌ها نیست","Not in favorites")
                }) { Text(if(entry.pkg in stars)t("حذف از محبوب‌ها","Unfavorite") else t("محبوب کردن","Favorite")) }
            }
        }
    }
    selected?.let { item -> key(item.pkg) {
        AlertDialog(onDismissRequest={selected=null},title={Text(item.title,style=MaterialTheme.typography.titleLarge.copy(textDirection=androidx.compose.ui.text.style.TextDirection.ContentOrLtr))},text={
            Column(Modifier.verticalScroll(rememberScrollState())) {
                Cover(item.pkg,item.installed,mediaVersion)
                if(item.publisher.isNotBlank()) Text(item.publisher)
                if(!item.pkg.startsWith("local:"))Text(item.pkg,style=MaterialTheme.typography.bodySmall.copy(textDirection=androidx.compose.ui.text.style.TextDirection.Ltr))
                if(item.pkg.startsWith("local:")) {
                    Text(t("این عنوان فقط برای نمایش است. وضعیت نصب و مسیر اتصال ندارد.",
                        "Local listing only. Installation is unknown and routing is unavailable."))
                } else if(!item.installed) Text(t("روی این دستگاه شناسایی نشد.","Not detected on this device."))
                TextButton(onClick={
                    pins=togglePackage(pins,item.pkg)
                    prefs.edit().putStringSet("pins",pins).apply()
                }) { Text(if(item.pkg in pins)t("برداشتن سنجاق","Unpin") else t("سنجاق کردن","Pin")) }
                if(!item.pkg.startsWith("local:") && item.choices.isEmpty()) Text(t("برای اتصال به مجوز این بازی نیاز دارید.","Game approval is required to connect."))
                ArtworkLink(item.pkg,fa) { mediaVersion++ }
                // The card is a display snapshot. Use only its still-current signed choices.
                val live=item.choices.filter { it in games }
                if(live.isNotEmpty())Text(t("منطقهٔ بازی","Game region"),style=MaterialTheme.typography.titleMedium)
                automaticRegion(live)?.let { option ->
                    Text(t("منطقهٔ پیشنهادی · ","Suggested region · ")+("\u2066"+option.region+"\u2069")+
                        t(" · نخستین گزینهٔ مجاز. تأخیر اندازه‌گیری نشده است."," · first eligible offer. Latency unmeasured."),
                        style=MaterialTheme.typography.bodySmall)
                    Button(enabled=!running,onClick={selected=null;choose(option)}){
                        Text(t("خودکار","Automatic")+" · "+option.region)
                    }
                }
                if(item.choices.isNotEmpty() && live.isEmpty())Text(t("مجوز تغییر کرد. فهرست را تازه کنید.","Approval changed. Refresh the list."))
                live.forEach { option ->
                    OutlinedButton(enabled=!running && option in games,onClick={selected=null;choose(option)}) {
                        Text(option.game+" · "+option.region)
                    }
                }
            }
        },confirmButton={TextButton(onClick={selected=null}) { Text(t("بستن","Close")) }})
        }
    }
}

// Never infer a different game, companion permission or build under Auto.
// The first current offer is deterministic. Consent still names the exact region.
internal fun automaticRegion(choices:List<GameChoice>):GameChoice? {
    val first=choices.firstOrNull() ?: return null
    if(choices.any { it.pkg!=first.pkg || it.signer!=first.signer || it.game!=first.game ||
            it.revision!=first.revision || it.secondary!=first.secondary })return null
    if(choices.map { it.region }.distinct().size!=choices.size)return null
    return first.takeIf { choices.size>1 }
}

internal fun togglePackage(values:Set<String>,pkg:String):Set<String> =
    if(values.contains(pkg)) values.minus(pkg) else values.plus(pkg)
