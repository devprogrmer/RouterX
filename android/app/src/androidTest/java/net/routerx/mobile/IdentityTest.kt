package net.routerx.mobile

import androidx.compose.ui.test.*
import androidx.compose.ui.test.junit4.createAndroidComposeRule
import org.junit.Rule
import org.junit.Test
import org.junit.Assert.assertNull

class IdentityTest {
    @get:Rule val ui = createAndroidComposeRule<MainActivity>()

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
