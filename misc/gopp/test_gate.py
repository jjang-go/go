import unittest
from gate import evaluate


class TestGate(unittest.TestCase):
    def test_previous_catches_loss_even_if_faster_than_stock(self):
        ratios = evaluate([[200, 100, 106, 110, 110]] * 20)
        self.assertEqual(ratios["go"]["status"], "PASS")
        self.assertEqual(ratios["previous"]["status"], "FAIL")
        self.assertEqual(ratios["rust"]["status"], "PASS")
        self.assertEqual(ratios["cpp"]["status"], "PASS")

    def test_stock_independent_and_limit_inclusive(self):
        ratios = evaluate([[99, 100, 105, 100, 100]] * 20)
        self.assertEqual(ratios["go"]["status"], "FAIL")
        self.assertEqual(ratios["previous"]["status"], "PASS")
        self.assertEqual(ratios["rust"]["status"], "PASS")
        self.assertEqual(ratios["cpp"]["status"], "PASS")

    def test_rust_and_cpp_catches_slowdown(self):
        ratios = evaluate([[200, 110, 106, 100, 99]] * 20)
        self.assertEqual(ratios["go"]["status"], "PASS")
        self.assertEqual(ratios["previous"]["status"], "PASS")
        self.assertEqual(ratios["rust"]["status"], "FAIL")
        self.assertEqual(ratios["cpp"]["status"], "FAIL")

    def test_uncertainty(self):
        ratios = evaluate([[100, 100, t, 100, 100] for t in (101, 109)] * 10)
        self.assertEqual(ratios["previous"]["status"], "REVIEW")
        self.assertEqual(ratios["rust"]["status"], "REVIEW")
        self.assertEqual(ratios["cpp"]["status"], "REVIEW")

    def test_incomplete(self):
        with self.assertRaises(ValueError):
            evaluate([[100, 100, 100, 100, 100]] * 19)


if __name__ == "__main__":
    unittest.main()
