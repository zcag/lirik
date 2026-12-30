"""python3 -m unittest discover fix-lyrics/tests"""
import importlib.machinery, importlib.util, unittest
from pathlib import Path

loader = importlib.machinery.SourceFileLoader('lyrics_tool', str(Path(__file__).parent.parent / 'lyrics'))
spec = importlib.util.spec_from_loader('lyrics_tool', loader)
L = importlib.util.module_from_spec(spec)
loader.exec_module(L)

SONG = ['Paper lanterns on the water', 'Drifting where the river bends', 'Every light a little farther', 'Paper lanterns on the water']


def sung(lines, starts, step=0.4):
    return [{'word': w, 'start': t + k * step, 'end': t + k * step + 0.3} for l, t in zip(lines, starts) for k, w in enumerate(l.split())]


class Reading(unittest.TestCase):
    def test_lrc(self):
        got = L.lines_of('[ar:Somebody]\n[00:05.00][00:20.50]Again\n[00:01.00]<00:01.00>First <00:01.50>line\n')
        self.assertEqual(got, [(1.0, 'First line'), (5.0, 'Again'), (20.5, 'Again')])

    def test_a_line_shown_in_parts_is_put_together(self):
        self.assertEqual(L.whole([{'at': 1, 'text': 'one half,'}, {'at': 3, 'text': 'and the other', 'cont': True}, {'text': 'next'}]),
                         [{'at': 1, 'text': 'one half, and the other'}, {'text': 'next'}])

    def test_plain(self):
        self.assertEqual(L.lines_of('One\nTwo [live]\n'), [(None, 'One'), (None, 'Two [live]')])

    def test_stamps_never_round_to_sixty_seconds(self):
        self.assertEqual(L.lrc([(59.999, 'a'), (61.234, 'b')]), '[01:00.00]a\n[01:01.23]b')

    def test_captions(self):
        got = L.cues({'events': [{'tStartMs': 0, 'segs': [{'utf8': '[Music]'}]}, {'tStartMs': 900, 'segs': [{'utf8': '(applause)'}]}, {'tStartMs': 950},
                                 {'tStartMs': 1500, 'segs': [{'utf8': '♪ Paper lanterns\n'}, {'utf8': 'on the water (water) ♪'}]}]})
        self.assertEqual(got, [(1.5, 'Paper lanterns on the water (water)')])

    def test_words_in_any_script(self):
        self.assertEqual(L.tokens("Işıklar söndü, ça va?"), ['isiklar', 'sondu', 'ca', 'va'])
        self.assertEqual(L.tokens('Ой у лузі'), ['ои', 'у', 'лузі'])
        self.assertEqual(L.tokens('桜 さくら'), ['桜', 'さ', 'く', 'ら'])


class Language(unittest.TestCase):
    def test_one(self):
        for lang, lines in {'en': SONG + ['And you and I are in the rain', 'I dont know what it is'], 'tr': ['Bir gün daha geçti', 'Sen yoksun yanımda', 'Işıklar söndü'],
                            'fr': ['Je ne sais pas où tu vas', 'La nuit est dans la ville', 'Et moi je suis avec toi'], 'pt': ['Eu não sei o que você tem', 'A noite é minha e sua', 'Tudo que eu quero com você'],
                            'ja': ['桜が咲く', '春の風'], 'ko': ['봄이 오면', '꽃이 피고'], 'uk': ['Ой у лузі', 'Червона калина їде']}.items():
            self.assertEqual(L.langs_of(lines), [lang], lines)

    def test_two(self):
        self.assertEqual(set(L.langs_of(['The rain is on the road', 'And you are in my mind', 'Bir gün daha geçti', 'Sen ve ben yok'])), {'en', 'tr'})

    def test_unknown_is_left_to_whisper(self):
        self.assertEqual(L.langs_of(['La la la']), [None])


class Heard(unittest.TestCase):
    def test_made_up_credits_and_loops_go(self):
        words = [{'word': w} for w in 'Drifting on thanks for watching na na na na na'.split()]
        self.assertEqual([w['word'] for w in L.real(words)], ['Drifting', 'on', 'na', 'na'])


    def test_only_the_stretch_of_unheard_lines_is_read_again(self):
        self.assertEqual(L.unheard(SONG, sung(SONG, [10, 14, 18, 40]), 60), [])
        (lo, hi), = L.unheard(SONG[:3], sung([SONG[0], SONG[2]], [10, 30]), 60)
        self.assertTrue(10 < lo < 13 and hi == 30)
        self.assertEqual(L.unheard(SONG[:2], [], 60), [(0.0, 60)])


