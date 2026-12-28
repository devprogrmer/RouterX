package study.routerx.frame;

import android.app.*;
import android.content.pm.*;
import android.graphics.*;
import android.graphics.drawable.Drawable;
import android.os.Bundle;
import android.util.Base64;
import android.webkit.*;
import java.io.*;
import java.security.MessageDigest;
import java.util.concurrent.*;
import org.json.*;

public final class FrameActivity extends Activity {
    private final ExecutorService worker = Executors.newSingleThreadExecutor();
    private WebView view;
    private static final boolean HOSTED = false;

    @Override public void onCreate(Bundle b) {
        super.onCreate(b);
        view = new WebView(this);
        setContentView(view);
        WebSettings settings = view.getSettings();
        settings.setAllowFileAccess(false);
        settings.setAllowContentAccess(false);
        settings.setBlockNetworkLoads(true);
        settings.setCacheMode(WebSettings.LOAD_NO_CACHE);
        settings.setJavaScriptEnabled(true);
        view.setWebViewClient(new WebViewClient() {
            @Override public boolean shouldOverrideUrlLoading(WebView w, WebResourceRequest r) { return true; }
            @Override public void onPageFinished(WebView w, String url) {
                if (HOSTED) checkArtwork(w, 0);
            }
        });
        if (HOSTED) { load(true); return; }
        load(false); // The offline library does not depend on icon consent.
        boolean fa = java.util.Locale.getDefault().getLanguage().equals("fa");
        new AlertDialog.Builder(this)
            .setTitle(fa ? "نماد بازی‌های نصب‌شده" : "Installed game icons")
            .setMessage(fa ? "فقط بازی‌های فهرست را در این دستگاه بررسی کنیم؟ اطلاعات ارسال نمی‌شود." :
                "Check only catalog games on this device? Icons stay in memory and nothing is sent.")
            .setPositiveButton(fa ? "بررسی" : "Check", (d, w) -> load(true))
            .setNegativeButton(fa ? "رد شدن" : "Skip", (d, w) -> d.dismiss())
            .show();
    }

    // onPageFinished can precede Web Crypto verification and asynchronous image decoding.
    private void checkArtwork(WebView w, int attempt) {
        if (isDestroyed() || isFinishing()) return;
        w.evaluateJavascript("typeof artwork!=='undefined' && android && localOnly && catalog.length>=89 && "+
            "document.querySelector('.desk')!==null && !!artwork.get('Minecraft','background') && "+
            "document.body.style.getPropertyValue('--scene').includes(artwork.get('Minecraft','background'))",
            value -> {
                if ("true".equals(value)) android.util.Log.i("FrameCheck","offline view ready with artwork");
                else if (attempt < 80) w.postDelayed(() -> checkArtwork(w, attempt + 1), 250);
                else android.util.Log.i("FrameCheck","offline artwork readiness timed out");
            });
    }

    private String asset(String name) throws IOException {
        try (InputStream input = getAssets().open(name); ByteArrayOutputStream out = new ByteArrayOutputStream()) {
            byte[] buf = new byte[8192];
            for (int n; (n=input.read(buf))!=-1;) out.write(buf,0,n);
            return out.toString("UTF-8");
        }
    }

    private JSONObject icon(String pkg, String id) throws Exception {
        PackageManager manager = getPackageManager();
        PackageInfo info = manager.getPackageInfo(pkg, 0);
        ApplicationInfo app = info.applicationInfo;
        if (app == null || !app.enabled || app.icon == 0 || !pkg.equals(app.packageName)) return null;
        Drawable drawable = manager.getApplicationIcon(app);
        Bitmap bitmap = Bitmap.createBitmap(96,96,Bitmap.Config.ARGB_8888);
        ByteArrayOutputStream out = new ByteArrayOutputStream();
        try {
            drawable.setBounds(0,0,96,96);
            drawable.draw(new Canvas(bitmap));
            if (!bitmap.compress(Bitmap.CompressFormat.PNG,100,out)) return null;
        } finally { bitmap.recycle(); }
        byte[] png = out.toByteArray();
        StringBuilder hash = new StringBuilder();
        for (byte v : MessageDigest.getInstance("SHA-256").digest(png))
            hash.append(String.format(java.util.Locale.ROOT,"%02x",v & 255));
        return new JSONObject().put("id",id).put("slot","icon").put("version",Math.max(1L,info.lastUpdateTime))
            .put("expires",System.currentTimeMillis()+43200000L).put("sha256",hash.toString())
            .put("bytes",Base64.encodeToString(png,Base64.NO_WRAP));
    }

    private void load(boolean consent) {
        worker.execute(() -> {
            try {
                JSONArray icons = new JSONArray();
                if (HOSTED) {
                    JSONObject fixture = icon(getPackageName(),"fixture");
                    if (fixture==null || fixture.getString("sha256").length()!=64) throw new IOException();
                    android.util.Log.i("FrameCheck","PackageManager fixture passed");
                }
                if (consent) {
                    JSONArray games = new JSONArray(asset("packages.json"));
                    for (int i=0;i<games.length();i++) {
                        if (Thread.currentThread().isInterrupted()) return;
                        JSONObject game=games.getJSONObject(i);
                        try {
                            JSONObject item=icon(game.getString("pkg"),game.getString("id"));
                            if (item!=null) icons.put(item);
                        } catch(Exception unavailable) { /* absent, filtered or unreadable */ }
                    }
                }
                String html=asset("AndroidLocal.html").replace("/*DEVICE_ICONS*/[]",icons.toString());
                runOnUiThread(() -> {
                    if (!isDestroyed() && !isFinishing())
                        view.loadDataWithBaseURL("https://frame.invalid/",html,"text/html","UTF-8",null);
                });
            } catch(Exception failure) { runOnUiThread(this::finish); }
        });
    }

    @Override public void onDestroy() {
        worker.shutdownNow();
        view.destroy();
        super.onDestroy();
    }
}
