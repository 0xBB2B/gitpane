import importlib.util
import os
import unittest

_spec = importlib.util.spec_from_file_location(
    "ansi2site", os.path.join(os.path.dirname(os.path.abspath(__file__)), "ansi2site.py"))
ansi2site = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(ansi2site)

RED = "\x1b[38;5;196m"
RED_HEX = ansi2site.c256(196)


class ParseTest(unittest.TestCase):
    def test_color_carries_over_to_next_line(self):
        grid = ansi2site.parse(RED + "ab\ncd")
        self.assertEqual(grid[0][0][1].fg, RED_HEX)
        self.assertEqual(grid[1][0][0], "c")
        self.assertEqual(grid[1][0][1].fg, RED_HEX)

    def test_reset_after_full_row_applies_to_next_line(self):
        grid = ansi2site.parse(RED + "a" * 128 + "\x1b[0m\nb")
        self.assertEqual(grid[0][127][1].fg, RED_HEX)
        self.assertEqual(grid[1][0][0], "b")
        self.assertIsNone(grid[1][0][1].fg)

    def test_overflow_chars_dropped_not_wrapped(self):
        grid = ansi2site.parse("a" * 128 + "XYZ\nb")
        self.assertEqual(grid[0][127][0], "a")
        self.assertEqual(grid[1][0][0], "b")
        for ch, _ in (c for c in grid[1] if c is not None):
            self.assertNotIn(ch, "XYZ")
        self.assertEqual(grid[2][0][0], " ")


if __name__ == "__main__":
    unittest.main()
