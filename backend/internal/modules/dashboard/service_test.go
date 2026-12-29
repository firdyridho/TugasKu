package dashboard

import "testing"

func TestComputeTaskCompletionPercent(t *testing.T) {
	if got := ComputeTaskCompletionPercent(0, 0); got != 0 {
		t.Fatalf("expected 0 when totalTracked is 0, got %d", got)
	}
	if got := ComputeTaskCompletionPercent(5, 7); got != 71 {
		t.Fatalf("expected 71 for 5/7, got %d", got)
	}
	if got := ComputeTaskCompletionPercent(4, 4); got != 100 {
		t.Fatalf("expected 100 for 4/4, got %d", got)
	}
}
