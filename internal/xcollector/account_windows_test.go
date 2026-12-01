package xcollector

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/abangkis/AkuSidecar/internal/appshell"
	"github.com/abangkis/AkuSidecar/internal/xaccount"
)

type fixtureProtocol func(string, any, string) string

func TestCheckReaderRequiresOneHomeAndKeepsAccountIDPrivate(t *testing.T) {
	const home = `{"type":"page","url":"https://x.com/home","targetId":"home"}`
	for _, tc := range []struct{ pages, state, outcome string }{
		{"", "reader_home_not_open", "unverified"},
		{home + "," + home, "reader_home_ambiguous", "unverified"},
		{home, "identified", "verified"},
	} {
		pipe := fixtureProtocol(func(method string, params any, session string) string {
			switch method {
			case "Target.getTargets":
				return `{"targetInfos":[` + tc.pages + `]}`
			case "Target.attachToTarget":
				return `{"sessionId":"s"}`
			case "Runtime.evaluate":
				return `{"result":{"value":{"state":"identified","id":"1234567890123456789"}}}`
			case "Target.detachFromTarget":
				return "{}"
			default:
				t.Fatalf("unexpected reader action %s", method)
				return ""
			}
		})
		result := CheckReader(context.Background(), pipe, xaccount.ObserveHome)
		wire, _ := json.Marshal(result)
		if result.Reader != tc.state || result.Outcome != tc.outcome || result.Collector != "not_requested" || strings.Contains(string(wire), "1234567890123456789") {
			t.Fatal("incorrect reader-only result")
		}
	}
}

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
		if got := observeHome(context.Background(), pipe, nav, "https://x.com/home", xaccount.ObserveHome); got != xaccount.Identified("12345") {
			t.Fatal(got.State)
		}
		if collector && (nav.HTTPStatus != 200 || nav.Destination != "x_home" || nav.StatusSource != "navigation_timing") {
			t.Fatal(nav)
		}
		if (calls[0] == "Target.createTarget") != collector || !strings.HasSuffix(strings.Join(calls, ","), "Target.detachFromTarget") {
			t.Fatal(calls)
		}
	}
}

func TestCheckReaderUsesSelectedProbe(t *testing.T) {
	pipe := fixtureProtocol(func(method string, _ any, _ string) string {
		switch method {
		case "Target.getTargets":
			return `{"targetInfos":[{"type":"page","url":"https://x.com/home","targetId":"home"}]}`
		case "Target.attachToTarget":
			return `{"sessionId":"reader"}`
		case "Target.detachFromTarget":
			return "{}"
		default:
			t.Fatalf("unexpected browser action %s", method)
			return ""
		}
	})
	probe := func(_ context.Context, _ appshell.CaptureProtocol, target string) xaccount.Observation {
		if target != "reader" {
			t.Fatal("probe received the wrong target session")
		}
		return xaccount.Identified("42")
	}
	result := CheckReader(context.Background(), pipe, probe)
	if result.Reader != "identified" || result.Outcome != "verified" {
		t.Fatal("selected probe did not supply the reader identity")
	}
}
