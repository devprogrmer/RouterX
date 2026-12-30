package net.routerx.mobile

import android.content.Context
import android.content.Intent
import android.graphics.BitmapFactory
import android.net.Uri
import android.provider.DocumentsContract
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.Image
import androidx.compose.foundation.layout.*
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.ImageBitmap
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import java.io.ByteArrayOutputStream

private const val LIMIT = 6 * 1024 * 1024
private const val READ = Intent.FLAG_GRANT_READ_URI_PERMISSION
private fun Context.links() = getSharedPreferences("frame-images",Context.MODE_PRIVATE)

internal fun decodeArt(bytes:ByteArray, limit:Int):ImageBitmap {
    require(bytes.size in 1..LIMIT && limit in 128..1280)
    val opts=BitmapFactory.Options().apply { inJustDecodeBounds=true }
    BitmapFactory.decodeByteArray(bytes,0,bytes.size,opts)
    require(opts.outMimeType in setOf("image/jpeg","image/png","image/webp"))
    require(opts.outWidth in 1..4096 && opts.outHeight in 1..4096)
    opts.inJustDecodeBounds=false
    opts.inSampleSize=1
    while(maxOf(opts.outWidth,opts.outHeight)/opts.inSampleSize>limit) opts.inSampleSize*=2
    return requireNotNull(BitmapFactory.decodeByteArray(bytes,0,bytes.size,opts)).asImageBitmap()
}

@Synchronized
private fun readArt(ctx:Context,uri:Uri,limit:Int):ImageBitmap {
    require(uri.scheme=="content" && DocumentsContract.isDocumentUri(ctx,uri))
    val out=ByteArrayOutputStream()
    requireNotNull(ctx.contentResolver.openInputStream(uri)).use { input ->
        val buffer=ByteArray(16384)
        while(true) {
            val n=input.read(buffer)
            if(n<0) break
            require(n>0 && out.size()+n<=LIMIT)
            out.write(buffer,0,n)
        }
    }
    return decodeArt(out.toByteArray(),limit)
}

// Local document links are presentation only. Never copy a URI to the service,
// support output or the catalog. Release a shared grant only after its last use.
@Synchronized
private fun link(ctx:Context,pkg:String,uri:Uri?) {
    val prefs=ctx.links()
    val previous=prefs.getString(pkg,null)
    if(uri!=null) {
        require(previous!=null || prefs.all.size<64)
        ctx.contentResolver.takePersistableUriPermission(uri,READ)
    }
    prefs.edit().putString(pkg,uri?.toString()).apply()
    if(previous!=null && previous !in prefs.all.values) {
        runCatching { ctx.contentResolver.releasePersistableUriPermission(Uri.parse(previous),READ) }
    }
}

// A replaced local catalog must not retain an orphaned document permission.
internal fun forgetLocalArt(ctx:Context,keys:Set<String>){
    keys.filter { it.startsWith("local:") }.forEach { link(ctx,it,null) }
}

internal fun linkedArt(ctx:Context,pkg:String,limit:Int):ImageBitmap? =
    ctx.links().getString(pkg,null)?.let { runCatching { readArt(ctx,Uri.parse(it),limit) }.getOrNull() }

@Composable
internal fun Cover(pkg:String,installed:Boolean,version:Int) {
    val ctx=LocalContext.current.applicationContext
    val art by produceState<ImageBitmap?>(null,pkg,version) {
        value=withContext(Dispatchers.IO) { linkedArt(ctx,pkg,384) }
    }
    if(art!=null) Image(requireNotNull(art),null,Modifier.fillMaxWidth().aspectRatio(1.5f),contentScale=ContentScale.Crop)
    else if(installed) AppArt(pkg)
}

@Composable
internal fun ArtworkLink(pkg:String,fa:Boolean,changed:()->Unit) {
    fun t(p:String,e:String)=if(fa)p else e
    val ctx=LocalContext.current.applicationContext
    val scope=rememberCoroutineScope()
    var linked by remember(pkg) { mutableStateOf(ctx.links().contains(pkg)) }
    var busy by remember { mutableStateOf(false) }
    var failed by remember { mutableStateOf(false) }
    fun update(uri:Uri?) {
        busy=true
        scope.launch {
            failed=!withContext(Dispatchers.IO) {
                runCatching {
                    if(uri!=null) readArt(ctx,uri,384)
                    link(ctx,pkg,uri)
                }.isSuccess
            }
            linked=ctx.links().contains(pkg)
            busy=false
            changed()
        }
    }
    val picker=rememberLauncherForActivityResult(ActivityResultContracts.StartActivityForResult()) { result ->
        if(result.resultCode==android.app.Activity.RESULT_OK) result.data?.data?.let { update(it) }
    }
    TextButton(enabled=!busy,onClick={
        if(linked) update(null) else {
            val intent=Intent(Intent.ACTION_OPEN_DOCUMENT).apply {
                addCategory(Intent.CATEGORY_OPENABLE)
                type="image/*"
                putExtra(Intent.EXTRA_LOCAL_ONLY,true)
                addFlags(READ or Intent.FLAG_GRANT_PERSISTABLE_URI_PERMISSION)
            }
            runCatching { picker.launch(intent) }.onFailure { failed=true }
        }
    }) { Text(if(linked)t("حذف پیوند تصویر","Unlink artwork") else t("انتخاب تصویر از گوشی","Link local artwork")) }
    if(failed) Text(t("تصویر باز نشد. یک فایل محلی کوچک‌تر از ۶ مگابایت انتخاب کنید.",
        "Could not link artwork. Choose a local PNG, JPEG or WebP under 6 MiB."),color=MaterialTheme.colorScheme.error)
}
