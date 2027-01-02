package main

import (
	"context"
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"
	"github.com/jiayx/sealtrace/core"
)

func TestMobileSystemBars(t *testing.T) {
	defer mobile.SetLook(mobile.Automatic)
	for _, look := range []mobile.Look{mobile.Material, mobile.Cupertino} {
		mobile.SetLook(look)
		a := newApp()
		tt := ui.NewTester(a.view, 390, 800)
		tt.SetInsets(44, 0, 24, 0)
		check := func() {
			t.Helper()
			img := tt.Image()
			for _, y := range []int{0, 23, 43, 44, 780, 799} {
				if got := img.RGBAAt(2, y); got != (color.RGBA{paper.R, paper.G, paper.B, 255}) {
					t.Fatalf("system background y=%d got %v", y, got)
				}
			}
		}
		check()
		click(t, tt, "开始 NFC 扫描")
		if !tt.Focused("护照号码输入框") {
			t.Fatal("invalid field did not receive focus")
		}
		click(t, tt, "使用说明")
		check()
		tt.FingerDown(ui.Point{X: 135, Y: 500})
		tt.FingerMove(ui.Point{X: 135, Y: 450})
		tt.FingerMove(ui.Point{X: 135, Y: 120})
		tt.FingerUp(ui.Point{X: 135, Y: 120})
		tt.Advance(time.Second)
		check()
		click(t, tt, "返回首页")
		tt.Close()
	}
}

func TestRefreshCancellation(t *testing.T) {
	a := newApp()
	a.page.Set(result)
	a.report = fixture()
	cancelled := make(chan struct{})
	a.query = func(ctx context.Context, _ *core.Scan) core.Report {
		<-ctx.Done()
		close(cancelled)
		return fixture()
	}
	tt := withUI(t, a)
	tt.SetInsets(28, 0, 24, 0)
	click(t, tt, "刷新清单")
	if !a.refreshing.Peek() || !tt.HasText("清单可用") {
		t.Fatal("button did not refresh in place")
	}
	a.refresh()
	click(t, tt, "返回首页")
	select {
	case <-cancelled:
	case <-time.After(time.Second):
		t.Fatal("refresh not cancelled")
	}
	tt.Frame()
	if a.refreshing.Peek() || a.page.Peek() != form || a.report.Selected != "" {
		t.Fatal("stale refresh")
	}
}
