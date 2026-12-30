"""uv run --with numpy --with numba python -m unittest discover fix-lyrics/tests (skipped without them)"""
import sys, unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).parent.parent))
try:
    import numpy as np
    import wordtime as W
except ImportError:
    W = None

LABELS = ('-', 'a', 'b', 'c', 'd')


def sung(spans, frames):
    e = np.full((frames, len(LABELS)), -9.0)
    e[:, 0] = -0.1
    for c, a, b in spans:
        e[a:b, 0], e[a:b, LABELS.index(c)] = -9, -0.1
    return e


@unittest.skipUnless(W, 'needs numpy and numba')
class Words(unittest.TestCase):
    def test_words_spell_the_line(self):
        for text in ('Paper lanterns, on the water', '- Oh, well - go', '桜が咲く'):
            self.assertEqual(''.join(W.split(text)).replace(' ', ''), text.replace(' ', ''))

    def test_each_word_where_its_letters_are(self):
        e = sung([('a', 50, 60), ('b', 60, 70), ('c', 100, 110)], 200)
        (first, second), = W.lay(e, LABELS, [(0.8, ['ab', 'c'])])
        self.assertAlmostEqual(first[0], 1.0, delta=0.05)
        self.assertAlmostEqual(second[0], 2.0, delta=0.05)

    def test_a_line_stays_inside_its_own_time(self):
        e = sung([('a', 50, 60), ('a', 400, 410)], 600)
        got = W.lay(e, LABELS, [(1.0, ['a']), (8.0, ['a'])])
        self.assertAlmostEqual(got[0][0][0], 1.0, delta=0.05)
        self.assertAlmostEqual(got[1][0][0], 8.0, delta=0.05)

    def test_a_guessed_line_is_found_anywhere_in_its_span(self):
        e = sung([('a', 50, 60), ('b', 400, 410), ('c', 700, 710)], 900)
        lines = [(1.0, ['a']), (3.0, ['b']), (14.0, ['c'])]
        self.assertAlmostEqual(W.lay(e, LABELS, lines, spans={1: (1.0, 14.0)})[1][0][0], 8.0, delta=0.05)

    def test_says_how_long_somebody_sings_in_a_line(self):
        db = np.full(600, -60.0)
        db[100:150] = -5
        got = W.judge([(1.0, ['a']), (4.0, ['a'])], [[(2.0, 2.1, -1)], [(5.0, 5.1, -1)]], [[None], [None]], db, [['a'], ['a']])
        self.assertEqual([(l['near'], l['voiced']) for l in got['lines']], [(2000, 1.0), (5000, 0.0)])


if __name__ == '__main__':
    unittest.main()
