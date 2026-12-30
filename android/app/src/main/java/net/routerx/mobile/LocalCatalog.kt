package net.routerx.mobile

import android.content.Context
import android.content.Intent
import android.provider.DocumentsContract
import android.util.AtomicFile
import android.util.JsonReader
import android.util.JsonToken
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.platform.LocalContext
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import org.json.JSONArray
import org.json.JSONObject
import java.io.File

// Imported rows form a separate namespace. Never accept package IDs, signers,
// routes, paths or entitlement flags from the display catalog.
internal data class LocalTitle(val id:String,val name:String)
private fun clean(value:String):String {
    require(value.isNotBlank() && value.length<=256 && value.none {
        it.isISOControl() || it in '\u202a'..'\u202e' || it in '\u2066'..'\u2069'
    })
    return value
}
internal fun localTitles(bytes:ByteArray):List<LocalTitle>{
    require(bytes.size in 1..8*1024*1024)
    val ids=mutableSetOf<String>()
    val titles=mutableListOf<LocalTitle>()
    JsonReader(bytes.inputStream().reader()).use { reader->
        reader.beginArray()
        var count=0
        while(reader.hasNext()){
            require(++count<=5000)
            reader.beginObject()
            var id:String?=null
            var name:String?=null
            var android=false
            val keys=mutableSetOf<String>()
            while(reader.hasNext()){
                val key=reader.nextName()
                require(keys.add(key))
                when(key){
                    "id","name"->{
                        require(reader.peek()==JsonToken.STRING)
                        val text=reader.nextString()
                        if(key=="id")id=text else name=text
                    }
                    "Android"->{require(reader.peek()==JsonToken.BOOLEAN);android=reader.nextBoolean()}
                    else->reader.skipValue()
                }
            }
            reader.endObject()
            if(android){
                val key=clean(requireNotNull(id))
                require(ids.add(key))
                titles.add(LocalTitle(key,clean(requireNotNull(name))))
            }
        }
        reader.endArray()
        require(reader.peek()==JsonToken.END_DOCUMENT && titles.isNotEmpty())
    }
    return titles
}

private fun store(context:Context)=AtomicFile(File(context.noBackupFilesDir,"frame-local.json"))

@Synchronized
internal fun imported(context:Context):List<LocalTitle> = runCatching {
    localTitles(store(context).readFully())
}.getOrDefault(emptyList())

@Synchronized
private fun replace(context:Context,rows:List<LocalTitle>){
    val file=store(context)
    val retained=rows.toSet()
    val removed=imported(context).filter { it !in retained }.map { "local:"+it.id }.toSet()
    fun cleanup(){
        forgetLocalArt(context,removed)
        val prefs=context.displayPrefs()
        for(name in listOf("pins","stars")){
            val before=prefs.getStringSet(name,emptySet()).orEmpty()
            if(before.any { it in removed })prefs.edit().putStringSet(name,before-removed).apply()
        }
    }
    if(rows.isEmpty()){file.delete();cleanup();return}
    val json=JSONArray()
    rows.forEach { json.put(JSONObject().put("id",it.id).put("name",it.name).put("Android",true)) }
    val raw=json.toString().toByteArray()
    require(raw.size<=8*1024*1024)
    val output=file.startWrite()
    try { output.write(raw);file.finishWrite(output) }
    catch(e:Exception){ file.failWrite(output);throw e }
    cleanup()
}

@Composable
internal fun LocalCatalog(fa:Boolean){
    fun t(p:String,e:String)=if(fa)p else e
    val context=LocalContext.current.applicationContext
    val scope=rememberCoroutineScope()
    var count by remember { mutableIntStateOf(0) }
    var busy by remember { mutableStateOf(false) }
    var failed by remember { mutableStateOf(false) }
    LaunchedEffect(context){ count=withContext(Dispatchers.IO){imported(context).size} }
    val picker=rememberLauncherForActivityResult(ActivityResultContracts.StartActivityForResult()){ result->
        val uri=result.data?.data
        if(result.resultCode==android.app.Activity.RESULT_OK && uri!=null){
            busy=true
            scope.launch {
                val n=withContext(Dispatchers.IO){ runCatching {
                    require(uri.scheme=="content" && DocumentsContract.isDocumentUri(context,uri))
                    val raw=requireNotNull(context.contentResolver.openInputStream(uri)).use { input->
                        val buffer=ByteArray(8*1024*1024+1)
                        var used=0
                        while(used<buffer.size){
                            val n=input.read(buffer,used,buffer.size-used)
                            if(n<0)break
                            require(n>0)
                            used+=n
                        }
                        buffer.copyOf(used)
                    }
                    val rows=localTitles(raw)
                    replace(context,rows)
                    rows.size
                }.getOrNull() }
                failed=n==null
                if(n!=null)count=n
                busy=false
            }
        }
    }
    TextButton(enabled=!busy,onClick={
        runCatching { picker.launch(Intent(Intent.ACTION_OPEN_DOCUMENT).apply {
            addCategory(Intent.CATEGORY_OPENABLE)
            type="application/json"
            putExtra(Intent.EXTRA_LOCAL_ONLY,true)
        }) }.onFailure { failed=true }
    }) { Text(t("ورود فهرست محلی","Import local catalog")) }
    if(count>0)TextButton(enabled=!busy,onClick={
        busy=true
        scope.launch {
            failed=withContext(Dispatchers.IO){runCatching { replace(context,emptyList()) }.isFailure}
            if(!failed)count=0
            busy=false
        }
    }) { Text(t("حذف فهرست محلی","Remove local catalog")+" · "+reading(count.toString(),fa)) }
    if(failed)Text(t("فهرست معتبر اندروید را انتخاب کنید.","Choose a valid Android display catalog."),color=MaterialTheme.colorScheme.error)
}
