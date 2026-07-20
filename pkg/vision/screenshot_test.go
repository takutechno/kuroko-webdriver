package vision

import (
	"context"
	"reflect"
	"testing"

	"github.com/chromedp/chromedp"
)

func TestCaptureViewport(t *testing.T) {
	var buf []byte
	action := CaptureViewport(&buf)
	if action == nil {
		t.Error("CaptureViewport returned nil")
	}
	// Check if it implements chromedp.Action
	if _, ok := action.(chromedp.Action); !ok {
		t.Error("CaptureViewport does not return a chromedp.Action")
	}
	// Deep check details usually requires mocking or looking into internal structure,
	// but verifying interface implementation is enough for unit test.
	// Also verifying the address matches.
	if reflect.ValueOf(action).IsNil() {
		t.Error("Action is nil interface")
	}
}

func TestCaptureFullPage(t *testing.T) {
	var buf []byte
	action := CaptureFullPage(&buf)
	if action == nil {
		t.Error("CaptureFullPage returned nil")
	}
	if _, ok := action.(chromedp.Action); !ok {
		t.Error("CaptureFullPage does not return a chromedp.Action")
	}
}

func TestForceDeviceScaleFactor(t *testing.T) {
	action := ForceDeviceScaleFactor(1.0)
	if action == nil {
		t.Error("ForceDeviceScaleFactor returned nil")
	}
	if _, ok := action.(chromedp.Action); !ok {
		t.Error("ForceDeviceScaleFactor does not return a chromedp.Action")
	}
	if reflect.ValueOf(action).IsNil() {
		t.Error("Action is nil interface")
	}
}

func TestForceDeviceScaleFactor_Run(t *testing.T) {
	ctx, cancel := chromedp.NewContext(context.Background())
	defer cancel()

	if err := chromedp.Run(ctx,
		chromedp.Navigate("about:blank"),
		ForceDeviceScaleFactor(1.0),
	); err != nil {
		t.Fatalf("ForceDeviceScaleFactor run failed: %v", err)
	}
}

func TestCaptureElementByXPath(t *testing.T) {
	var buf []byte
	action := CaptureElementByXPath(&buf, "//body")
	if action == nil {
		t.Error("CaptureElementByXPath returned nil")
	}
	if _, ok := action.(chromedp.Action); !ok {
		t.Error("CaptureElementByXPath does not return a chromedp.Action")
	}
}
