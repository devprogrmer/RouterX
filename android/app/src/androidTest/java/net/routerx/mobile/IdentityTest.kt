package net.routerx.mobile

import androidx.compose.ui.test.*
import androidx.compose.ui.test.junit4.createAndroidComposeRule
import org.junit.Rule
import org.junit.Test
import org.junit.Assert.assertNull

class IdentityTest {
    @Test fun importedDisplayCatalogIsBoundedAndHasNoRoutingFields(){
        val raw="""[{"id":"a","Android":true,"name":"Local title","pkg":"net.example.untrusted","approved":true},{"id":"w","Windows":true,"name":"Desktop"}]"""
        check(localTitles(raw.toByteArray())==listOf(LocalTitle("a","Local title")))
        for(bad in listOf("[]",raw.replace("true","1"),raw.replace("\"Android\"","\"id\":\"b\",\"Android\""))){
            check(runCatching{ localTitles(bad.toByteArray()) }.isFailure)
        }
    }

    @Test fun displayImportPreservesBundledIdentityAndNeverAddsOffers(){
        val context=ui.activity
        val bundled=context.assets.open("android-games.json").bufferedReader().use {
            org.json.JSONArray(it.readText())
        }
        check(bundled.length()==89)
        val rows=org.json.JSONArray()
        for(i in 0 until bundled.length()){
            rows.put(org.json.JSONObject().put("id",bundled.getJSONObject(i).getString("Game"))
                .put("Android",true).put("name","Ignored override"))
        }
        repeat(82){ i ->
            rows.put(org.json.JSONObject().put("id","review-$i").put("name","Listing $i")
                .put("Android",true).put("pkg",context.packageName).put("approved",true))
        }
        val local=localTitles(rows.toString().toByteArray())
        check(local.size==171)
        val entries=discover(context,emptyList(),local)
        val extras=entries.filter { it.pkg.startsWith("local:") }
        check(extras.size==82 && extras.none { it.installed || it.choices.isNotEmpty() })
        check(entries.none { it.title=="Ignored override" })
        for(i in 0 until bundled.length()){
            val row=bundled.getJSONObject(i)
            val actual=entries.single { it.pkg==row.getString("pkg") }
            check(actual.title==row.getString("Name") && actual.choices.isEmpty())
        }
    }

    @Test fun playerSessionIsScopedAndTicketsExcludeDiagnostics(){
        var host="player.example"
        val code="f".repeat(64)
        val called=mutableListOf<PlayerAction>()
        val api=PlayerApi(host,{host}) { _,action,data,session->
            called.add(action)
            if(action!=PlayerAction.Login)check(session==code)
            when(action){
                PlayerAction.Login -> PlayerReply("{}","__Host-rx=$code; Path=/; Max-Age=28800; HttpOnly; Secure; SameSite=Strict")
                PlayerAction.Identity -> PlayerReply("""{"Role":"player","Name":"guest"}""")
                PlayerAction.Summary -> PlayerReply("""{"active":true,"until":1000,"seats":2,"leases":1,"devices":2,"open":0}""")
                PlayerAction.Inbox -> PlayerReply("""[{"ID":7,"English":"Payment confirmed","Persian":"پرداخت تأیید شد"}]""")
                PlayerAction.Ack -> {
                    check(data.length()==1 && data.getLong("Target")==7L)
                    PlayerReply("\"2026-01-01T00:00:00Z\"")
                }
                PlayerAction.Ticket -> {
                    check(data.length()==1 && data.getString("Text")=="question")
                    PlayerReply("true")
                }
                PlayerAction.Messages -> PlayerReply("""{"tickets":[{"id":2,"question":"question","reply":"answer","resolved":null}],"messages":[]}""")
                PlayerAction.FollowUp -> {
                    check(data.getLong("Target")==2L)
                    PlayerReply("true")
                }
                else -> error("unexpected operation")
            }
        }
        check(api.authenticate(PlayerAction.Login,"guest","x".repeat(16),"")=="guest")
        check(api.summary().devices==2)
        val notice=api.inbox().single()
        check(notice.english=="Payment confirmed" && notice.persian=="پرداخت تأیید شد")
        api.acknowledge(notice.id)
        api.submit("question",null)
        val ticket=api.messages().single()
        check(ticket.reply=="answer")
        api.submit("follow up",ticket.id)
        host="other.example"
        check(runCatching { api.summary() }.exceptionOrNull() is HostChanged)
        host="player.example"
        check(runCatching { api.summary() }.exceptionOrNull() is PlayerDenied)
        check(called.size==8)
    }

