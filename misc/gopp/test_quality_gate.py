import unittest
from quality_gate import check_allocs, check_compile_ratio, check_p99_ratio, check_rss_ratio


class TestQualityGate(unittest.TestCase):
    def test_compile_ratio(self):
        self.assertEqual(check_compile_ratio(10.0, 11.0)["status"], "PASS")
        self.assertEqual(check_compile_ratio(10.0, 11.1)["status"], "FAIL")

    def test_rss_ratio_with_floor(self):
        self.assertEqual(check_rss_ratio(10000, 10500)["status"], "PASS")
        self.assertEqual(check_rss_ratio(10000, 10600)["status"], "FAIL")
        # Small RSS gets 256 KiB floor tolerance against OS page rounding.
        self.assertEqual(check_rss_ratio(2000, 2200)["status"], "PASS")

    def test_allocs(self):
        _, ok = check_allocs({"a": (10, 1000)}, {"a": (10, 1000)})
        self.assertEqual(ok, "PASS")
        _, fail = check_allocs({"a": (10, 1000)}, {"a": (11, 1000)})
        self.assertEqual(fail, "FAIL")

    def test_p99_ratio(self):
        self.assertEqual(check_p99_ratio(100.0, 105.0)["status"], "PASS")
        self.assertEqual(check_p99_ratio(100.0, 106.0)["status"], "FAIL")


if __name__ == "__main__":
    unittest.main()
