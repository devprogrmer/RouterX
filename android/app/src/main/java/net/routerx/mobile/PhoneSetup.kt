package net.routerx.mobile

import android.content.Context
import android.net.Uri
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalLayoutDirection
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.unit.LayoutDirection
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

private fun readSetup(context: Context, uri: Uri): ByteArray {
    require(uri.scheme == "content")
    val bytes = ByteArray(65537)
    var used = 0
    requireNotNull(context.contentResolver.openInputStream(uri)).use { input ->
        while (used < bytes.size) {
            val n = input.read(bytes, used, bytes.size-used)
            if (n < 0) break
            require(n > 0)
            used += n
        }
    }
    require(used in 1..65536)
    return bytes.copyOf(used)
}

@Composable
internal fun PhoneSetup(fa: Boolean, finish: (Boolean) -> Unit) {
    val context = LocalContext.current.applicationContext
    val scope = rememberCoroutineScope()
    var bytes by remember { mutableStateOf<ByteArray?>(null) }
    var code by remember { mutableStateOf("") }
    var busy by remember { mutableStateOf(false) }
    var failed by remember { mutableStateOf(false) }
    fun tr(f: String, e: String) = if (fa) f else e
    val choose = rememberLauncherForActivityResult(ActivityResultContracts.OpenDocument()) { uri ->
        if (uri != null) {
            busy = true
            failed = false
            code = ""
            bytes = null
            scope.launch {
                bytes = withContext(Dispatchers.IO) { runCatching { readSetup(context, uri) }.getOrNull() }
                failed = bytes == null
                busy = false
            }
        }
    }
    AlertDialog(
        onDismissRequest = { if (!busy) finish(false) },
        title = { Text(tr("افزودن گوشی", "Add this phone")) },
        text = {
            Column(Modifier.verticalScroll(rememberScrollState()), verticalArrangement = Arrangement.spacedBy(12.dp)) {
                Text(tr("در بخش دستگاه‌های حساب خود، فایل اتصال همین گوشی را دریافت کنید. فقط کد همان صفحه را وارد کنید.",
                    "Download this phone’s setup file under Devices in your account. Only use the code on that page."))
                OutlinedButton(modifier = Modifier.fillMaxWidth().heightIn(min = 48.dp), enabled = !busy,
                    onClick = { choose.launch(arrayOf("application/json","application/octet-stream","text/plain")) }) {
                    Text(if (bytes == null) tr("انتخاب فایل", "Select file") else tr("تغییر فایل", "Change file"))
                }
                if (bytes != null) {
                    CompositionLocalProvider(LocalLayoutDirection provides LayoutDirection.Ltr) {
                        OutlinedTextField(
                            value = code, enabled = !busy, singleLine = true,
                            textStyle = MaterialTheme.typography.bodyMedium.copy(fontFamily = FontFamily.Monospace),
                            label = { Text(tr("کد تأیید گوشی","Phone verification code")) },
                            onValueChange = { value ->
                                val next = value.lowercase().filterNot { it.isWhitespace() }
                                if (next.length <= 32 && next.all { it in "0123456789abcdef" }) {
                                    code = next
                                    failed = false
                                }
                            }
                        )
                    }
                }
                if (failed) Text(tr("تأیید نشد. فایل، کد و زمان انقضا را بررسی کنید.",
                    "Check the file, verification code and expiry."), color = MaterialTheme.colorScheme.error)
                if (busy) LinearProgressIndicator(Modifier.fillMaxWidth())
            }
        },
        dismissButton = { TextButton(enabled = !busy, onClick = { finish(false) }) { Text(tr("انصراف","Cancel")) } },
        confirmButton = {
            Button(enabled = !busy && bytes != null && code.length == 32, onClick = {
                val input = bytes ?: return@Button
                val check = code
                busy = true
                scope.launch {
                    val success = withContext(Dispatchers.IO) {
                        runCatching { Enrollment.pair(context, input, check) }.isSuccess
                    }
                    busy = false
                    code = ""
                    if (success) finish(true) else failed = true
                }
            }) { Text(tr("تأیید گوشی","Verify phone")) }
        }
    )
}
