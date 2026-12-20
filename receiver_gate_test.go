package main

import (
	"strings"
	"testing"
	"time"
)

func TestReceiverHandoff(t *testing.T) {
	for _, tc := range []struct {
		after bool
		data  string
		want  ReceiverPhase
	}{
		{true, "AN7581DRAMC V1.0\nMPLL setting done !!!\nCCC", phaseUnknown},
		{true, "CCCdram flow done\r\nCC", phaseUnknown},
		{true, "dram flow done\nCRC CHECK C", phaseUnknown},
		{true, "dram flow done\r\nCCC", phaseFIP},
		{true, "Press x to load BL31 + U-Boot FIP\r\nC\r\nCC", phaseFIP},
		{false, "Press x\r\nCCC", phasePreloader},
		{false, "load BL31 + U-Boot FIP\nCCC", phaseFIP},
	} {
		for split := 0; split <= len(tc.data); split++ {
			var g receiverGate
			var all string
			var got ReceiverPhase
			for _, s := range []string{tc.data[:split], tc.data[split:]} {
				all += s
				var ready bool
				got, ready = g.feed(strings.ToLower(all), []byte(s), time.Unix(1, 0), tc.after)
				if ready {
					break
				}
			}
			if got != tc.want {
				t.Fatalf("%q split %d got %d", tc.data, split, got)
			}
		}
	}
}
func TestReceiverExpired(t *testing.T) {
	var g receiverGate
	g.feed("dram flow donecc", []byte("dram flow doneCC"), time.Unix(1, 0), true)
	if _, ok := g.feed("ccc", []byte("C"), time.Unix(5, 0), true); ok {
		t.Fatal("stale C")
	}
}
