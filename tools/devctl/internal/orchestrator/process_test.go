package orchestrator

import (
	"testing"
)

func TestTaskkillCandidates_HaveOneUsable(t *testing.T) {
	cands := taskkillCandidates()
	if len(cands) == 0 {
		t.Fatal("taskkillCandidates returned empty")
	}
	// firstExisting may return "" if System32 isn't where we expect
	// (e.g. running tests in a non-Windows container). Print the
	// candidates so the developer can see what's going on.
	for i, c := range cands {
		t.Logf("candidate[%d] = %q", i, c)
	}
	picked := firstExisting(cands)
	t.Logf("firstExisting → %q", picked)
	if picked == "" {
		t.Skip("no candidate exists on this host; skipping")
	}
}

func TestListenersOnPort_DetectsRealListeners(t *testing.T) {
	frontend := listenersOnPort(4200)
	backend := listenersOnPort(8080)
	t.Logf("port 4200 listeners: %v", frontend)
	t.Logf("port 8080 listeners: %v", backend)
}

func TestPluralAndJoin(t *testing.T) {
	if got := plural(1); got != "" {
		t.Errorf("plural(1) = %q, want %q", got, "")
	}
	if got := plural(2); got != "s" {
		t.Errorf("plural(2) = %q, want %q", got, "s")
	}
	if got := plural(0); got != "s" {
		t.Errorf("plural(0) = %q, want %q", got, "s")
	}
	got := joinInts([]int{1, 2, 3})
	want := []string{"1", "2", "3"}
	if len(got) != len(want) {
		t.Fatalf("joinInts len = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("joinInts[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}
