package xaccount

import (
	"context"
	"encoding/json"
	"time"

	"github.com/abangkis/AkuSidecar/internal/appshell"
)

// Inspect only the rendered Home document and its first-party current-user fields.
// A profile link, an author, or a page that merely loaded supplies no identity.
const homeAccountExpression = `(() => {
  if (document.documentURI.startsWith('chrome-error:')) return {state:'browser_error'};
  if (location.origin !== 'https://x.com') return {state:'other_page'};
  if (['/login','/i/flow/login'].includes(location.pathname)) return {state:'sign_in_required'};
  if (location.pathname !== '/home') return {state:'other_page'};
  if (document.querySelector('input[autocomplete="current-password"],input[autocomplete="username"]')) return {state:'sign_in_required'};
  const own = (obj, key) => obj && Object.getOwnPropertyDescriptor(obj,key)?.value;
  const bootstrap = own(window,'__INITIAL_STATE__');
  if (!bootstrap) {
    const visible = selector => [...document.querySelectorAll(selector)].some(el => el.getClientRects().length && getComputedStyle(el).visibility === 'visible');
    if (visible('[data-testid="SideNav_AccountSwitcher_Button"],button[aria-label="Account menu"][aria-haspopup]') &&
        visible('a[data-testid="AppTabBar_Profile_Link"],nav a[aria-label="Profile"]')) return {state:'home_controls_without_self_id'};
    return {state:'home_bootstrap_unavailable'};
  }
  const session = own(bootstrap,'session');
  const ids = ['user_id_str','user_id'].map(k => own(session,k)).filter(v => v !== undefined);
  const auth = ['authenticated','isAuthenticated','loggedIn'].map(k => own(session,k)).filter(v => v !== undefined);
  if (!ids.length || !ids.every(v => typeof v === 'string' && /^[1-9][0-9]{0,19}$/.test(v) && v === ids[0])
      || !auth.length || !auth.every(v => v === true)) return {state:'home_identity_unavailable'};
  const users = own(own(own(bootstrap,'entities'),'users'),'entities') || own(own(bootstrap,'users'),'entities');
  if (own(own(users,ids[0]),'id_str') !== ids[0]) return {state:'home_identity_unavailable'};
  return {state:'identified',id:ids[0]};
})()`

// ObserveHome reads current-account evidence from the attached Home document.
func ObserveHome(ctx context.Context, pipe appshell.CaptureProtocol, sessionID string) Observation {
	last := Observation{State: "not_observed"}
	ticker := time.NewTicker(400 * time.Millisecond)
	defer ticker.Stop()
	for {
		raw, err := pipe.Call(ctx, "Runtime.evaluate", map[string]any{"expression": homeAccountExpression, "returnByValue": true}, sessionID)
		var reply struct {
			Result struct{ Value struct{ State, ID string } }
		}
		if err == nil && json.Unmarshal(raw, &reply) == nil {
			v := reply.Result.Value
			switch v.State {
			case "identified":
				if evidence := Identified(v.ID); evidence.IsIdentified() {
					return evidence
				}
			case "browser_error", "sign_in_required":
				return Observation{State: v.State}
			case "other_page", "home_identity_unavailable", "home_bootstrap_unavailable", "home_controls_without_self_id":
				last = Observation{State: v.State}
			}
		} else if last.State == "not_observed" && ctx.Err() == nil {
			last = Observation{State: "identity_probe_unavailable"}
		}
		select {
		case <-ctx.Done():
			return last
		case <-ticker.C:
		}
	}
}
