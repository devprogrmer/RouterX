"""Bounded, read-only binary header inspection, without executing payloads."""
import hashlib
import io
import zipfile


def check_elf(data, expected):
    if (len(data) < 64 or data[:7] != b"\x7fELF\x02\x01\x01" or
            int.from_bytes(data[16:18], "little") not in (2, 3) or
            int.from_bytes(data[18:20], "little") != expected):
        raise ValueError("unexpected ELF class, byte order, image type or machine")


def check_pe(data, installer):
    if len(data) < 64 or data[:2] != b"MZ":
        raise ValueError("missing DOS header")
    offset = int.from_bytes(data[60:64], "little")
    if offset < 64 or offset+24 > len(data) or data[offset:offset+4] != b"PE\0\0":
        raise ValueError("missing PE header")
    machine = int.from_bytes(data[offset+4:offset+6], "little")
    if machine == 0x8664:
        return "x86_64"
    # NSIS can use an x86 bootstrapper for an x64 application.
    if installer and machine == 0x014c:
        return "x86"
    raise ValueError("unexpected Windows machine type")


def check_mobile(extension, data):
    prefix = "base/" if extension == "aab" else ""
    expected = {prefix+"lib/"+abi+"/librouterx_mobile.so": machine
                for abi, machine in (("arm64-v8a", 183), ("x86_64", 62))}
    with zipfile.ZipFile(io.BytesIO(data)) as archive:
        names = [name for name in archive.namelist() if name.endswith("/librouterx_mobile.so")]
        if sorted(names) != sorted(expected):
            raise ValueError("missing, unexpected or duplicate JNI library")
        hashes = {}
        for path, machine in expected.items():
            entry = archive.getinfo(path)
            if not 64 <= entry.file_size <= 64*1024**2:
                raise ValueError("invalid native library size")
            raw = archive.read(entry)
            check_elf(raw, machine)
            hashes[path] = hashlib.sha256(raw).hexdigest()
        return hashes
