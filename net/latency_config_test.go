package tnet

import (
	"testing"
	"time"
)

func TestBlockstoreFastSSD2014Latency(t *testing.T) {
	cfg := (LatencyConfig{}).BlockstoreFastSSD2014()
	if cfg.BlockstoreLatency != 10*time.Microsecond {
		t.Fatalf("got BlockstoreLatency = %v, want %v", cfg.BlockstoreLatency, 10*time.Microsecond)
	}
}
