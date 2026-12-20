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
        setIntent(intent);
        resume.countDown();
    }

    // Only the hosted test application. No address, port or data comes
    // from the launching activity. Require a reply unique to the direct path.
    private void direct(TextView view) {
        new Thread(() -> {
            try (DatagramSocket socket = new DatagramSocket()) {
                socket.connect(InetAddress.getByName("192.0.2.1"),49100);
                socket.setSoTimeout(20000);
                byte[] request=("direct-"+getPackageName()).getBytes(StandardCharsets.US_ASCII);
                socket.send(new DatagramPacket(request,request.length));
                for (String phase : new String[]{"active","complete"}) {
                    DatagramPacket reply=new DatagramPacket(new byte[64],64);
                    socket.receive(reply);
                    String text=new String(reply.getData(),0,reply.getLength(),StandardCharsets.US_ASCII);
                    if (!text.equals(phase)) throw new IllegalStateException("wrong path");
                    byte[] ack=("confirmed-"+phase).getBytes(StandardCharsets.US_ASCII);
                    socket.send(new DatagramPacket(ack,ack.length));
                }
                runOnUiThread(() -> view.setText("Direct exchange confirmed"));
            } catch (Exception e) {
                runOnUiThread(() -> view.setText("Direct exchange failed"));
            }
        }).start();
    }

    private void paired(TextView view, boolean authentication) {
        new Thread(() -> {
            String companion = authentication ? "authentication" : "matchmaking";
            try {
                for (String role : new String[]{"gameplay", companion}) {
                    String host = role.equals("gameplay") ? "192.0.2.1" :
                        (authentication ? "192.0.2.3" : "192.0.2.4");
                    try (DatagramSocket socket = new DatagramSocket()) {
                        socket.connect(InetAddress.getByName(host),49100);
                        socket.setSoTimeout(5000);
                        byte[] request = role.getBytes(StandardCharsets.US_ASCII);
                        socket.send(new DatagramPacket(request,request.length));
                        DatagramPacket reply = new DatagramPacket(new byte[64],64);
                        socket.receive(reply);
                        String text = new String(reply.getData(),0,reply.getLength(),StandardCharsets.US_ASCII);
                        if (!text.equals(role+"-confirmed")) throw new IllegalStateException("wrong origin");
                    }
                }
                runOnUiThread(() -> view.setText(companion+" pair confirmed"));
            } catch (Exception e) {
                runOnUiThread(() -> view.setText(companion+" pair failed"));
            }
        }).start();
    }

    @Override public void onCreate(Bundle state) {
        super.onCreate(state);
        TextView view=new TextView(this);
        view.setText("Waiting");
        setContentView(view);
        final boolean ipv6 = getIntent().getBooleanExtra("ipv6",false);
        final boolean dual = getIntent().getBooleanExtra("dual",false);
        if (dual && getIntent().getBooleanExtra("paired",false)) {
            paired(view,getIntent().getBooleanExtra("authentication",false));
            return;
        }
        if (getIntent().getBooleanExtra("direct",false)) {
            if (!ipv6 && !dual) direct(view);
            return;
        }
        new Thread(() -> {
            String result;
            int round=0;
            int waiting=-1;
            try (DatagramSocket first = new DatagramSocket();
                 DatagramSocket second = new DatagramSocket();
                 DatagramSocket third = new DatagramSocket();
                 DatagramSocket fourth = new DatagramSocket();
                 DatagramSocket extra = new DatagramSocket()) {
                DatagramSocket[] sockets={first,second,third,fourth};
                InetAddress destination=InetAddress.getByName(ipv6 ? "2001:db8:90::2" : "192.0.2.1");
                for (int index=0; index<sockets.length; index++) {
                    DatagramSocket socket=sockets[index];
                    socket.connect(dual && index>=2 ? InetAddress.getByName("192.0.2.2") : destination,49100);
                    socket.setSoTimeout(3000);
                }
                for (int i=0;i<10;i++) {
                    round=i;
                    if (i==5) {
                        // A fifth socket must not displace a live flow or reach the origin.
                        extra.connect(destination,49100);
                        extra.setSoTimeout(350);
                        extra.send(new DatagramPacket(new byte[]{1},1));
                        try {
                            extra.receive(new DatagramPacket(new byte[64],64));
                            throw new IllegalStateException("Exceeded flow cap");
                        } catch (SocketTimeoutException expected) { }
                        runOnUiThread(() -> view.setText("Four flows at five echoes each"));
                        if (!resume.await(100,java.util.concurrent.TimeUnit.SECONDS)) throw new IllegalStateException("migration timeout");
                    }
                    byte[][] payload=new byte[sockets.length][];
                    for (int k=0;k<sockets.length;k++) {
                        payload[k]=(getPackageName()+"-"+k+"-"+i).getBytes(StandardCharsets.US_ASCII);
                        sockets[k].send(new DatagramPacket(payload[k],payload[k].length));
                    }
                    for (int k=sockets.length-1;k>=0;k--) {
                        DatagramPacket reply=new DatagramPacket(new byte[256],256);
                        waiting=k;
                        sockets[k].receive(reply);
                        if (!Arrays.equals(payload[k],Arrays.copyOf(reply.getData(),reply.getLength()))) {
                            throw new IllegalStateException("mismatched reply");
                        }
                    }
                }
                result="Four flows at ten echoes each";
            } catch (Exception e) {
                result=getPackageName().endsWith(".other") ? "No relay response" :
                    "round="+round+" slot="+waiting+" "+e.getClass().getSimpleName();
            }
            final String output=result;
            runOnUiThread(() -> view.setText(output));
        }).start();
    }
}
