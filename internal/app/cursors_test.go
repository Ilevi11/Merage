package app

import "testing"

func TestCursorHoldBridgesShortHoverMisses(t *testing.T) {
	var c cursorHold
	if got := c.apply(1, false, 1, 100, 100); got != 1 {
		t.Fatal("attack cursor not shown", got)
	}
	if got := c.apply(0, true, 1.1, 110, 105); got != 1 {
		t.Fatal("short miss in place dropped the attack cursor", got)
	}
	if got := c.apply(0, true, 1.1+cursorHoldSeconds+.01, 110, 105); got != 0 {
		t.Fatal("hold outlived its time", got)
	}
	c.apply(2, false, 2, 100, 100)
	if got := c.apply(0, true, 2.05, 100+cursorHoldPixels+1, 100); got != 0 {
		t.Fatal("hold followed a pointer that moved away", got)
	}
	c.apply(1, false, 3, 100, 100)
	if got := c.apply(0, false, 3.05, 100, 100); got != 0 {
		t.Fatal("hold kept the attack cursor over the interface", got)
	}
	c.apply(5, false, 4, 100, 100)
	if got := c.apply(1, false, 4.05, 100, 100); got != 1 {
		t.Fatal("a new target cursor was overridden", got)
	}
}
