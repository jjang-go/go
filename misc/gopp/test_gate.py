import unittest
from gate import evaluate


class TestGate(unittest.TestCase):
    def test_previous_catches_loss_even_if_faster_than_stock(self):
        ratios = evaluate([[200, 100, 106, 95]] * 20)
        self.assertEqual(ratios["go"]["status"], "PASS")
        self.assertEqual(ratios["previous"]["status"], "FAIL")

    def test_stock_independent_and_limit_inclusive(self):
        ratios = evaluate([[99, 100, 105, 70]] * 20)
        self.assertEqual(ratios["go"]["status"], "FAIL")
        self.assertEqual(ratios["previous"]["status"], "PASS")

    def test_uncertainty(self):
        ratios = evaluate([[100, 100, t, 100] for t in (101, 109)] * 10)
        self.assertEqual(ratios["previous"]["status"], "REVIEW")

    def test_incomplete(self):
        with self.assertRaises(ValueError):
            evaluate([[100, 100, 100, 100]] * 19)


if __name__ == "__main__":
    unittest.main()
