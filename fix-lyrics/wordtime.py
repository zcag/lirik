"""When each word of a song's timed lines is sung.

  wordtime.py AUDIO < lines.json > words.json

lines.json is [{"at": ms, "text": "..."}]; a line whose stamp is only a guess can say "from" and "to", the ms it is sung
somewhere between. The vocal stem (htdemucs) and the full mix are each read by a CTC
acoustic model (torchaudio's MMS_FA, one model for every language, words romanized by uroman), and the whole lyric is
laid over each by one Viterbi path in which a line's letters may only fall between its own stamp and the next line's,
give or take SLACK. No text is ever recognised, added or changed. A line gets words only when both readings put
every word at the same place; see judge(). "near" is where the stem alone puts a line,
for one that got no words, "voiced" how many seconds somebody sings from there to the next line, and "voice" for each
second of the song how much of it somebody sings.
"""
import json, re, subprocess, sys, unicodedata
from functools import lru_cache
import numpy as np
from numba import njit

VERSION = 'mms-fa stem+mix v1'
SR, HOP, FPS = 16000, 320, 50
SLACK = 0.8
MEMORY = 0.2  # of what an Apple GPU may take, so it can run beside other models
AGREE, LEAST_SCORE, QUIET_DB = 0.3, -4.0, -35
LEAST_SHARE, LEAST_LINES, EARLY, LATE = 0.3, 5, 1.0, -0.6
CJK = re.compile(r'[\u3040-\u30ff\u3400-\u9fff\uf900-\ufaff]')


def split(text):
    """The words of a line; Chinese and Japanese, written without spaces, by character. Marks with no letter in them
    go with the word before (or after, at the start), so the words put together still spell the line."""
    parts = []
    for w in text.split():
        parts += re.findall(r'[\u3040-\u30ff\u3400-\u9fff\uf900-\ufaff]|[^\u3040-\u30ff\u3400-\u9fff\uf900-\ufaff]+', w) if CJK.search(w) else [w]
    out, lead = [], ''
    for w in parts:
        if any(c.isalnum() for c in w):
            out.append(lead + w)
            lead = ''
        elif out:
            out[-1] += ' ' + w
        else:
            lead += w + ' '
    return out


@lru_cache(None)
def _uroman():
    import uroman
    return uroman.Uroman()


@lru_cache(None)
def romanize(word, turkish=False):
    if any(c.isdigit() for c in word):
        return ''
    word = unicodedata.normalize('NFC', word.replace('İ', 'i')).lower().replace('’', "'")
    return re.sub(r"[^a-z']", '', _uroman().romanize_string(word, lcode='tur' if turkish else None).lower()).strip("'")


@njit(cache=True)
def _viterbi(E, gap, lab, lo, hi):
    F, S, NEG = E.shape[0], len(lab), -1e18
    back = np.zeros((F, S), np.uint8)
    prev = np.full(S, NEG)
    for f in range(F):
        cur = np.full(S, NEG)
        for s in range(S):
            if f < lo[s] or f > hi[s]:
                continue
            l = lab[s]
            e = gap[f] if l == -2 else E[f, 0] if l == -1 else E[f, l]
            if f == 0:
                if s <= 1:
                    cur[s] = e
                continue
            b, p = prev[s], 0
            if s >= 1 and prev[s - 1] > b:
                b, p = prev[s - 1], 1
            if s >= 2 and lab[s] >= 0 and prev[s - 2] > b and lab[s - 1] == -1 and lab[s] != lab[s - 2]:
                b, p = prev[s - 2], 2
            if b > NEG / 2:
                cur[s], back[f, s] = b + e, p
        prev = cur
    s = S - 1
    if S > 1 and prev[S - 2] > prev[S - 1]:
        s = S - 2
    path = np.full(F, -1, np.int32)
    if prev[s] < NEG / 2:
        return path
    for f in range(F - 1, -1, -1):
        path[f] = s
        if f > 0:
            s -= back[f, s]
    return path


