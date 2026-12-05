package tenderduty

import (
	"testing"
	"time"
)

func TestWsRecycleBounded(t *testing.T) {
	if wsRecycle < time.Minute || wsRecycle > time.Hour {
		t.Fatalf("wsRecycle %v: too short reconnects in a loop, too long lets node memory grow", wsRecycle)
	}
}
