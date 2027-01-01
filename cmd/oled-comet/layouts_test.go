package main

import (
	"fmt"
	"testing"
	"time"
)

func TestLayouts(t *testing.T) {
	boxes := []rect{{0, 0, 3440, 1440}, {-1080, -480, 0, 1440}, {3440, 0, 7280, 2160}, {0, -1440, 2560, 0}, {-5120, 1440, 0, 2880}, {0, 1440, 1920, 2520}}
	var list []monitorCandidate
	checks := 0
	for j, r := range boxes {
		list = append(list, monitorCandidate{Monitor: uintptr(j + 1), IdentityKey: fmt.Sprintf("PATH:%d", j), Rect: r})
		for _, target := range list {
			d, ok := findCandidateByIdentity(list, target.IdentityKey)
			if !ok || !sameDisplay(d, target) {
				t.Fatal(d)
			}
			for _, other := range list {
				if foregroundRectTargetsDisplay(other.Rect, target.Rect, func(rect) bool { return false }) != (other.Monitor == target.Monitor) {
					t.Fatal(other)
				}
			}
			s := target.Rect
			w, h := s.Right-s.Left, s.Bottom-s.Top
			if !fillsDisplay(s, s, rect{0, 0, w, h}) {
				t.Fail()
			}
			a := newCometAnimatorWithSeed(w, h, 42)
			for range 480 {
				for _, region := range a.advance(66 * time.Millisecond) {
					a.pieces(region, func(p rect) {
						if p.Left < 0 || p.Right > w || p.Top < 0 || p.Bottom > h {
							t.Fatal(p)
						}
					})
				}
			}
			checks++
		}
	}
	t.Log(checks)
}
