package steam

import (
	"errors"
	"sync/atomic"
	"testing"
)

func TestEnrichPaceIgnoresBusinessFail(t *testing.T) {
	p := &enrichPace{}
	for i := 0; i < 5; i++ {
		if p.noteSuccess() {
			t.Fatal("business success should not start slow")
		}
	}
	if p.slowMode() {
		t.Fatal("no-data style success must not enter slow")
	}
}

func TestEnrichPaceTransientThenRecover(t *testing.T) {
	p := &enrichPace{}
	p.noteTransientFail()
	p.noteTransientFail()
	if p.slowMode() {
		t.Fatal("need 3 transient fails")
	}
	p.noteTransientFail()
	if !p.slowMode() {
		t.Fatal("3 transient fails should slow")
	}
	p.noteSuccess()
	p.noteSuccess()
	if !p.slowMode() {
		t.Fatal("need 3 successes to recover")
	}
	if !p.noteSuccess() {
		t.Fatal("3rd success should recover")
	}
	if p.slowMode() {
		t.Fatal("slow should clear")
	}
}

func TestEnrichPaceRateLimitRecover(t *testing.T) {
	p := &enrichPace{}
	var stretch atomic.Bool
	applyJobPace(p, &stretch, ErrRateLimited)
	if !p.slowMode() || !stretch.Load() {
		t.Fatal("429 should stretch immediately")
	}
	applyJobPace(p, &stretch, nil)
	applyJobPace(p, &stretch, nil)
	if !stretch.Load() {
		t.Fatal("stretch until 3 successes")
	}
	applyJobPace(p, &stretch, nil)
	if p.slowMode() || stretch.Load() {
		t.Fatal("3 successes should clear slow and stretch")
	}
}

func TestIsPaceTransient(t *testing.T) {
	if isPaceTransient(nil) || isPaceTransient(ErrRateLimited) {
		t.Fatal("nil/429 are not consecutive transient")
	}
	if !isPaceTransient(ErrTimeout) || !isPaceTransient(ErrNetwork) {
		t.Fatal("timeout/network should be transient")
	}
	if isPaceTransient(errors.New("无数据")) {
		t.Fatal("business reason is not pace transient")
	}
}
