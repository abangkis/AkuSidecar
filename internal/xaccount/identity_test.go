package xaccount

import "testing"

func TestAccountComparisonRequiresTwoAuthenticatedIdentities(t *testing.T) {
	owner := Identified("1234567890123456789")
	for _, tc := range []struct {
		r, c Observation
		want string
	}{
		{owner, owner, "verified"},
		{owner, Identified("001"), "unverified"},
		{owner, Observation{State: "identified"}, "unverified"},
		{owner, Identified("98765"), "account_mismatch"},
		{owner, Observation{State: "sign_in_required"}, "unverified"},
		{Observation{State: "reader_home_not_open"}, owner, "unverified"},
		{Identified(""), Identified(""), "unverified"},
	} {
		if got := Compare(tc.r, tc.c); got != tc.want {
			t.Errorf("got %s, want %s", got, tc.want)
		}
	}
}