    @get:Rule val ui = createAndroidComposeRule<MainActivity>()

    @Test fun inspectDestinationWithoutSwitchingTraffic() {
        val ctx=ui.activity
        val sample=destinationTraffic(22000,1200,250,2,0,listOf(
            Packets(13,12),Packets(8,7),Packets(0,0),Packets(0,0)
        ))!!
        try {
            ui.runOnIdle {
                Session.started=android.os.SystemClock.elapsedRealtime()
                Session.observe(sample)
            }
            ui.onNodeWithText("English").performClick()
            ui.onNodeWithText("Multipath").performClick()
            ui.onNodeWithText("Destination 2").performScrollTo().performClick()
            ui.onNodeWithText("8 / 7",substring=true).performScrollTo().assertIsDisplayed()
            ui.onNodeWithText("Inspection only. Relay timing comes from Destination 1")
                .performScrollTo().assertIsDisplayed()
            ui.runOnIdle { check(Session.traffic===sample); Session.expire(sample) }
            ui.onNodeWithText("Destination 2").assertDoesNotExist()
            ui.runOnIdle { Session.observe(sample) }
            ui.onNodeWithText("Destination 1").performScrollTo().assertIsSelected()
            ui.onNodeWithText("فارسی").performClick()
            ui.onNodeWithText("مقصد "+reading("2",true)).performScrollTo().performClick()
            ui.onNodeWithText(reading("8 / 7",true),substring=true).performScrollTo().assertIsDisplayed()
        } finally {
            ui.runOnIdle { Session.endReport(); Session.clearReports(); Session.started=0 }
            ctx.getPreferences(0).edit().clear().commit()
        }
    }

    @Test fun bilingualNetworkEvidenceAndRecovery() {
        val ctx=ui.activity
        val sample=Traffic(22000,21,20,1200,250,0,0)
        try {
            ui.runOnIdle {
                Session.started=android.os.SystemClock.elapsedRealtime()
                Session.observe(sample)
            }
            ui.onNodeWithText("شبکه").performClick()
            ui.waitUntil(5000) { ui.onAllNodesWithText("درخواست‌های من").fetchSemanticsNodes().size==1 }
            ui.onNodeWithText("در مسیر رله افت بسته",substring=true).performScrollTo().assertIsDisplayed()
            ui.onNodeWithText("English").performClick()
            ui.onNodeWithText("Relay loss observed.",substring=true).performScrollTo().assertIsDisplayed()
            ui.runOnIdle { Session.expire(sample) }
            ui.onNodeWithText("Last sample is over 15 seconds old.").performScrollTo().assertIsDisplayed()
            ui.runOnIdle { Session.observe(sample.copy(lossBasisPoints=0L)) }
            ui.onNodeWithText("Path measurements resumed.").performScrollTo().assertIsDisplayed()
            ui.runOnIdle {
                val active=java.util.concurrent.atomic.AtomicBoolean(false)
                val stopping=java.util.concurrent.atomic.AtomicBoolean(false)
                Session.endReport()
                check(!Session.publish(active,stopping) { Session.observe(sample) })
                stopping.set(true)
                active.set(true)
                check(!Session.publish(active,stopping) { Session.observe(sample) })
                check(Session.traffic==null && Session.reports.single().end!=null)
            }
            // The chip's nearest scroll parent is horizontal. Bring the
            // report into the vertical viewport before checking that row.
            ui.onNodeWithText("Gaps · 1",substring=true).performScrollTo().assertIsDisplayed()
            ui.onNodeWithText("Last session").performScrollTo().assertIsDisplayed()
            ui.onNodeWithText("Median 22.0 ms",substring=true).performScrollTo().assertIsDisplayed()
            ui.onNodeWithText("Clear reports").performScrollTo().performClick()
            ui.onNodeWithText("Session reports").assertDoesNotExist()
        } finally {
            ui.runOnIdle { Session.endReport(); Session.clearReports(); Session.started=0 }
            ctx.getPreferences(0).edit().clear().commit()
        }
    }

