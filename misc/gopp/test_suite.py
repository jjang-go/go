import unittest
from suite import evaluate


class TestSuite(unittest.TestCase):
    def test_pass_when_equal_to_stock(self):
        ratios = evaluate([[100, 100, 50, 50]] * 12)
        self.assertEqual(ratios["go"]["status"], "PASS")
        self.assertAlmostEqual(ratios["rust"]["median"], 2.0)
        self.assertAlmostEqual(ratios["cpp"]["median"], 2.0)

    def test_fail_when_slower_than_stock(self):
        ratios = evaluate([[100, 110, 50, 50]] * 12)
        self.assertEqual(ratios["go"]["status"], "FAIL")

    def test_review_when_uncertain(self):
        ratios = evaluate([[100, t, 50, 50] for t in (101, 109)] * 6)
        self.assertEqual(ratios["go"]["status"], "REVIEW")

    def test_wrong_sample_count(self):
        with self.assertRaises(ValueError):
            evaluate([[100, 100, 100, 100]] * 11)


if __name__ == "__main__":
    unittest.main()
