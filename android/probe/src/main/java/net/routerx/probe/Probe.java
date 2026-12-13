package net.routerx.probe;

import android.app.Activity;
import android.os.Bundle;
import android.widget.TextView;
import java.net.*;
import java.util.Arrays;
import java.nio.charset.StandardCharsets;

// CI only. No variable destination or payload can be supplied by another app.
public class Probe extends Activity {
    private final java.util.concurrent.CountDownLatch resume = new java.util.concurrent.CountDownLatch(1);
    @Override protected void onNewIntent(android.content.Intent intent) {
        super.onNewIntent(intent);
        resume.countDown();
    }
    @Override public void onCreate(Bundle state) {
        super.onCreate(state);
        TextView view=new TextView(this);
        view.setText("Waiting");
        setContentView(view);
        final boolean ipv6 = getIntent().getBooleanExtra("ipv6",false);
        new Thread(() -> {
            String result;
            try (DatagramSocket socket = new DatagramSocket()) {
                socket.connect(InetAddress.getByName(ipv6 ? "2001:db8:90::2" : "192.0.2.1"),49100);
                socket.setSoTimeout(2000);
                for (int i=0;i<10;i++) {
                    if (i==5) {
                        
                        runOnUiThread(() -> view.setText("Received five echoes"));
                        
                        if (!resume.await(40,java.util.concurrent.TimeUnit.SECONDS)) throw new IllegalStateException("migration timeout");
                    }
                    byte[] data=(getPackageName()+"-"+i).getBytes(StandardCharsets.US_ASCII);
                    socket.send(new DatagramPacket(data,data.length));
                    DatagramPacket reply=new DatagramPacket(new byte[256],256);
                    socket.receive(reply);
                    if (!Arrays.equals(data,Arrays.copyOf(reply.getData(),reply.getLength()))) {
                        throw new IllegalStateException("mismatched reply");
                    }
                }
                result="Received ten echoes";
            } catch (Exception e) {
                result="No relay response";
            }
            final String output=result;
            runOnUiThread(() -> view.setText(output));
        }).start();
    }
}
