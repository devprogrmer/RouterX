package platform

import (
    "bytes"
    "context"
    "encoding/binary"
    "io"
    "os"
    "path/filepath"
    "strings"
    "time"

    "golang.org/x/sys/unix"
)

// An absolute, trusted service directory. Never read a path from SQL or HTTP.
type fileCredentials struct { directory string }

func openCredentialDirectory(path string) (int, error) {
    if !filepath.IsAbs(path) || filepath.Clean(path) != path || path == "/" { return -1, denied }
    const flags = unix.O_DIRECTORY | unix.O_NOFOLLOW | unix.O_CLOEXEC | unix.O_RDONLY
    fd, err := unix.Open("/", flags, 0)
    if err != nil { return -1, denied }
    parts := strings.Split(path[1:], "/")
    uid := uint32(os.Geteuid())
    for i, part := range parts {
        next, err := unix.Openat(fd, part, flags, 0)
        unix.Close(fd)
        if err != nil { return -1, denied }
        fd = next
        var st unix.Stat_t
        if unix.Fstat(fd, &st) != nil || (st.Uid != 0 && st.Uid != uid) ||
            (st.Mode&0022 != 0 && !(st.Uid == 0 && st.Mode&unix.S_ISVTX != 0)) ||
            (i == len(parts)-1 && (st.Uid != uid || st.Mode&0077 != 0)) {
            unix.Close(fd)
            return -1, denied
        }
    }
    return fd, nil
}

// Synthetic envelope only. Bind the opaque reference, expiry and fixed-size
// fixture token to a single immutable inode. Never fall back to an old key.
func (r fileCredentials) WithCredential(ctx context.Context, ref string, use func([]byte) error) (time.Time, error) {
    var zero time.Time
    if ctx.Err() != nil || use == nil || ref == "" || credentialRef(strings.TrimPrefix(ref, "b03-")) != ref {
        return zero, denied
    }
    dir, err := openCredentialDirectory(r.directory)
    if err != nil { return zero, denied }
    defer unix.Close(dir)
    fd, err := unix.Openat(dir, ref, unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_CLOEXEC|unix.O_NONBLOCK, 0)
    if err != nil { return zero, denied }
    f := os.NewFile(uintptr(fd), "gateway")
    defer f.Close()
    header := []byte("RX-FIXTURE-1/"+ref+"\n")
    buf := make([]byte, len(header)+8+32)
    defer clear(buf)
    var before, after unix.Stat_t
    if unix.Fstat(fd, &before) != nil || before.Mode != unix.S_IFREG|0400 ||
        before.Uid != uint32(os.Geteuid()) || before.Nlink != 1 || before.Size != int64(len(buf)) {
        return zero, denied
    }
    if _, err := io.ReadFull(f, buf); err != nil || !bytes.HasPrefix(buf, header) { return zero, denied }
    expires := time.Unix(int64(binary.BigEndian.Uint64(buf[len(header):])), 0)
    key := buf[len(header)+8:]
    if bytes.Equal(key, make([]byte,32)) || !expires.After(time.Now()) ||
        unix.Fstatat(dir, ref, &after, unix.AT_SYMLINK_NOFOLLOW) != nil ||
        before.Dev != after.Dev || before.Ino != after.Ino || before.Ctim != after.Ctim ||
        before.Mtim != after.Mtim || ctx.Err() != nil { return zero, denied }
    if use(key) != nil { return zero, denied }
    return expires, nil
}

func serviceCredentials(path string) CredentialResolver { return fileCredentials{path} }
