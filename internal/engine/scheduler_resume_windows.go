package engine

import (
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	unbiasedTime     = windows.NewLazySystemDLL("kernel32.dll").NewProc("QueryUnbiasedInterruptTime")
	connectivityHint = windows.NewLazySystemDLL("iphlpapi.dll").NewProc("GetNetworkConnectivityHint")
)

// GetTickCount64 includes sleep. QueryUnbiasedInterruptTime excludes it.
// Neither depends on wall-clock corrections. Ignore samples spanning a pause.
func systemSleepTotal() (time.Duration, bool) {
	if unbiasedTime.Find() != nil {
		return 0, false
	}
	before := windows.DurationSinceBoot()
	var ticks uint64
	ok, _, _ := unbiasedTime.Call(uintptr(unsafe.Pointer(&ticks)))
	after := windows.DurationSinceBoot()
	if ok == 0 || after-before > 100*time.Millisecond {
		return 0, false
	}
	return after - time.Duration(ticks)*100*time.Nanosecond, true
}

// NL_NETWORK_CONNECTIVITY_HINT (nldef.h). Read the local aggregate hint only.
func systemInternetReady() bool {
	if connectivityHint.Find() != nil {
		return false
	}
	var hint struct {
		Level, Cost                          uint32
		ApproachingLimit, OverLimit, Roaming uint8
	}
	const internetAccess = 3
	status, _, _ := connectivityHint.Call(uintptr(unsafe.Pointer(&hint)))
	return status == 0 && hint.Level == internetAccess
}
