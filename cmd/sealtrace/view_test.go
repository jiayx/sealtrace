package main

import (
	"context"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/jiayx/sealtrace/core"
)

func fixture() core.Report {
	return core.Report{Verdict: "sources", Selected: "13834", CheckedAt: "2026-12-30T10:20:00Z", Sources: []core.Source{
		{URL: "https://pkddownload1.icao.int/CRLs/CHN_CHN.crl", State: "verified", Number: "13834", Entries: 60, Issued: "2026-12-30T00:00:00Z", Next: "2027-01-01T00:00:00Z"},
		{URL: "https://pkddownload2.icao.int/CRLs/CHN.crl", State: "verified", Number: "13834", Entries: 60, Issued: "2026-12-30T00:00:00Z", Next: "2027-01-01T00:00:00Z"},
	}}
}

func TestSnapshots(t *testing.T) {
	dir := os.Getenv("SEALTRACE_PREVIEW")
	if dir == "" {
		t.Skip("set SEALTRACE_PREVIEW to render the screens")
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	for _, spec := range []struct {
		page          page
		name          string
		width, height int
		scale         float32
	}{
		{form, "home", 390, 754, 1}, {form, "compact", 320, 720, 1}, {form, "tablet", 768, 850, 1},
		{form, "preview", 390, 744, 3}, {result, "lists", 390, 1020, 1}, {scanning, "scan", 390, 744, 1},
		{help, "help", 390, 1150, 1}, {failure, "failed", 390, 720, 1}, {checking, "checking", 390, 744, 1},
	} {
		a := newApp()
		a.page.Set(spec.page)
		a.report = fixture()
		a.problem = "accessDenied"
		img := ui.Render(a.view, spec.width, spec.height, spec.scale)
		f, err := os.Create(filepath.Join(dir, spec.name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, img); err != nil {
			t.Fatal(err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

func withUI(t *testing.T, a *app) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(a.view, 390, 960)
	t.Cleanup(tt.Close)
	return tt
}
func click(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	if err := tt.Click(name); err != nil {
		t.Fatalf("click %s: %v, %q", name, err, tt.Texts())
	}
}
func fill(t *testing.T, tt *ui.Tester, label, text string) {
	t.Helper()
	if err := tt.Focus(label + "输入框"); err != nil {
		t.Fatal(err)
	}
	tt.Type(text)
}
func await(t *testing.T, tt *ui.Tester, condition func() bool) {
	t.Helper()
	for until := time.Now().Add(3 * time.Second); time.Now().Before(until); {
		tt.Frame()
		if condition() {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("view did not update: %q", tt.Texts())
}

func TestForm(t *testing.T) {
	a := newApp()
	tt := withUI(t, a)
	click(t, tt, "开始 NFC 扫描")
	if !tt.HasText("护照号码需填写 9 位字母或数字。") {
		t.Fatal(tt.Texts())
	}
	fill(t, tt, "护照号码", "ea1234567")
	if a.number.Peek() != "EA1234567" {
		t.Fatalf("number = %q", a.number.Peek())
	}
	fill(t, tt, "出生日期", "010229")
	click(t, tt, "开始 NFC 扫描")
	if !tt.HasText("请检查出生日期，按年月日填写 6 位数字。") {
		t.Fatal(tt.Texts())
	}
	click(t, tt, "使用说明")
	if !tt.HasText("保护个人信息") {
		t.Fatal(tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	if a.page.Peek() != form || a.number.Peek() != "EA1234567" {
		t.Fatal("return lost draft")
	}
	click(t, tt, "清空")
	if a.number.Peek() != "" || a.birth.Peek() != "" || a.expiry.Peek() != "" {
		t.Fatal("form did not clear")
	}
}

func TestSourcesAndRefresh(t *testing.T) {
	a := newApp()
	a.query = func(ctx context.Context, card *core.Scan) core.Report {
		if card != nil {
			t.Error("unexpected passport")
		}
		return fixture()
	}
	tt := withUI(t, a)
	click(t, tt, "查看吊销清单")
	await(t, tt, func() bool { return tt.HasText("清单可用") })
	for _, name := range []string{"CHN_CHN.crl", "CHN.crl", "验签通过", "60 条"} {
		if !tt.HasText(name) {
			t.Fatalf("missing %s in %q", name, tt.Texts())
		}
	}
	revision := a.revision.Peek()
	click(t, tt, "刷新清单")
	await(t, tt, func() bool { return a.revision.Peek() > revision && tt.HasText("清单可用") })
	click(t, tt, "返回首页")
	if a.page.Peek() != form || a.report.Selected != "" {
		t.Fatal("result retained")
	}
}

func TestSummaryFailsClosed(t *testing.T) {
	for _, tt := range []struct {
		verdict      string
		lists        bool
		serial, want string
	}{
		{"sources", true, "", "清单可用"}, {"revoked", false, "AB", "签发证书已吊销"},
		{"notListed", false, "AB", "未列入吊销清单"}, {"notListed", false, "", "无法判断吊销状态"},
		{"sources", false, "", "无法判断吊销状态"}, {"unexpected", false, "A", "无法判断吊销状态"},
		{"notListed", true, "AB", "暂无可用清单"},
	} {
		t.Run(fmt.Sprintf("%s-%t-%s", tt.verdict, tt.lists, tt.serial), func(t *testing.T) {
			r := fixture()
			r.Verdict, r.Serial = tt.verdict, tt.serial
			if got := describe(r, tt.lists).title; got != tt.want {
				t.Fatalf("got %s", got)
			}
			r.Selected = "other"
			if got := describe(r, tt.lists); got.accent != amber {
				t.Fatalf("unexpected verdict %s", got.title)
			}
		})
	}
}

func TestCancelledReadCannotOpenFailure(t *testing.T) {
	for _, background := range []bool{false, true} {
		t.Run(fmt.Sprintf("background=%t", background), func(t *testing.T) {
			a := newApp()
			released := make(chan struct{})
			a.read = func(ctx context.Context, n, b, e string, progress func(string)) (*core.Scan, string) {
				progress("reading")
				<-ctx.Done()
				progress("verifying")
				close(released)
				return nil, "timeout"
			}
			tt := withUI(t, a)
			fill(t, tt, "护照号码", "E12345678")
			fill(t, tt, "出生日期", "000229")
			fill(t, tt, "有效期至", "310101")
			click(t, tt, "开始 NFC 扫描")
			await(t, tt, func() bool { return tt.HasText("正在读取签发证书") })
			if background {
				a.home(true)
			} else {
				click(t, tt, "取消扫描")
			}
			select {
			case <-released:
			case <-time.After(time.Second):
				t.Fatal("reader not cancelled")
			}
			tt.Frame()
			if a.page.Peek() != form || (a.number.Peek() == "") != background || a.problem != "" {
				t.Fatal("stale reply or lost input")
			}
		})
	}
}

func TestBackgroundDropsLookup(t *testing.T) {
	a := newApp()
	released := make(chan struct{})
	a.query = func(ctx context.Context, card *core.Scan) core.Report {
		<-ctx.Done()
		close(released)
		return fixture()
	}
	tt := withUI(t, a)
	fill(t, tt, "护照号码", "E12345678")
	click(t, tt, "查看吊销清单")
	a.home(true)
	select {
	case <-released:
	case <-time.After(time.Second):
		t.Fatal("query not cancelled")
	}
	tt.Frame()
	if a.page.Peek() != form || a.number.Peek() != "" || a.report.Selected != "" {
		t.Fatal("background retained data")
	}
}

func TestReaderFailureAndRetry(t *testing.T) {
	a := newApp()
	a.read = func(context.Context, string, string, string, func(string)) (*core.Scan, string) {
		return nil, "disabled"
	}
	tt := withUI(t, a)
	fill(t, tt, "护照号码", "E12345678")
	fill(t, tt, "出生日期", "000229")
	fill(t, tt, "有效期至", "310101")
	click(t, tt, "开始 NFC 扫描")
	await(t, tt, func() bool { return tt.HasText("NFC 未开启") })
	click(t, tt, "返回核对信息")
	if a.number.Peek() != "E12345678" || a.birth.Peek() != "000229" {
		t.Fatal("cannot retry without retyping")
	}
	click(t, tt, "开始 NFC 扫描")
	await(t, tt, func() bool { return tt.HasText("NFC 未开启") })
	click(t, tt, "清除并退出扫描")
	if a.page.Peek() != form || a.number.Peek() != "" || a.expiry.Peek() != "" {
		t.Fatal("exit retained data")
	}
}