    @Test fun unconfiguredAccountAndQuickSettingsCannotGrantAccess() {
        val ctx = ui.activity
        val pm = ctx.packageManager
        val tile = pm.getServiceInfo(android.content.ComponentName(ctx, FrameTile::class.java), 0)
        val vpn = pm.getServiceInfo(android.content.ComponentName(ctx, GameService::class.java), 0)
        check(tile.exported && tile.permission == "android.permission.BIND_QUICK_SETTINGS_TILE")
        check(!vpn.exported && vpn.permission == "android.permission.BIND_VPN_SERVICE")
        check(managedAccountHost(ctx) == null)
        try {
            ui.onNodeWithText("English").performClick()
            ui.onNodeWithText("Menu").performClick()
            ui.waitUntil(5000) { ui.onAllNodesWithText("Account and subscription").fetchSemanticsNodes().size==1 }
            for ((section, dialog) in listOf("Account and subscription" to "Player account",
                                             "Support" to "My tickets")) {
                ui.onNodeWithText(section).performScrollTo().performClick()
                ui.onNodeWithText(dialog).performScrollTo().performClick()
                ui.onNodeWithText("No account host is configured.", substring = true).assertExists()
                ui.onAllNodes(hasSetTextAction()).assertCountEquals(0)
                ui.onNodeWithText("Close").performClick()
                ui.onNodeWithText("Back").performScrollTo().performClick()
            }
            ui.onNodeWithText("Battery and notifications").performScrollTo().performClick()
            if (android.os.Build.VERSION.SDK_INT >= 33) {
                ui.onNodeWithText("Add to Quick Settings").performScrollTo().assertIsDisplayed()
            }
            ui.onNodeWithText("Connection notifications").performScrollTo().assertIsDisplayed()
            ui.onNodeWithText("Home").performClick()
            ui.onNodeWithText("Boost game").assertIsNotEnabled()
            assertNull(Signed.installed(ctx))
        } finally {
            ctx.getPreferences(0).edit().clear().commit()
        }
    }

    @Test fun lostAliasRequiresExplicitDeviceReset() {
        val ctx = ui.activity
        val keys = java.security.KeyStore.getInstance("AndroidKeyStore").apply { load(null) }
        val original = DeviceKey.prepare(ctx)
        check(keys.getKey(DeviceKey.ALIAS, null).encoded == null)
        val home = java.io.File(ctx.filesDir, "managed")
        check(home.mkdir())
        val marker = java.io.File(home, "leaf.der")
        try {
            marker.writeBytes(original)
            keys.deleteEntry(DeviceKey.ALIAS)
            check(!Enrollment.sync(ctx))
            check(!Enrollment.available() && !keys.containsAlias(DeviceKey.ALIAS))
            assertNull(Signed.installed(ctx))
            check(marker.readBytes().contentEquals(original))
        } finally {
            check(marker.delete())
            check(home.delete())
        }
        // Simulate clearing the withdrawn public profile on this disposable app.
        val next = DeviceKey.prepare(ctx)
        check(!next.contentEquals(original))
        check(keys.getKey(DeviceKey.ALIAS, null).encoded == null)
        assertNull(Signed.installed(ctx))
    }

    @Test fun nativeProfileRejectsIncompleteFixtures() {
        // installed() can return before JNI when enrollment is unavailable.
        val profile = Signed::class.java.getDeclaredMethod("profile", String::class.java)
        profile.isAccessible = true
        val dir = java.io.File(ui.activity.cacheDir, "profile-" + java.util.UUID.randomUUID())
        check(dir.mkdir())
        val raw = java.io.File(dir, "mobile.signed")
        val proof = java.io.File(dir, "game.grant")
        try {
            proof.writeBytes(byteArrayOf(1))
            val random = kotlin.random.Random(22017)
            val sizes = listOf(0, 1, 64, 65, 2047, 2048, 2049) + List(32) { random.nextInt(2050) }
            for (size in sizes) {
                raw.writeBytes(random.nextBytes(size))
                assertNull("size $size", profile.invoke(Signed, dir.absolutePath))
                check(raw.delete())
            }
            assertNull(profile.invoke(Signed, dir.absolutePath))
        } finally {
            raw.delete()
            proof.delete()
            check(dir.delete())
        }
    }

