package hub

import (
	"cmp"
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/zcag/lirik/now"
)

const mainsKey = "mainLanguages"

// Settings are the owner's choices for the whole server. MainLanguages (ISO
// 639-1) are the ones they need no translation of: lines sung in them show
// their translation and reading only when asked for by hand. None by
// default. TranslatedInto is the language translations are in.
type Settings struct {
	MainLanguages  []string `json:"mainLanguages"`
	TranslatedInto string   `json:"translatedInto"`
}

// SettingsChange is what to change, each field only when given.
type SettingsChange struct {
	MainLanguages *[]string `json:"mainLanguages"`
}

var langCode = regexp.MustCompile(`^[a-z]{2,3}$`)

func (h *Hub) startSettings(ctx context.Context) error {
	v, err := h.Store.Setting(ctx, mainsKey)
	h.mains = strings.Fields(v)
	return err
}

func (h *Hub) Settings() Settings {
	h.mu.Lock()
	defer h.mu.Unlock()
	return Settings{MainLanguages: append([]string{}, h.mains...), TranslatedInto: h.extrasLang()}
}

func (h *Hub) SetSettings(ctx context.Context, c SettingsChange) (Settings, error) {
	if c.MainLanguages != nil {
		var mains []string
		for _, l := range *c.MainLanguages {
			if l = baseLang(l); !langCode.MatchString(l) {
				return Settings{}, fmt.Errorf("%w: %q is not a language code like en", ErrInvalid, l)
			}
			if !slices.Contains(mains, l) {
				mains = append(mains, l)
			}
		}
		if err := h.Store.SetSetting(ctx, mainsKey, strings.Join(mains, " ")); err != nil {
			return Settings{}, err
		}
		h.mu.Lock()
		h.mains = mains
		h.mu.Unlock()
		h.changed()
	}
	return h.Settings(), nil
}

func baseLang(code string) string {
	base, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(code)), "-")
	return base
}

// markMain says on l, which is the caller's own copy, what of it is in a
// main language; a line without a language is in the song's. The caller
// holds h.mu.
func (h *Hub) markMain(l *now.Lyrics) *now.Lyrics {
	main := func(code string) bool { return slices.Contains(h.mains, baseLang(code)) }
	l.Extras.Main = main(l.Extras.Language)
	for i := range l.Lines {
		l.Lines[i].Main = main(cmp.Or(l.Lines[i].Lang, l.Extras.Language))
	}
	return l
}
