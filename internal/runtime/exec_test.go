package runtime

import (
	"context"
	"testing"
	"time"
)

func TestCancelledContextReturnsFast(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	start := time.Now()
	res := ExecuteRawCtx(ctx, "sleep 5", nil)
	if time.Since(start) > 3*time.Second {
		t.Fatal("cancelled command did not return fast")
	}
	if res.Error == nil {
		t.Fatal("expected error for cancelled command")
	}
}
