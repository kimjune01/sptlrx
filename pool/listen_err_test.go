package pool

import (
	"errors"
	"testing"
	"time"

	"github.com/raitonoberu/sptlrx/config"
	"github.com/raitonoberu/sptlrx/lyrics"
	"github.com/raitonoberu/sptlrx/player"
)

type fakePlayer struct {
	states []*player.State
	idx    int
}

func (f *fakePlayer) State() (*player.State, error) {
	if f.idx >= len(f.states) {
		// Hold on the last state once exhausted.
		return f.states[len(f.states)-1], nil
	}
	s := f.states[f.idx]
	f.idx++
	return s, nil
}

type errProvider struct {
	err error
}

func (e *errProvider) Lyrics(artist, track string) ([]lyrics.Line, error) {
	return nil, e.err
}

// TestListenPropagatesProviderError verifies that an error from
// provider.Lyrics() reaches the consumer via Update.Err. Prior to fix,
// state.Err was set on the about-to-be-overwritten state, so the
// error was silently dropped.
func TestListenPropagatesProviderError(t *testing.T) {
	wantErr := errors.New("lrclib unavailable")

	fp := &fakePlayer{states: []*player.State{
		// First poll: a real track. Triggers provider.Lyrics() -> error.
		{ID: "track-1", Artist: "Death Grips", Track: "No Love", Playing: true},
	}}
	prov := &errProvider{err: wantErr}
	conf := &config.Config{
		TimerInterval:  10000,
		UpdateInterval: 10000,
	}
	ch := make(chan Update, 4)

	go Listen(fp, prov, conf, ch)

	select {
	case u := <-ch:
		if u.Err == nil {
			t.Fatalf("Update.Err is nil; provider error %q was dropped", wantErr)
		}
		if !errors.Is(u.Err, wantErr) {
			t.Fatalf("Update.Err = %v; want %v", u.Err, wantErr)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for Update")
	}
}
