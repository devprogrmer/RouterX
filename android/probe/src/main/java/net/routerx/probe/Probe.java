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

    // Fixed hosted origins only. Even a forged reply cannot choose a target.
    private void downloads() throws java.io.IOException {
        try (DatagramSocket socket = new DatagramSocket()) {
            socket.setSoTimeout(5000);
            socket.connect(InetAddress.getByName("192.0.2.5"),49100);
            byte[] request=("update-"+getPackageName()).getBytes(StandardCharsets.US_ASCII);
            socket.send(new DatagramPacket(request,request.length));
            DatagramPacket reply=new DatagramPacket(new byte[64],64);
            socket.receive(reply);
            if (!"update-direct".equals(new String(reply.getData(),0,reply.getLength(),StandardCharsets.US_ASCII))) {
                throw new java.io.IOException("wrong update path");
            }
        }
        // Two uncached A lookups for assets.routerx.test in the isolated lab.
        try (DatagramSocket dns = new DatagramSocket()) {
            dns.setSoTimeout(5000);
            dns.connect(InetAddress.getByName("192.0.2.53"),49053);
            for (int last : new int[]{6,7}) {
                byte[] query={42,(byte)last,1,0,0,1,0,0,0,0,0,0,6,'a','s','s','e','t','s',
                    7,'r','o','u','t','e','r','x',4,'t','e','s','t',0,0,1,0,1};
                dns.send(new DatagramPacket(query,query.length));
                byte[] answer=new byte[query.length+17];
                DatagramPacket response=new DatagramPacket(answer,answer.length);
                dns.receive(response);
                byte[] record={(byte)192,12,0,1,0,1,0,0,0,0,0,4,(byte)192,0,2,(byte)last};
                query[2]=(byte)0x85;
                query[7]=1;
                if (response.getLength()!=query.length+record.length ||
                    !Arrays.equals(query,Arrays.copyOf(answer,query.length)) ||
                    !Arrays.equals(record,Arrays.copyOfRange(answer,query.length,response.getLength()))) {
                    throw new java.io.IOException("unexpected DNS answer");
                }
                InetAddress host=InetAddress.getByAddress(Arrays.copyOfRange(answer,response.getLength()-4,response.getLength()));
                try (Socket tcp=new Socket()) {
                    tcp.connect(new InetSocketAddress(host,49100),5000);
                    tcp.setSoTimeout(5000);
                    tcp.getOutputStream().write(last);
                    byte[] data=new byte[65536];
                    new java.io.DataInputStream(tcp.getInputStream()).readFully(data);
                    for (byte value : data) if (value!=last) throw new java.io.IOException("wrong bulk path");
                }
            }
        }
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
                if (authentication) downloads();
                runOnUiThread(() -> view.setText(companion+" pair confirmed"));
            } catch (Exception e) {
                runOnUiThread(() -> view.setText(companion+" pair failed"));
            }
        }).start();
    }

    private void tcp(TextView view, boolean directPath) {
        new Thread(() -> {
            try {
                for (int i=0; i<(directPath ? 1 : 4); i++) {
                    try (Socket s = new Socket()) {
                        s.connect(new InetSocketAddress("192.0.2.1",49100),5000);
                        s.setSoTimeout(12000);
                        java.io.DataInputStream in = new java.io.DataInputStream(s.getInputStream());
                        if (in.readUnsignedByte() != (directPath ? 99 : 41+i))
                            throw new IllegalStateException("wrong path");
                        if (directPath) {
                            s.getOutputStream().write(100);
                            s.shutdownOutput();
                            if (in.read()!=-1) throw new IllegalStateException();
                        } else if (i==0) {
                            byte[] data = new byte[524288];
                            for (int j=0;j<data.length;j++) data[j]=(byte)(j*31);
                            s.getOutputStream().write(data);
                            s.shutdownOutput();
                            Thread.sleep(250);
                            byte[] reply = new byte[data.length];
                            in.readFully(reply);
                            if (!Arrays.equals(data,reply) || in.read()!=-1) throw new IllegalStateException();
                        } else if (i==1) {
                            if (in.read()!=-1) throw new IllegalStateException();
                            s.getOutputStream().write(77);
                            s.shutdownOutput();
                        } else if (i==2) {
                            s.getOutputStream().write(78);
                            try {
                                if (in.read()!=-1) throw new IllegalStateException();
                            } catch (SocketException expected) { }
                        } else {
                            runOnUiThread(() -> view.setText("TCP live"));
                            try {
                                if (in.read()!=-1) throw new IllegalStateException();
                            } catch (SocketException expected) { }
                        }
                    }
                }
                runOnUiThread(() -> view.setText(directPath ? "TCP direct" : "TCP stopped"));
            } catch (Exception e) {
                runOnUiThread(() -> view.setText("TCP failed " + e.getClass().getSimpleName()));
            }
        }).start();
    }

    @Override public void onCreate(Bundle state) {
        super.onCreate(state);
        TextView view=new TextView(this);
        view.setText("Waiting");
        setContentView(view);
        if (getIntent().getBooleanExtra("mixed",false)) {
            new Thread(() -> {
                try (Socket stream = new Socket()) {
                    stream.connect(new InetSocketAddress("192.0.2.1",49100),5000);
                    stream.setSoTimeout(6000);
                    if (stream.getInputStream().read()!=65) throw new IllegalStateException();
                    String[] hosts={"192.0.2.1","2001:db8:90::2","192.0.2.1"};
                    for (int i=0;i<hosts.length;i++) {
                        try (DatagramSocket socket=new DatagramSocket()) {
                            socket.connect(InetAddress.getByName(hosts[i]),49110+i);
                            socket.setSoTimeout(5000);
                            byte[] data=new byte[1150];
                            Arrays.fill(data,(byte)(70+i));
                            socket.send(new DatagramPacket(data,data.length));
                            DatagramPacket reply=new DatagramPacket(new byte[1151],1151);
                            socket.receive(reply);
                            data[0]++;
                            if (reply.getLength()!=1150 || !Arrays.equals(data,Arrays.copyOf(reply.getData(),1150)))
                                throw new IllegalStateException();
                        }
                    }
                    stream.getOutputStream().write(66);
                    if (stream.getInputStream().read()!=67) throw new IllegalStateException();
                    runOnUiThread(() -> view.setText("Mixed confirmed"));
                } catch (Exception e) {
                    runOnUiThread(() -> view.setText("Mixed failed"));
                }
            }).start();
            return;
        }
        if (getIntent().getBooleanExtra("tcp",false)) {
            tcp(view,getIntent().getBooleanExtra("ordinary",false));
            return;
        }
        final boolean ipv6 = getIntent().getBooleanExtra("ipv6",false);
        final boolean dual = getIntent().getBooleanExtra("dual",false);
        if (dual && getIntent().getBooleanExtra("downloads",false)) {
            new Thread(() -> {
                try {
                    downloads();
                    runOnUiThread(() -> view.setText("Downloads direct"));
                } catch (Exception e) {
                    runOnUiThread(() -> view.setText("Download check failed"));
                }
            }).start();
            return;
        }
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
