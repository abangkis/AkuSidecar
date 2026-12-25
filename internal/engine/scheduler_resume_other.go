//go:build !windows

package engine

import "time"

func systemSleepTotal() (time.Duration, bool) { return 0, false }
func systemInternetReady() bool               { return false }
