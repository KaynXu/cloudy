package app

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/lyrics"
)

// The translation under a lyric grows with the lyric size setting.
func TestTimedLyricTranslationScales(t *testing.T) {
	translationHeight := func(scale float64) float32 {
		t.Helper()
		height := func(translated bool) float32 {
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.LyricScale = scale
			a.settings.LyricTrans = translated
			tt := ui.NewTester(func() {
				a.timedLine(0, lyrics.Line{Text: "Main line", Translation: "Translated line"},
					func() sungAt { return sungAt{cur: 0, dots: -1} },
					func() linesStyle { return linesStyle{size: 30 * a.lyricScale(), weight: 800, lineHeight: 1.25} },
					func() (s.Transform, float32, float32) { return s.Transform{Scale: 1}, 1, 0 })
			}, 900, 400)
			tt.Advance(time.Second)
			line, ok := tt.AccessNamed("Main line")
			if !ok {
				t.Fatal("lyric is not visible")
			}
			return line.Bounds.H
		}
		return height(true) - height(false)
	}
	base, large := translationHeight(1), translationHeight(1.6)
	if base <= 0 || large < base*1.4 {
		t.Errorf("translation space grew from %.1f to %.1f, want a proportional increase", base, large)
	}
}
