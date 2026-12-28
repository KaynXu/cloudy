package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/nya-owo/cloudy/internal/music"
	"github.com/nya-owo/cloudy/internal/player"
	"github.com/nya-owo/cloudy/internal/store/legacy"
)

func TestPlayOnStartRestoresAccordingToSetting(t *testing.T) {
	path := isolateSessionPath(t)
	song := fixtureTrack(-1, music.Track{Duration: 200000, LocalPath: filepath.Join(t.TempDir(), "song.mp3")})
	data, err := json.Marshal(playbackSession{Session: player.Session{Order: []int{0}}, Queue: []legacy.Saved{saved(song)}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, enabled := range []bool{false, true} {
		a := newTestApp()
		a.settings.PlayOnStart = enabled
		a.restoreSession()
		if a.pl.Current() == nil || a.pl.Playing() != enabled {
			t.Errorf("enabled=%v: current=%v playing=%v", enabled, a.pl.Current(), a.pl.Playing())
		}
	}
}
