package hub

import (
	"context"
	"errors"
	"slices"
	"sync/atomic"
	"testing"
)

func TestMainLanguagesAreMarkedAndKept(t *testing.T) {
	var calls atomic.Int32
	h := startWith(t, model(t, &calls))
	ctx := context.Background()
	if s := h.Settings(); len(s.MainLanguages) != 0 || s.TranslatedInto != "en" {
		t.Fatalf("defaults %+v", s)
	}
	if _, err := h.AddSource(ctx, "demo", ""); err != nil {
		t.Fatal(err)
	}
	v := wait(t, h, func(v View) bool { return len(v.Sessions) == 1 })
	if _, err := h.MakeExtras(ctx, Song{Session: v.Sessions[0].Key}); err != nil {
		t.Fatal(err)
	}
	v = wait(t, h, func(v View) bool { return stateOfExtras(v) == "ready" })
	if l := v.Sessions[0].Lyrics; l.Extras.Main || l.Lines[0].Main {
		t.Fatal("marked main without any set")
	}

	set := func(langs ...string) (Settings, error) {
		return h.SetSettings(ctx, SettingsChange{MainLanguages: &langs})
	}
	if s, err := set("en", "FR-ca", "fr"); err != nil || !slices.Equal(s.MainLanguages, []string{"en", "fr"}) {
		t.Fatalf("set %+v %v", s, err)
	}
	l := h.View().Sessions[0].Lyrics
	if !l.Extras.Main || !l.Lines[0].Main || l.Lines[0].Translation == "" {
		t.Fatalf("a main language's lines keep their translation, marked: %+v %+v", l.Extras, l.Lines[0])
	}
	if _, err := set("en"); err != nil {
		t.Fatal(err)
	}
	if l := h.View().Sessions[0].Lyrics; !l.Extras.Main || l.Lines[0].Main {
		t.Fatal("a line in another language than the song's is marked by its own")
	}
	if _, err := set("english"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("took a name: %v", err)
	}
	h.mains = nil
	if err := h.startSettings(ctx); err != nil || !slices.Equal(h.mains, []string{"en"}) {
		t.Fatalf("after a restart %v %v", h.mains, err)
	}
	if s, err := set(); err != nil || len(s.MainLanguages) != 0 {
		t.Fatalf("cleared %+v %v", s, err)
	}
}
