"""Test that the quickstart shows the declaration and the output of the library desk example."""
from pathlib import Path
import unittest

ROOT = Path(__file__).resolve().parents[1]
EXAMPLE = ROOT / 'examples' / 'library-desk'


class QuickstartTest(unittest.TestCase):
    def test_blocks_are_the_files(self):
        doc = (ROOT / 'docs' / 'QUICKSTART.md').read_text(encoding='utf-8')
        for mark, name in (('text', 'expected.txt'), ('json', 'declaration.json')):
            block = '```%s\n%s```\n' % (mark, (EXAMPLE / name).read_text(encoding='utf-8'))
            self.assertIn(block, doc, name)


if __name__ == '__main__':
    unittest.main()
