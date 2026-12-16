import unittest

from compare_frames import MODES, PAIRS, SIZES, compare, parse


class RegressionGate(unittest.TestCase):
    def setUp(self):
        self.rows = []
        for n in SIZES:
            for m in MODES:
                count = 40000 if m == "diverse" else 37500
                extra = (n+10)*10000 if m in ("correlated", "diverse") else 0
                self.rows.append(f"| {m} | {n} | {count}/40000 | {(n+8)*40000} | {extra} | 1000 | 1100 | 1200 |")

    def test_require_exact_results(self):
        source = "\n".join(self.rows)
        self.assertEqual(len(parse(source)), 12)
        for changed in ("\n".join(self.rows[:-1]), source+"\n"+self.rows[0],
                        source.replace("37500/", "37499/"), source.replace("740000", "740001"),
                        source.replace("1100", "999")):
            with self.assertRaises(ValueError):
                parse(changed)

    def test_robust_to_one_spike_but_fails_sustained_increase(self):
        a = parse("\n".join(self.rows))
        b = parse("\n".join(self.rows))
        a["process"] = dict(cpu_ms=150, rss_kib=2600)
        b["process"] = dict(cpu_ms=210, rss_kib=4000)
        b["shared-64"]["p95_ns"] = 1700
        self.assertTrue(all(r["passed"] for r in compare([a]*PAIRS,[a]*(PAIRS-1)+[b])))
        self.assertEqual(sum(not r["passed"] for r in compare([a]*PAIRS,[b]*PAIRS)), 3)


if __name__ == "__main__":
    unittest.main()
