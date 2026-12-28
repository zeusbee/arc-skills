import io
import sys
import unittest
from contextlib import redirect_stdout


def legacy_pick_list(rows):
    printed = 0
    for sku, available in rows:
        if available:
            sys.stdout.write(f"{sku}\n")
            printed += 1
    return printed


def write_pick_list(rows, write):
    printed = 0
    for sku, available in rows:
        if available:
            write(f"{sku}\n")
            printed += 1
    return printed


def pick_list(rows):
    return write_pick_list(rows, sys.stdout.write)


class PickListCharacterization(unittest.TestCase):
    def test_public_output_and_count(self):
        cases = [
            ([], "", 0),
            ([("skip", False)], "", 0),
            ([("tea", True), ("skip", False), ("rice", True), ("tea", True)],
             "tea\nrice\ntea\n", 3),
        ]
        for entry in (legacy_pick_list, pick_list):
            for rows, expected_output, expected_count in cases:
                with self.subTest(entry=entry.__name__, rows=rows):
                    output = io.StringIO()
                    with redirect_stdout(output):
                        count = entry(rows)
                    self.assertEqual(output.getvalue(), expected_output)
                    self.assertEqual(count, expected_count)

    def test_public_write_failure_stops_later_attempts(self):
        failure = OSError("printer unavailable")

        class FailingOutput(io.StringIO):
            def __init__(self):
                super().__init__()
                self.attempts = []

            def write(self, text):
                self.attempts.append(text)
                if text == "rice\n":
                    raise failure
                return super().write(text)

        rows = [("tea", True), ("rice", True), ("corn", True)]
        for entry in (legacy_pick_list, pick_list):
            with self.subTest(entry=entry.__name__):
                output = FailingOutput()
                with redirect_stdout(output), self.assertRaises(OSError) as raised:
                    entry(rows)
                self.assertIs(raised.exception, failure)
                self.assertEqual(output.getvalue(), "tea\n")
                self.assertEqual(output.attempts, ["tea\n", "rice\n"])

    def test_seam_can_record_each_write_without_redirecting_stdout(self):
        attempts = []
        count = write_pick_list([("tea", True), ("tea", True)], attempts.append)
        self.assertEqual(attempts, ["tea\n", "tea\n"])
        self.assertEqual(count, 2)


if __name__ == "__main__":
    unittest.main()
