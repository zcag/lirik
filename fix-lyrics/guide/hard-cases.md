# Hard cases

What goes wrong when lyrics meet a real recording, and what settled it. Each of these came up on a real song.

## The song is not what it says

- **The player names another song.** A YouTube video's music card can name the wrong track, and players repeat it. When the
  video's title names a different song and Whisper hears that one, the title wins. `set --entry` still files it under
  the name the player reports, which is what makes it show.
- **Title and artist swapped.** "Song - Artist" is read as "Artist - Song". Search both ways.
- **A cover.** The words are the original's, the timing never is. "Provided to YouTube" descriptions name the composer and
  lyricist, which tells whose song it is.
- **A remix or a parody** sings its own lines: search the remixer first.
- **A medley.** Take each song's words, put them in the order heard, cut each to what is sung. The title's order is
  often not the recording's.
- **"Instrumental" in the title, or "(Electric Guitar)" in the artist,** says nothing about singing. Listen.

## Whisper hears nothing, or things that are not there

- **Silence and music make it invent.** Lines like "Thank you", "Thanks for watching", subtitle credits, or a verse squeezed into one
  second are not sung. The tool drops the common ones; in a long instrumental, distrust anything.
- **It goes silent or loops on some stretches,** and on different ones depending on where the audio is cut. That is why the
  tool reads the recording whole and in windows. When a stretch is still empty, `hear` it in windows of 6 to 15 s.
- **Wrong language.** `align` and `check` tell it from the words. A song in two languages needs both: `--lang en,tr`. For a
  medley, if one half stays unheard, try one language alone too.
- **A chant, a sample, a processed hook, a choir** may never be heard. `./lyrics voice rec.wav` separates the voice and
  prints when it sings. Put the lines on those spans, one phrase each, and compare with another repeat of the same hook: its
  length should match.
- **La la la.** Every such line has the same words, so the matcher may pick any of them. Place them from `voice`; `check` will
  still flag them, which is expected.

## The stamps look wrong but are not (or the other way round)

- **Every line about 0.8 s early or late by `check`, on a record of this very recording.** Suspect Whisper: it stretches the
  first word after a pause back over the silence. Compare a few lines with the starts `voice` prints. If the
  record sits on them, keep the record.
- **A line that starts before the pause.** "I know, | it's been coming": the first words hang on the end of the phrase before,
  then comes the breath. Moving such a line to where the voice comes back puts it 2 to 3 s late. A SLIP that large, on every
  line of the same shape, is this: stamp the first word.
- **A line repeated twice in a row, both on the first.** Only one was heard. The second sits one phrase length later: find the
  length from another pair, then confirm with `hear` on just that window.
- **A chorus landed on the wrong repeat.** Lines with the same words can trade places when one repeat is not heard. Look for
  stamps bunched together, then a hole.
- **Unheard lines are placed evenly** between their neighbours, and `align` lists them. If the gap also holds a
  solo, that guess is early: the line belongs after it. `voice` shows where singing resumes.
- **A constant offset.** The video has an intro the album lacks: every line is late by the same amount until the first cut,
  then by another.

## Word by word

`./lyrics words` leaves a line out rather than guess, and says why.

- **"stem and mix disagree".** The line is read twice, on the voice alone and on the full recording, and the two put a word in
  different places. Usual with doubled vocals, choirs, shouting and heavy effects. Leave it.
- **"only N% of the lines fit the audio".** Nearly always the wrong recording, or lines timed to another cut of the song.
- **"a word that cannot be read out".** Digits: "24" does not say how it is sung. Spell it out only if the source does.
- **A song with few lines kept** still looks right: the others sweep evenly, as before.

## The words

- **"(x2)", "[Chorus]", "...".** Write out what is sung.
- **LRCLIB has several records.** They differ in verses, not only in timing. Take the one whose lines are all heard.
- **A cover leaves out or repeats a verse.** Take out what is not sung. Add what is only from a source.
- **Letters that look right and are not.** Lyrics sites sometimes swap in look-alike letters (a Cyrillic "е" in an English
  word). A word that never matches though it is plainly sung is often this; retype it.
- **Ad-libs** no source has are left out. Say so in the note.
- **No artist and no link on the entry.** The length is the best clue: `find` the title and look for a recording within 2 s of it.