def lay(E, labels, lines, slack=SLACK, spans=()):
    """Per line, per word: (start s, end s, score) or None. lines is [(at s, [romanized word])], spans {line: (from s, to s)}
    for those that may lie anywhere in between."""
    E = E.astype(np.float32)
    ix = {c: i for i, c in enumerate(labels)}
    letters = [i for i, c in enumerate(labels) if i and c.isalpha()]
    gap = np.maximum(E[:, 0], E[:, letters].max(1) - 3)
    F = len(E)
    lab, lo, hi, own, spans = [-2], [0], [F], [None], dict(spans)
    for i, (at, words) in enumerate(lines):
        until = lines[i + 1][0] if i + 1 < len(lines) else at + 20
        toks = [(ix[c], j) for j, w in enumerate(words) for c in w]
        if not toks:
            continue
        at, until = spans.get(i, (at, until))
        a = min(max(0, int((at - slack) * FPS)), F - 1)
        b = min(F - 1, max(int((until + slack) * FPS), a + 2 * len(toks) + 2))
        for q, (t, j) in enumerate(toks):
            if q:
                lab.append(-1); lo.append(a); hi.append(b); own.append(None)
            lab.append(t); lo.append(a); hi.append(b); own.append((i, j))
        lab.append(-2); lo.append(a); hi.append(F); own.append(None)
    path = _viterbi(E, gap, np.array(lab, np.int32), np.array(lo, np.int32), np.array(hi, np.int32))
    out, seen = [[None] * len(w) for _, w in lines], {}
    for f, s in enumerate(path):
        if s >= 0 and own[s] is not None:
            d = seen.setdefault(own[s], [f, f, {}])
            d[1] = f
            d[2][s] = max(d[2].get(s, -99.0), float(E[f, lab[s]]))
    for (i, j), (a, b, best) in seen.items():
        out[i][j] = (a / FPS, (b + 1) / FPS, sum(best.values()) / len(best))
    return out


def judge(lines, stem, mix, db, texts):
    """Which lines to trust, and the song as a whole. A line stands when the stem and the mix, aligned apart, put its
    every word within AGREE of each other, the letters fit, and somebody is singing there."""
    out, first = [], []
    for i, ((at, _), a, b, words) in enumerate(zip(lines, stem, mix, texts)):
        near = next((x[0] for x in a if x), at)
        until = next((x[0] for l in stem[i + 1:] for x in l if x), near + 20)
        row = {'at': round(at * 1000), 'near': round(near * 1000), 'voiced': round(float((db[int(near * FPS):int(until * FPS)] > QUIET_DB).sum()) / FPS, 2)}
        if not words:
            row['why'] = 'no words'
        elif None in a or None in b:
            row['why'] = 'a word that cannot be read out'
        else:
            row['apart'] = round(max(abs(x[0] - y[0]) for x, y in zip(a, b)), 2)
            row['score'] = round(sum(x[2] for x in a) / len(a), 2)
            loud = [db[int(x[0] * FPS):int(x[1] * FPS) + 10].max(initial=-99) for x in a]
            if row['apart'] >= AGREE:
                row['why'] = 'stem and mix disagree'
            elif min(loud) < QUIET_DB:
                row['why'] = 'nobody sings there'
            elif row['score'] < LEAST_SCORE:
                row['why'] = 'the letters do not fit'
            else:
                first.append(a[0][0] - at)
        row['words'] = []
        if 'why' not in row:
            after = next((l[0][0] for l in stem[i + 1:] if l and l[0]), a[-1][1] + 4)
            starts = [x[0] for x in a[1:]] + [min(after, a[-1][1] + 4)]
            row['words'] = [{'at': round(x[0] * 1000), 'end': round(ending(x, until, db) * 1000), 'text': w}
                            for x, until, w in zip(a, starts, words)]
        out.append(row)
    sung = sum(bool(w) for w in texts)
    share = len(first) / sung if sung else 0
    off = float(np.median(first)) if first else 0.0
    skip = ('no words' if not sung else f'only {share:.0%} of the lines fit the audio' if share < LEAST_SHARE or len(first) < min(LEAST_LINES, sung) else
            f'the lines run {off:.1f} s early' if off > EARLY else f'the lines run {-off:.1f} s late' if off < LATE else None)
    voice = [round(float((db[f:f + FPS] > QUIET_DB).mean()), 1) for f in range(0, len(db), FPS)]
    return {'by': VERSION, 'voice': voice, 'share': round(share, 3), 'offset': round(off, 2), 'skip': skip, 'lines': out}