    @Test fun localArtIsBoundedAndCannotServeAsApproval() {
        val bitmap=android.graphics.Bitmap.createBitmap(800,400,android.graphics.Bitmap.Config.ARGB_8888)
        val buffer=java.io.ByteArrayOutputStream()
        check(bitmap.compress(android.graphics.Bitmap.CompressFormat.PNG,100,buffer))
        val art=decodeArt(buffer.toByteArray(),384)
        check(art.width<=384 && art.height<=384)
        check(runCatching { decodeArt(ByteArray(64),384) }.isFailure)
        check(runCatching { decodeArt(ByteArray(6*1024*1024+1),384) }.isFailure)
        assertNull(Signed.installed(ui.activity))
    }

    @Test fun offlineDirectoryCannotGrantAccess() {
        val ctx=ui.activity
        try {
            ui.onNodeWithText("English").performClick()
            ui.onNodeWithText("Library").performClick()
            ui.onNode(hasSetTextAction()).performTextInput("آلبیون")
            ui.waitUntil(10000) {
                ui.onAllNodesWithText("Albion Online").fetchSemanticsNodes().isNotEmpty()
            }
            ui.onNodeWithText("Albion Online").performClick()
            ui.onNodeWithText("com.albiononline").assertExists()
            ui.onNodeWithText("Game approval is required to connect.").assertExists()
            ui.onNodeWithText("Auto connect").assertDoesNotExist()
            ui.onNodeWithText("Pin").performClick()
            ui.onNodeWithText("Unpin").assertExists()
            ui.onNodeWithText("Close").performClick()
            ui.onNodeWithText("Home").performClick()
            ui.onNodeWithText("Boost game").assertIsNotEnabled()
        } finally {
            ctx.displayPrefs().edit().clear().commit()
            ctx.getPreferences(0).edit().clear().commit()
        }
    }

    @Test fun connectionPreferencesSurviveRecreation() {
        val ctx=ui.activity
        try {
            ui.onNodeWithText("English").performClick()
            ui.onNodeWithText("Details").performClick()
            ui.onNodeWithText("QUIC loss").assertExists()
            ui.onNodeWithText("Light theme").assertIsOff().performClick()
            ui.onNodeWithText("Slower refresh").assertIsOff().performClick()
            ui.onNodeWithText("Statistics update every five seconds.").assertExists()
            ui.onNodeWithText("Done").performClick()
            ui.activityRule.scenario.recreate()
            ui.onNodeWithText("Details").performClick()
            ui.onNodeWithText("Light theme").assertIsOn()
            ui.onNodeWithText("Slower refresh").assertIsOn()
            ui.onNodeWithText("Done").performClick()
            ui.onNodeWithText("Boost game").assertIsNotEnabled()
        } finally {
            ctx.displayPrefs().edit().clear().commit()
            ctx.getPreferences(0).edit().clear().commit()
        }
    }

    @Test fun missingOrCorruptGrantNeverOffersRouting() {
        val ctx = ui.activity
        val file = java.io.File(ctx.filesDir,"mobile.signed")
        try {
            assertNull(Signed.installed(ctx))
            file.writeBytes(ByteArray(120))
            assertNull(Signed.installed(ctx))
            ui.onNodeWithText("اتصال بازی").assertIsNotEnabled()
            ui.onNodeWithText("English").performClick()
            ui.onNodeWithText("Check again").performClick()
            ui.onNodeWithText("Boost game").assertIsNotEnabled()
            ui.activityRule.scenario.recreate()
            ui.onNodeWithText("Boost game").assertIsNotEnabled()
        } finally {
            file.delete()
            ctx.getPreferences(0).edit().clear().commit()
        }
    }
}
