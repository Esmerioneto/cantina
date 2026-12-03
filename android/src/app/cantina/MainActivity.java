package app.cantina;

import android.Manifest;
import android.app.Activity;
import android.content.ContentValues;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.net.Uri;
import android.os.Build;
import android.os.Bundle;
import android.os.Handler;
import android.os.Looper;
import android.provider.MediaStore;
import android.webkit.CookieManager;
import android.webkit.URLUtil;
import android.webkit.ValueCallback;
import android.webkit.WebChromeClient;
import android.webkit.WebResourceError;
import android.webkit.WebResourceRequest;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.widget.Toast;

import java.io.File;
import java.io.FileOutputStream;
import java.io.InputStream;
import java.io.OutputStream;
import java.net.HttpURLConnection;
import java.net.URL;

/** Tela cheia com a interface web servida localmente pelo CantinaService. */
public class MainActivity extends Activity {
    private static final String HOME = "http://127.0.0.1:8080/";
    private static final String WAIT = "<html><body style='background:#111318;color:#A7B0BE;font:20px sans-serif;"
            + "display:flex;align-items:center;justify-content:center;height:90vh'>Iniciando a Cantina…</body></html>";

    private WebView web;
    private ValueCallback<Uri[]> fileCallback;
    private final Handler handler = new Handler(Looper.getMainLooper());

    @Override
    protected void onCreate(Bundle saved) {
        super.onCreate(saved);
        getWindow().getDecorView().setBackgroundColor(0xFF111318);
        getWindow().setStatusBarColor(0xFF111318);
        getWindow().setNavigationBarColor(0xFF111318);

        if (Build.VERSION.SDK_INT >= 33 && checkSelfPermission(Manifest.permission.POST_NOTIFICATIONS) != PackageManager.PERMISSION_GRANTED) {
            requestPermissions(new String[]{Manifest.permission.POST_NOTIFICATIONS}, 1);
        }
        startForegroundService(new Intent(this, CantinaService.class));

        web = new WebView(this);
        web.setBackgroundColor(0xFF111318);
        WebSettings ws = web.getSettings();
        ws.setJavaScriptEnabled(true);
        ws.setDomStorageEnabled(true);

        web.setWebViewClient(new WebViewClient() {
            @Override
            public boolean shouldOverrideUrlLoading(WebView v, WebResourceRequest r) {
                return !"127.0.0.1".equals(r.getUrl().getHost()); // só navega no sistema local
            }

            @Override
            public void onPageFinished(WebView v, String url) {
                CookieManager.getInstance().flush(); // grava o login das vendas em disco já
            }

            @Override
            public void onReceivedError(WebView v, WebResourceRequest r, WebResourceError e) {
                if (!r.isForMainFrame()) return;
                // servidor ainda subindo: mostra aviso e tenta de novo
                String url = r.getUrl().toString();
                v.loadDataWithBaseURL(null, WAIT, "text/html", "utf-8", null);
                handler.postDelayed(() -> v.loadUrl(url), 700);
            }
        });

        web.setWebChromeClient(new WebChromeClient() {
            @Override
            public boolean onShowFileChooser(WebView v, ValueCallback<Uri[]> cb, FileChooserParams params) {
                if (fileCallback != null) fileCallback.onReceiveValue(null);
                fileCallback = cb;
                try {
                    startActivityForResult(params.createIntent(), 1);
                } catch (Exception ex) {
                    fileCallback = null;
                    return false;
                }
                return true;
            }
        });

        web.setDownloadListener((url, ua, disposition, mime, length) -> {
            if ("application/pdf".equals(mime)) sharePdf(url, disposition);
            else saveDownload(url, disposition, mime);
        });

        setContentView(web);
        if (saved != null) web.restoreState(saved);
        else web.loadUrl(HOME);
    }

    // Backup do admin: baixa com o cookie da sessão e grava na pasta Download.
    private void saveDownload(String url, String disposition, String mime) {
        String cookie = CookieManager.getInstance().getCookie(url);
        String name = URLUtil.guessFileName(url, disposition, mime);
        toast("Gerando backup…");
        new Thread(() -> {
            try {
                HttpURLConnection c = (HttpURLConnection) new URL(url).openConnection();
                if (cookie != null) c.setRequestProperty("Cookie", cookie);
                ContentValues v = new ContentValues();
                v.put(MediaStore.Downloads.DISPLAY_NAME, name);
                v.put(MediaStore.Downloads.MIME_TYPE, mime);
                Uri dest = getContentResolver().insert(MediaStore.Downloads.EXTERNAL_CONTENT_URI, v);
                try (InputStream in = c.getInputStream(); OutputStream out = getContentResolver().openOutputStream(dest)) {
                    byte[] buf = new byte[64 * 1024];
                    for (int n; (n = in.read(buf)) > 0; ) out.write(buf, 0, n);
                }
                toast("Backup salvo em Download: " + name);
            } catch (Exception e) {
                toast("Falha ao salvar o backup: " + e.getMessage());
            }
        }).start();
    }

    // Relatórios: baixa o PDF com o cookie da sessão para o cache e abre o "Compartilhar" do Android.
    private void sharePdf(String url, String disposition) {
        String cookie = CookieManager.getInstance().getCookie(url);
        String name = URLUtil.guessFileName(url, disposition, "application/pdf");
        toast("Gerando PDF…");
        new Thread(() -> {
            try {
                File dir = new File(getCacheDir(), "pdf");
                dir.mkdirs();
                File[] old = dir.listFiles();
                if (old != null) for (File f : old) f.delete(); // ponytail: guarda só o último PDF
                File out = new File(dir, name);
                HttpURLConnection c = (HttpURLConnection) new URL(url).openConnection();
                c.setInstanceFollowRedirects(false);
                if (cookie != null) c.setRequestProperty("Cookie", cookie);
                if (c.getResponseCode() != 200 || !String.valueOf(c.getContentType()).startsWith("application/pdf")) {
                    toast("Sessão do admin encerrada. Entre novamente e tente de novo.");
                    return;
                }
                try (InputStream in = c.getInputStream(); OutputStream o = new FileOutputStream(out)) {
                    byte[] buf = new byte[64 * 1024];
                    for (int n; (n = in.read(buf)) > 0; ) o.write(buf, 0, n);
                }
                Intent send = new Intent(Intent.ACTION_SEND)
                        .setType("application/pdf")
                        .putExtra(Intent.EXTRA_STREAM, PdfProvider.uriFor(out))
                        .putExtra(Intent.EXTRA_SUBJECT, "Cantina - " + name.replace(".pdf", ""))
                        .addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION);
                handler.post(() -> startActivity(Intent.createChooser(send, "Enviar relatório")));
            } catch (Exception e) {
                toast("Falha ao gerar o PDF: " + e.getMessage());
            }
        }).start();
    }

    private void toast(String msg) {
        handler.post(() -> Toast.makeText(this, msg, Toast.LENGTH_LONG).show());
    }

    @Override
    protected void onActivityResult(int req, int res, Intent data) {
        if (req == 1 && fileCallback != null) {
            fileCallback.onReceiveValue(WebChromeClient.FileChooserParams.parseResult(res, data));
            fileCallback = null;
        }
    }

    @Override
    protected void onPause() {
        super.onPause();
        CookieManager.getInstance().flush();
    }

    @Override
    protected void onSaveInstanceState(Bundle out) {
        super.onSaveInstanceState(out);
        web.saveState(out);
    }

    @Override
    public void onBackPressed() {
        if (web.canGoBack()) web.goBack();
        else moveTaskToBack(true); // mantém o pedido em andamento
    }
}
