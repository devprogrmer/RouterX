package net.routerx.probe;

import android.app.Activity;
import android.os.Bundle;
import android.widget.TextView;
import java.net.*;
import java.util.Arrays;
import java.nio.charset.StandardCharsets;

// CI only. No variable destination or payload can be supplied by another app.
public class Probe extends Activity {
    @Override public void onCreate(Bundle state) {
        super.onCreate(state);
        TextView view=new TextView(this);
        view.setText("Waiting");
        setContentView(view);
        new Thread(() -> {
            String result;
            try (DatagramSocket socket = new DatagramSocket()) {
                socket.connect(InetAddress.getByName("192.0.2.1"),49100);
                socket.setSoTimeout(2000);
                for (int i=0;i<10;i++) {
                    if (i==5) {
                        java.io.File resume=new java.io.File(getFilesDir(),"resume");
                        runOnUiThread(() -> view.setText("Received five echoes"));
                        for(int j=0;j<800 && !resume.exists();j++) Thread.sleep(50);
                        if (!resume.exists()) throw new IllegalStateException("migration timeout");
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

