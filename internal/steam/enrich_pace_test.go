package steam

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"SteamTools/internal/models"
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

func TestStorePaceIsSerial(t *testing.T) {
	if storeWorkers != 1 {
		t.Fatalf("store workers = %d, want 1", storeWorkers)
	}
	if storeWorkerGap < 800*time.Millisecond {
		t.Fatalf("store gap %v too aggressive", storeWorkerGap)
	}
	if storeRateAbort < 3 {
		t.Fatalf("rate abort %d too low", storeRateAbort)
	}
}

func TestDropPriceResultsKeepsSuccess(t *testing.T) {
	c := NewClient()
	c.details[detailKey(1, "CN")] = models.AppDetailItem{AppID: 1, Price: "¥1"}
	c.details[detailKey(2, "CN")] = models.AppDetailItem{AppID: 2, PriceFailed: true, Pending: true}
	c.dropPriceResults([]int{1, 2}, "CN")
	if _, ok := c.details[detailKey(2, "CN")]; ok {
		t.Fatal("pending/failed should be dropped before refetch")
	}
	if _, ok := c.details[detailKey(1, "CN")]; !ok {
		t.Fatal("successful store cache must survive drop")
	}
}

func TestNoteJobRateLimitAborts(t *testing.T) {
	var hits atomic.Int32
	var stopped atomic.Bool
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	noteJobRateLimit(&hits, &stopped, stop, ErrRateLimited)
	noteJobRateLimit(&hits, &stopped, stop, ErrRateLimited)
	if stopped.Load() || ctx.Err() != nil {
		t.Fatal("need 3 consecutive 429s")
	}
	noteJobRateLimit(&hits, &stopped, stop, ErrRateLimited)
	if !stopped.Load() || ctx.Err() == nil {
		t.Fatal("3rd 429 should abort the round")
	}
}
