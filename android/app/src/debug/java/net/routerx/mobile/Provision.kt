package net.routerx.mobile

import android.content.Context
import java.io.File

internal fun fixturePolicy(context: Context): String? = File(context.filesDir, "fixture.json").takeIf { it.isFile }?.readText()
