package terminal

import (
	"strings"
	"testing"
)

func TestViewportSequences(t *testing.T) {
	if got := enterSeq(false, 5); got != seqEnter {
		t.Fatalf("alt enter = %q", got)
	}
	if got := enterSeq(true, 2); got != "\n\n\x1b[?25l\x1b[?7l" {
		t.Fatalf("inline enter = %q", got)
	}
	if strings.Contains(enterSeq(true, 2), "1049") {
		t.Fatal("inline enter switches screen")
	}
	s := &Screen{}
	s.height.Store(3)
	if s.leaveSeq() != seqLeave {
		t.Fatalf("alt leave = %q", s.leaveSeq())
	}
	s.inline = true
	got := s.leaveSeq()
	if strings.Contains(got, "1049") || !strings.HasSuffix(got, "\x1b[3;1H\n") {
		t.Fatalf("inline leave = %q", got)
	}
}
