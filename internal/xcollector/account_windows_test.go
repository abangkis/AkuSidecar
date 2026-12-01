package xcollector

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestAccountComparisonRequiresTwoAuthenticatedIdentities(t *testing.T) {
	owner := observation{"identified", "1234567890123456789"}
	for _, tc := range []struct {
		r, c observation
		want string
	}{
		{owner, owner, "verified"},
		{owner, observation{"identified", "98765"}, "account_mismatch"},
		{owner, observation{state: "sign_in_required"}, "unverified"},
		{observation{state: "reader_home_not_open"}, owner, "unverified"},
		{observation{"identified", ""}, observation{"identified", ""}, "unverified"},
	} {
		if got := compareAccounts(tc.r, tc.c); got != tc.want {
			t.Errorf("got %s, want %s", got, tc.want)
		}
	}
}

type fixtureProtocol func(string, any, string) string

func (f fixtureProtocol) Call(_ context.Context, method string, params any, session string) (json.RawMessage, error) {
	return json.RawMessage(f(method, params, session)), nil
}

func TestAccountCheckUsesExistingReaderHomeAndOwnCollectorHome(t *testing.T) {
	for _, collector := range []bool{false, true} {
		var calls []string
		pipe := fixtureProtocol(func(method string, params any, session string) string {
			calls = append(calls, method)
			switch method {
			case "Target.getTargets":
				return `{"targetInfos":[{"type":"page","targetId":"other","url":"https://x.com/someone/status/1"},{"type":"page","targetId":"home","url":"https://x.com/home"}]}`
			case "Target.createTarget":
				if params.(map[string]string)["url"] != "about:blank" {
					t.Fatal("wrong target")
				}
				return `{"targetId":"home"}`
			case "Target.attachToTarget":
				if params.(map[string]any)["targetId"] != "home" {
					t.Fatal("wrong tab")
				}
				return `{"sessionId":"attached"}`
			case "Page.navigate":
				if !collector || session != "attached" || params.(map[string]string)["url"] != "https://x.com/home" {
					t.Fatal("wrong navigation")
				}
				return `{"frameId":"frame"}`
			case "Page.getFrameTree":
				return `{"frameTree":{"frame":{"url":"https://x.com/home"}}}`
			case "Runtime.evaluate":
				if session != "attached" {
					t.Fatal("wrong browser session")
				}
				if params.(map[string]any)["expression"] == navigationStatusExpression {
					return `{"result":{"value":{"kind":"document","status":200}}}`
				}
				return `{"result":{"value":{"state":"identified","id":"12345"}}}`
			case "Target.detachFromTarget":
				return "{}"
			default:
				t.Fatalf("unexpected method %s", method)
				return ""
			}
		})
		var nav *HomeNavigation
		if collector {
			nav = &HomeNavigation{}
		}
		if got := observeHome(context.Background(), pipe, nav, "https://x.com/home"); got != (observation{"identified", "12345"}) {
			t.Fatal(got.state)
		}
		if collector && (nav.HTTPStatus != 200 || nav.Destination != "x_home" || nav.StatusSource != "navigation_timing") {
			t.Fatal(nav)
		}
		if (calls[0] == "Target.createTarget") != collector || !strings.HasSuffix(strings.Join(calls, ","), "Target.detachFromTarget") {
			t.Fatal(calls)
		}
	}
}