def ending(word, until, db):
    """Where the voice of a word stops: from its last letter on while the stem stays within 20 dB of the word's peak."""
    f, top = int(word[1] * FPS), db[int(word[0] * FPS):int(word[1] * FPS) + 5].max(initial=-99)
    while f < min(int(until * FPS), len(db)) and db[f] > top - 20:
        f += 1
    return max(min(f / FPS, until), word[0] + 0.06)


def loudness(stem):
    n = len(stem) // HOP
    rms = np.sqrt((stem[:n * HOP].reshape(n, HOP) ** 2).mean(1) + 1e-12)
    return 20 * np.log10(rms / (np.percentile(rms, 95) + 1e-9))


def time_words(E_stem, E_mix, labels, rows, stem):
    texts = [split(r['text']) for r in rows]
    tr = any(c in 'ışğİŞĞ' for r in rows for c in r['text'])
    lines = [(r['at'] / 1000, [romanize(w, tr) for w in ws]) for r, ws in zip(rows, texts)]
    spans = {i: (r['from'] / 1000, r['to'] / 1000) for i, r in enumerate(rows) if 'from' in r}
    return judge(lines, lay(E_stem, labels, lines, spans=spans), lay(E_mix, labels, lines, spans=spans), loudness(stem), texts)


def decode(path, sr, ch):
    r = subprocess.run(['ffmpeg', '-v', 'error', '-i', path, '-ac', str(ch), '-ar', str(sr), '-f', 'f32le', '-'], capture_output=True, check=True)
    return np.frombuffer(r.stdout, np.float32).reshape(-1, ch).T.copy()


def vocals(path, dev):
    import torch, torchaudio
    from demucs.apply import apply_model
    from demucs.pretrained import get_model
    model = get_model('htdemucs').to(dev).eval()
    x = torch.from_numpy(decode(path, 44100, 2))
    mean, std = x.mean(), x.mean(0).std() + 1e-8
    with torch.no_grad():
        v = apply_model(model, ((x - mean) / std)[None], device=dev, shifts=0, overlap=0.1)[0, model.sources.index('vocals')] * std
    return torchaudio.functional.resample(v.mean(0).cpu(), 44100, SR).numpy()


def emissions(model, wav, dev, chunk=30, over=5):
    import torch
    x, out, step = torch.from_numpy(wav).float(), [], (chunk - 2 * over) * SR
    for a in range(0, len(x), step):
        lo, hi = max(0, a - over * SR), min(len(x), a + step + over * SR)
        seg = torch.nn.functional.pad(x[lo:hi], (0, max(0, chunk * SR - (hi - lo))))
        with torch.no_grad():
            e = torch.log_softmax(model(seg[None].to(dev))[0][0].float(), -1).cpu().numpy()
        i = (a - lo) // HOP
        out.append(e[i:i + min(step, len(x) - a) // HOP])
    return np.concatenate(out)


def main(path):
    out, sys.stdout = sys.stdout, sys.stderr  # the libraries print their downloads
    import torch, torchaudio
    dev = 'mps' if torch.backends.mps.is_available() else 'cuda' if torch.cuda.is_available() else 'cpu'
    if dev == 'mps':
        torch.mps.set_per_process_memory_fraction(MEMORY)
    rows = json.load(sys.stdin)
    stem, mix = vocals(path, dev), decode(path, SR, 1)[0]
    if dev == 'mps':
        torch.mps.empty_cache()
    bundle = torchaudio.pipelines.MMS_FA
    model = bundle.get_model(with_star=False).to(dev).eval()
    json.dump(time_words(emissions(model, stem, dev), emissions(model, mix, dev), bundle.get_labels(star=None), rows, stem), out, ensure_ascii=False)


if __name__ == '__main__':
    main(sys.argv[1])
