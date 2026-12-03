package app.cantina;

import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.app.Service;
import android.content.Intent;
import android.content.pm.ServiceInfo;
import android.os.Build;
import android.os.IBinder;
import android.util.Log;

import java.io.File;

/** Mantém o servidor Go (vendas :8080 + admin :8081) rodando em primeiro plano. */
public class CantinaService extends Service {
    private Process proc;
    private volatile boolean stopped;

    @Override
    public int onStartCommand(Intent intent, int flags, int startId) {
        NotificationManager nm = getSystemService(NotificationManager.class);
        nm.createNotificationChannel(new NotificationChannel("cantina", "Cantina em execução", NotificationManager.IMPORTANCE_LOW));
        Notification n = new Notification.Builder(this, "cantina")
                .setSmallIcon(R.drawable.ic_notif)
                .setContentTitle("Cantina em execução")
                .setContentText("Sistema de vendas ativo neste tablet")
                .setOngoing(true)
                .setContentIntent(PendingIntent.getActivity(this, 0, new Intent(this, MainActivity.class), PendingIntent.FLAG_IMMUTABLE))
                .build();
        if (Build.VERSION.SDK_INT >= 34) startForeground(1, n, ServiceInfo.FOREGROUND_SERVICE_TYPE_SPECIAL_USE);
        else startForeground(1, n);

        synchronized (this) {
            if (proc == null) new Thread(this::supervise, "cantina-server").start();
        }
        return START_STICKY;
    }

    // Inicia o servidor e o reinicia se ele cair.
    private void supervise() {
        File data = new File(getFilesDir(), "data");
        String bin = getApplicationInfo().nativeLibraryDir + "/libcantina.so";
        while (!stopped) {
            try {
                Process p = new ProcessBuilder(bin, "app", "-data", data.getAbsolutePath())
                        .redirectErrorStream(true)
                        .redirectOutput(new File(getFilesDir(), "servidor.log"))
                        .start();
                synchronized (this) { proc = p; }
                int code = p.waitFor();
                Log.w("Cantina", "servidor terminou com código " + code);
            } catch (Exception e) {
                Log.e("Cantina", "falha ao iniciar o servidor", e);
            }
            // ponytail: reinício a cada 3s; se a porta estiver ocupada por outra instância, ela continua atendendo.
            try { Thread.sleep(3000); } catch (InterruptedException e) { return; }
        }
    }

    @Override
    public void onDestroy() {
        stopped = true;
        synchronized (this) { if (proc != null) proc.destroy(); }
        super.onDestroy();
    }

    @Override
    public IBinder onBind(Intent intent) { return null; }
}
