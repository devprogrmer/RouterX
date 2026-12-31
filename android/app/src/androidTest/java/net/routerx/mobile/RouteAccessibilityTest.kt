package net.routerx.mobile

import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.Box
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.LocalLayoutDirection
import androidx.compose.ui.test.*
import androidx.compose.ui.test.junit4.createComposeRule
import androidx.compose.ui.unit.Density
import androidx.compose.ui.unit.LayoutDirection
import androidx.compose.ui.unit.dp
import org.junit.Rule
import org.junit.Test

class RouteAccessibilityTest {
    @get:Rule val ui = createComposeRule()

    @Test fun enlargedDestinationsStayReadable() {
        val labels = listOf("Home", "Library", "Multipath", "Network", "Menu")
        var destination = -1
        ui.setContent {
            CompositionLocalProvider(
                LocalDensity provides Density(LocalDensity.current.density, 1.5f),
                LocalLayoutDirection provides LayoutDirection.Ltr
            ) {
                MaterialTheme { Box(Modifier.width(320.dp)) { FrameDestinations(labels, 0) { destination = it } } }
            }
        }
        ui.onNodeWithText("Home").assertIsSelected()
        for ((index, label) in labels.withIndex()) {
            val control = ui.onNodeWithText(label).assertIsDisplayed()
                .assertHeightIsAtLeast(48.dp).assertWidthIsAtLeast(48.dp)
            val layouts = mutableListOf<androidx.compose.ui.text.TextLayoutResult>()
            ui.onNodeWithText(label, useUnmergedTree = true).performSemanticsAction(
                androidx.compose.ui.semantics.SemanticsActions.GetTextLayoutResult
            ) { it(layouts) }
            val layout = layouts.single()
            check(layout.lineCount == 1 && !layout.hasVisualOverflow) {
                "Destination $label lines=${layout.lineCount} size=${layout.size} widthOverflow=${layout.didOverflowWidth} heightOverflow=${layout.didOverflowHeight}"
            }
            control.performClick()
            ui.runOnIdle { check(destination == index) }
        }
    }

    @Test fun compactPersian() = checkMetrics(true, 1f)
    @Test fun largePersian() = checkMetrics(true, 2f)
    @Test fun largeEnglish() = checkMetrics(false, 2f)

    private fun checkMetrics(fa: Boolean, scale: Float) {
        val fields = if (fa) arrayOf("رفت‌وبرگشت رله" to "۱۲ ms", "منطقه" to "EU-1", "مسیر" to "ندارد")
                     else arrayOf("Relay RTT" to "12 ms", "Region" to "EU-1", "Route" to "None")
        ui.setContent {
            CompositionLocalProvider(
                LocalDensity provides Density(LocalDensity.current.density, scale),
                LocalLayoutDirection provides if (fa) LayoutDirection.Rtl else LayoutDirection.Ltr
            ) {
                MaterialTheme { Box(Modifier.width(288.dp)) { IdleRouteSummary(*fields) } }
            }
        }
        var bottom = 0f
        for ((label, value) in fields) {
            val row = ui.onNode(hasText(label) and hasText(value)).assertIsDisplayed()
                .fetchSemanticsNode().boundsInRoot
            check(row.top >= bottom && row.height > 0f)
            bottom = row.bottom
            val key = ui.onNodeWithText(label, useUnmergedTree = true).fetchSemanticsNode().boundsInRoot
            val data = ui.onNodeWithText(value, useUnmergedTree = true).fetchSemanticsNode().boundsInRoot
            check(if (fa) data.right < key.left else key.right < data.left)
        }
    }
}
