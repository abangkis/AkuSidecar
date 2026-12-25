package appshell

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"
)

type captureCall func(string, any, string) string

func (call captureCall) Call(_ context.Context, method string, params any, session string) (json.RawMessage, error) {
	return json.RawMessage(call(method, params, session)), nil
}

func TestNavigateCaptureHost(t *testing.T) {
	const start = "http://localhost:11122/split-capture-start#fixture"
	const host = "http://localhost:11122/split-capture-host#secret"
	const page = `{"type":"page","targetId":"owned","url":"` + start + `"}`
	const second = `{"type":"page","targetId":"other","url":"` + start + `"}`
	for _, mode := range []string{"success", "ambiguous", "changed", "cancelled", "same-document", "failed"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			var calls []string
			protocol := captureCall(func(method string, params any, session string) string {
				calls = append(calls, method)
				switch method {
				case "Target.getTargets":
					pages := page
					if mode == "ambiguous" {
						pages += "," + second
					} else if mode == "changed" && len(calls) > 1 {
						pages = second
					}
					return `{"targetInfos":[{"type":"page","targetId":"reader","url":"about:blank"},` + pages + `]}`
				case "Target.attachToTarget":
					if params.(map[string]any)["targetId"] != "owned" {
						t.Fatal("wrong tab")
					}
					if mode == "cancelled" {
						cancel()
					}
					return `{"sessionId":"temp"}`
				case "Page.navigate":
					if params.(map[string]string)["url"] != host || session != "temp" {
						t.Fatal("wrong navigation")
					}
					if mode == "failed" {
						return `{"errorText":"failed","loaderId":"new"}`
					}
					if mode == "same-document" {
						return "{}"
					}
					return `{"loaderId":"new"}`
				case "Target.detachFromTarget":
					if params.(map[string]string)["sessionId"] != "temp" {
						t.Fatal("wrong detach")
					}
				default:
					t.Fatal(method)
				}
				return "{}"
			})
			err := NavigateCaptureHost(ctx, protocol, start, host)
			if (err == nil) != (mode == "success") {
				t.Fatalf("unexpected result %v", err)
			}
			want := []string{"Target.getTargets"}
			if mode != "ambiguous" {
				want = append(want, "Target.attachToTarget", "Target.getTargets")
				if mode != "changed" && mode != "cancelled" {
					want = append(want, "Page.navigate")
				}
				want = append(want, "Target.detachFromTarget")
			}
			if !reflect.DeepEqual(want, calls) {
				t.Fatalf("calls %v, want %v", calls, want)
			}
		})
	}
}
