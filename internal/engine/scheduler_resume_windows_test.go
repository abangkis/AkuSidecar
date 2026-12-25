package engine

import "testing"

func TestResumeWindowsLocalSignals(t *testing.T) {
	if _, ok := systemSleepTotal(); !ok {
		t.Fatal("Windows sleep counter unavailable")
	}
	t.Logf("Windows aggregate internet hint ready=%v", systemInternetReady())
}
