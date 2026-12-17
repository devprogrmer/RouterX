"""Reproduce the explicitly scoped wire-size comparison in docs/TRANSPORT_OPTIONS.md."""
import os
import unittest


def overhead(version, quarter_stream_id=0):
    if version not in (4, 6) or not 0 <= quarter_stream_id < 2**62:
        raise ValueError("invalid packet family or stream identifier")
    ip = 20 if version == 4 else 40
    encoded = next(width for width in (1, 2, 4, 8) if quarter_stream_id < (1 << (8*width-2)))
    udp = ip + 8
    quic = udp + 1 + 8 + 2 + 16 + 1
    http = quic + encoded + 1
    result = {"quic": quic, "connect-udp": http, "connect-ip": http + udp,
              "gre": ip + 4 + udp, "dtls": udp + 1 + 2 + 1 + 16}
    if version == 4:
        result["ip-in-ip"] = ip + udp
    return result


class EnvelopeTests(unittest.TestCase):
    def test_reference(self):
        self.assertEqual(overhead(4), {"quic": 56, "connect-udp": 58, "connect-ip": 86,
                                       "gre": 52, "dtls": 48, "ip-in-ip": 48})
        self.assertEqual(overhead(6), {"quic": 76, "connect-udp": 78, "connect-ip": 126,
                                       "gre": 92, "dtls": 68})
        self.assertEqual(1280 - 1150 - overhead(6)["connect-ip"], 4)
        with open(os.environ["GITHUB_STEP_SUMMARY"], "a", encoding="utf-8") as out:
            print("### T05 modeled overhead in bytes per UDP game payload", file=out)
            for family in (4, 6):
                print(f"- IPv{family} {overhead(family)}", file=out)

    def test_quarter_stream_id(self):
        for value, extra in [(0, 0), (63, 0), (64, 1), (16383, 1), (16384, 3),
                             (2**30-1, 3), (2**30, 7), (2**62-1, 7)]:
            self.assertEqual(overhead(6, value)["connect-ip"], 126 + extra)
        self.assertGreater(1150 + overhead(6, 2**30)["connect-ip"], 1280)
        for version, stream in [(5, 0), (4, -1), (6, 2**62)]:
            with self.assertRaises(ValueError):
                overhead(version, stream)


if __name__ == "__main__":
    unittest.main(verbosity=2)
