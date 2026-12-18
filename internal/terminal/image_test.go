package terminal

import (
	"bytes"
	"strings"
	"testing"
)

func TestShowSynchronizesAndPlacesImages(t *testing.T) {
	var buf bytes.Buffer
	s := &Screen{out: &buf, curX: -1, curY: -1, profile: profileTrueColor, done: make(chan struct{})}
	s.width.Store(10)
	s.height.Store(4)
	png := []byte{137, 80, 78, 71, 1, 2, 3}
	s.SetContent(0, 0, "a", 1, Style{})
	s.PlaceImage(1, 1, 4, 2, png)
	s.Show()
	got := buf.String()
	if !strings.Contains(got, "\x1b[?2026h") || !strings.Contains(got, "\x1b[?2026l") {
		t.Fatalf("frame is not synchronized: %q", got)
	}
	if !strings.Contains(got, "a=t,f=100,") || !strings.Contains(got, "a=p,") {
		t.Fatalf("image was not placed: %q", got)
	}
	buf.Reset()
	s.PlaceImage(1, 1, 4, 2, png)
	s.Show()
	second := buf.String()
	if strings.Contains(second, "a=t,") {
		t.Fatalf("image was transmitted twice: %q", second)
	}
	if !strings.Contains(second, "a=p,") {
		t.Fatalf("image was not placed again: %q", second)
	}
	buf.Reset()
	s.Show()
	if !strings.Contains(buf.String(), "a=d,") {
		t.Fatalf("image was not deleted: %q", buf.String())
	}
	s.PlaceImage(1, 1, 4, 2, png)
	s.Show()
	buf.Reset()
	s.Fini()
	if !strings.Contains(buf.String(), "a=d,") {
		t.Fatalf("fini did not delete the image: %q", buf.String())
	}
}

func TestImageMultiplePlacementsGetUniqueIDs(t *testing.T) {
	var buf bytes.Buffer
	s := &Screen{out: &buf, curX: -1, curY: -1, profile: profileTrueColor, done: make(chan struct{})}
	s.width.Store(10)
	s.height.Store(4)
	png := []byte{137, 80, 78, 71, 1, 2, 3}
	s.PlaceImage(0, 0, 2, 1, png)
	s.PlaceImage(4, 0, 2, 1, png)
	s.Show()
	got := buf.String()
	if c := strings.Count(got, "a=t,f=100,"); c != 2 {
		t.Fatalf("expected two transmissions for two placements, got %d: %q", c, got)
	}
	if c := strings.Count(got, "a=p,"); c != 2 {
		t.Fatalf("expected two placements, got %d: %q", c, got)
	}
	buf.Reset()
	s.PlaceImage(0, 0, 2, 1, png)
	s.Show()
	second := buf.String()
	if strings.Contains(second, "a=t,") {
		t.Fatalf("unchanged placement retransmitted: %q", second)
	}
	if !strings.Contains(second, "a=d,") {
		t.Fatalf("removed placement was not deleted: %q", second)
	}
}
