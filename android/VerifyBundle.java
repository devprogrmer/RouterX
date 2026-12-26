import java.io.OutputStream;
import java.security.MessageDigest;
import java.util.HexFormat;
import java.util.jar.JarFile;

// Verify the contents of every payload entry, including additions made after signing.
class VerifyBundle {
    public static void main(String[] args) throws Exception {
        int count = 0;
        try (var jar = new JarFile(args[0], true)) {
            var files = jar.entries();
            while (files.hasMoreElements()) {
                var file = files.nextElement();
                if (file.isDirectory() || file.getName().matches("META-INF/(MANIFEST[.]MF|FIXTURE[.](RSA|SF))"))
                    continue;
                try (var input = jar.getInputStream(file)) {
                    input.transferTo(OutputStream.nullOutputStream());
                }
                var certs = file.getCertificates();
                if (certs == null || certs.length != 1) throw new SecurityException("Unsigned entry");
                var hash = MessageDigest.getInstance("SHA-256").digest(certs[0].getEncoded());
                if (!HexFormat.of().formatHex(hash).equals(args[1])) throw new SecurityException("Signer");
                count++;
            }
        }
        if (count == 0) throw new SecurityException("Empty bundle");
    }
}
