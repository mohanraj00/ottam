"""The project lists of .github/gates.json."""
import json
import unittest
from fnmatch import fnmatch
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent


class CodePaths(unittest.TestCase):
    """The job suite runs for a change with a path of the list `code`. The gates action compares each path with fnmatch."""

    def setUp(self):
        self.code = json.loads((ROOT / '.github/gates.json').read_text(encoding='utf-8'))['code']

    def is_code(self, path):
        return any(fnmatch(path, pattern) for pattern in self.code)

    def test_a_change_of_only_the_specification_starts_the_suite(self):
        for path in ['SPEC.md', 'docs/contracts/store.md', 'conformance/README.md', 'conformance/vectors/10-replay/a.json']:
            with self.subTest(path=path):
                self.assertTrue(self.is_code(path))

    def test_a_status_document_is_not_code(self):
        self.assertFalse(self.is_code('docs/STATUS.md'))


if __name__ == '__main__':
    unittest.main()
