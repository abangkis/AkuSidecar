package appshell

import (
	"context"
	"encoding/json"
	"errors"
	"time"
)

// NavigateCaptureHost starts only the uniquely identified, caller-owned static
// host after server bindings exist. It retains the root pipe and detaches only
// the temporary page session; command acceptance is not Bridge readiness.
func NavigateCaptureHost(ctx context.Context, protocol CaptureProtocol, launchURL, hostURL string) error {
	if protocol == nil || launchURL == "" || hostURL == "" {
		return errors.New("capture host protocol unavailable")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	targetID, err := findCaptureHost(ctx, protocol, launchURL)
	if err != nil {
		return err
	}
	return withCaptureHost(ctx, protocol, targetID, func(sessionID string) error {
		// Recheck ownership after attaching, before sending the ephemeral key.
		current, err := findCaptureHost(ctx, protocol, launchURL)
		if err != nil || current != targetID {
			return errors.New("capture host target changed")
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		raw, err := protocol.Call(ctx, "Page.navigate", map[string]string{"url": hostURL}, sessionID)
		if err != nil {
			return errors.New("capture host navigation command failed")
		}
		var navigation struct {
			ErrorText string `json:"errorText"`
			LoaderID  string `json:"loaderId"`
		}
		if json.Unmarshal(raw, &navigation) != nil || navigation.ErrorText != "" || (launchURL != hostURL && navigation.LoaderID == "") {
			return errors.New("capture host navigation rejected")
		}
		return nil
	})
}

func findCaptureHost(ctx context.Context, protocol CaptureProtocol, launchURL string) (string, error) {
	lookupCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	ticker := time.NewTicker(25 * time.Millisecond)
	defer ticker.Stop()
	targetID := ""
	for targetID == "" {
		raw, err := protocol.Call(lookupCtx, "Target.getTargets", nil, "")
		if err != nil {
			return "", errors.New("capture host target lookup failed")
		}
		var result struct {
			TargetInfos []struct {
				ID   string `json:"targetId"`
				Type string `json:"type"`
				URL  string `json:"url"`
			} `json:"targetInfos"`
		}
		if json.Unmarshal(raw, &result) != nil {
			return "", errors.New("capture host target response invalid")
		}
		for _, target := range result.TargetInfos {
			if target.Type != "page" || target.URL != launchURL {
				continue
			}
			if targetID != "" {
				return "", errors.New("capture host target identity ambiguous")
			}
			targetID = target.ID
		}
		if targetID == "" {
			select {
			case <-lookupCtx.Done():
				return "", errors.New("capture host target unavailable")
			case <-ticker.C:
			}
		}
	}
	return targetID, nil
}

func withCaptureHost(ctx context.Context, protocol CaptureProtocol, targetID string, call func(string) error) error {
	raw, err := protocol.Call(ctx, "Target.attachToTarget", map[string]any{"targetId": targetID, "flatten": true}, "")
	if err != nil {
		return errors.New("capture host session attach failed")
	}
	var attached struct {
		SessionID string `json:"sessionId"`
	}
	if json.Unmarshal(raw, &attached) != nil || attached.SessionID == "" {
		return errors.New("capture host session response invalid")
	}
	defer func() {
		detachCtx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_, _ = protocol.Call(detachCtx, "Target.detachFromTarget", map[string]string{"sessionId": attached.SessionID}, "")
	}()
	return call(attached.SessionID)
}