class Timing(unittest.TestCase):
    def test_every_line_lands_where_it_is_sung(self):
        starts = [10, 14, 18, 40]
        self.assertEqual(L.timed([(None, l) for l in SONG], sung(SONG, starts), 60)[0], starts)

    def test_misheard_words_still_count(self):
        heard = sung(['Paper lantern son the water', 'Drifted where the reever bends', 'Every light a little father'], [10, 14, 18])
        self.assertEqual(L.timed([(None, l) for l in SONG[:3]], heard, 30)[0], [10, 14, 18])

    def test_words_the_lyrics_do_not_have_are_skipped(self):
        heard = sung(['well hello everybody tonight', *SONG[:2]], [1, 10, 14])
        self.assertEqual(L.timed([(None, l) for l in SONG[:2]], heard, 30)[0], [10, 14])

    def test_unheard_lines_are_spread_or_keep_their_stamp(self):
        rows = [(None, SONG[0]), (None, 'Zzyx'), (None, 'Qwop'), (None, SONG[2])]
        at, m = L.timed(rows, sung([SONG[0], SONG[2]], [10, 20]), 30)
        self.assertEqual((at[0], at[3]), (10, 20))
        self.assertTrue(10 < at[1] < at[2] < 20)
        rows[1] = (13.5, 'Zzyx')
        self.assertEqual(L.timed(rows, sung([SONG[0], SONG[2]], [10, 20]), 30)[0][1], 13.5)

    def test_two_heard_words_for_one(self):
        at, m = L.timed([(None, 'Everyday we wander')], sung(['every day we wander'], [5]), 9)
        self.assertEqual((at, len(m[0])), ([5], 3))

    def test_japanese_by_character(self):
        self.assertEqual(L.timed([(None, '桜が咲く'), (None, '春の風')], [{'word': '桜が', 'start': 1, 'end': 2}, {'word': '咲く', 'start': 2, 'end': 3}, {'word': '春の風', 'start': 6, 'end': 9}], 12)[0], [1, 6])


class Checking(unittest.TestCase):
    def test_flags(self):
        heard = sung(SONG[:2] + ['mumble'], [10, 14, 18])
        got = [f[4] for f in L.judged([(10, SONG[0]), (16, SONG[1]), (18, SONG[2])], heard)]
        self.assertEqual(got, ['', 'SLIP', 'LOW'])

    def test_of_two_identical_lines_the_one_at_the_stamp(self):
        heard = sung([SONG[0]], [40])
        got = L.judged([(10, SONG[0]), (40, SONG[0])], heard)
        self.assertEqual([f[4] for f in got], ['LOW', ''])


class Fitting(unittest.TestCase):
    VERSES = ['Paper lanterns on the water', 'Drifting where the river bends', 'Tell the baker keep it burning', 'Seven candles for my friends',
              'Morning finds an empty harbour', 'Nobody is rowing home']

    def fit(self, found, heard, length=60):
        was = L.heard_words, L.duration
        L.heard_words, L.duration = (lambda *a: heard), (lambda wav: length)
        try:
            return L.fitted('rec.wav', [{'record': str(k), 'lines': lines} for k, lines in enumerate(found)], ['en'])
        finally:
            L.heard_words, L.duration = was

    def test_names_to_search(self):
        got = L.names_of('"Paper Lanterns" (Live) | A Porch Cover', 'The Rowers')
        self.assertIn('Paper Lanterns', got)
        self.assertIn('A Porch Cover', got)
        self.assertNotIn('The Rowers', got)

    def test_verses_are_left_out_and_repeated_as_sung(self):
        v = self.VERSES
        sings = [v[0], v[1], v[4], v[5], v[0], v[1]]
        got = self.fit([v], sung(sings, [5, 7.2, 9.4, 11.6, 13.8, 16], 0.35), 18)
        self.assertNotIn('why', got)
        self.assertEqual([r[1] for r in got['rows']], sings)

    def test_a_line_whisper_missed_is_put_back_where_it_has_time(self):
        v = self.VERSES
        got = self.fit([v], sung([v[0], v[1], v[2], v[4], v[5]], [5, 9, 13, 21, 25]))
        self.assertEqual([(r[1], r[2]) for r in got['rows']][3], (v[3], 0.0))

    def test_another_song_does_not_do(self):
        other = ['Concrete towers hum at midnight', 'Taxi radios are crying', 'Someone dances by the window', 'All the neon signs are dying']
        self.assertIn('why', self.fit([other], sung(self.VERSES, range(5, 35, 5))))

    def test_the_right_record_is_picked(self):
        other = ['Concrete towers hum at midnight', 'Taxi radios are crying', 'Someone dances by the window', 'All the neon signs are dying']
        self.assertEqual(self.fit([other, self.VERSES], sung(self.VERSES, range(5, 35, 5)))['record'], '1')

    def test_a_verse_no_line_has_is_told(self):
        v = self.VERSES
        extra = ['Concrete towers hum at midnight', 'Taxi radios are crying loudly', 'Someone dances by the window', 'All the neon signs are dying']
        got = self.fit([v], sung(v[:3] + extra + v[3:], range(5, 55, 5)))
        self.assertEqual(int(got['missing'][0]), 20)

    def test_talk_after_the_last_line_is_no_missing_verse(self):
        talk = ['Thank you all for coming tonight', 'It is so good to be here again', 'We have one more for you later']
        got = self.fit([self.VERSES], sung(self.VERSES + talk, range(5, 50, 5)))
        self.assertIsNone(got['missing'])


if __name__ == '__main__':
    unittest.main()
