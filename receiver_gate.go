package main

import (
	"strings"
	"time"
)

// Count a continuous CRC request train, never C characters scattered in a banner.
// low is the rolling transcript including d, so markers may span serial reads.
type receiverGate struct {
	fip   bool
	count int
	first time.Time
}

func (g *receiverGate) feed(low string, d []byte, now time.Time, after bool) (ReceiverPhase, bool) {
	if !g.fip && (strings.Contains(low, "press x to load bl31") || strings.Contains(low, "dram flow done") || strings.Contains(low, "load bl31 + u-boot fip")) {
		g.fip = true
		g.count = 0
	}
	if after && !g.fip {
		return phaseUnknown, false
	}
	for _, b := range d {
		switch b {
		case 'C':
			if g.count == 0 || now.Sub(g.first) > 3500*time.Millisecond {
				g.first = now
				g.count = 0
			}
			g.count++
		case '\r', '\n', ' ', '\t':
		default:
			g.count = 0
		}
	}
	if g.count < 3 {
		return phaseUnknown, false
	}
	if g.fip {
		return phaseFIP, true
	}
	return phasePreloader, true
}
