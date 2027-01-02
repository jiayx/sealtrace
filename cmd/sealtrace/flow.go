package main

import (
	"context"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/jiayx/sealtrace/core"
	"github.com/jiayx/sealtrace/internal/nfc"
)

type page int

const (
	form page = iota
	help
	scanning
	checking
	failure
	result
)

// Only the UI thread owns these fields. Each asynchronous operation captures
// a generation so that a late NFC or network callback cannot reopen a page.
type app struct {
	page                  *ui.Signal[page]
	fields                [3]ui.Element
	refreshing            *ui.Signal[bool]
	revision              *ui.Signal[int]
	number, birth, expiry *ui.Signal[string]
	warning, stage        *ui.Signal[string]
	problem               string
	card                  *core.Scan
	report                core.Report
	cancel                context.CancelFunc
	generation            uint64
	post                  func(func())
	blur                  func()
	read                  func(context.Context, string, string, string, func(string)) (*core.Scan, string)
	query                 func(context.Context, *core.Scan) core.Report
}

func newApp() *app {
	return &app{
		refreshing: ui.NewSignal(false), revision: ui.NewSignal(0),
		page: ui.NewSignal(form), number: ui.NewSignal(""), birth: ui.NewSignal(""), expiry: ui.NewSignal(""),
		warning: ui.NewSignal(""), stage: ui.NewSignal("waiting"),
		read: nfc.Read,
		query: func(ctx context.Context, card *core.Scan) core.Report {
			if card == nil {
				return core.Sources(ctx)
			}
			return card.Check(ctx)
		},
	}
}
func (a *app) clear() {
	a.number.Set("")
	a.birth.Set("")
	a.expiry.Set("")
	a.warning.Set("")
}

func (a *app) stop() {
	a.generation++
	a.refreshing.Set(false)
	if a.cancel != nil {
		a.cancel()
		a.cancel = nil
	}
	if a.blur != nil {
		a.blur()
	}
}

func (a *app) home(erase bool) {
	a.stop()
	a.card = nil
	a.report = core.Report{}
	a.problem = ""
	a.warning.Set("")
	if erase {
		a.clear()
	}
	a.page.Set(form)
}
func (a *app) back() { a.home(false) }

func (a *app) begin(next page, duration time.Duration) (context.Context, uint64) {
	a.stop()
	ctx, cancel := context.WithTimeout(context.Background(), duration)
	a.cancel = cancel
	a.page.Set(next)
	return ctx, a.generation
}

func (a *app) scan() {
	if a.page.Peek() != form {
		return
	}
	number, birth, expiry := strings.ToUpper(strings.TrimSpace(a.number.Peek())), a.birth.Peek(), a.expiry.Peek()
	switch {
	case !core.ValidNumber(number):
		a.fields[0].Focus()
		a.warning.Set("护照号码需填写 9 位字母或数字。")
		return
	case !core.ValidDate(birth):
		a.fields[1].Focus()
		a.warning.Set("请检查出生日期，按年月日填写 6 位数字。")
		return
	case !core.ValidDate(expiry):
		a.fields[2].Focus()
		a.warning.Set("请检查有效期，按年月日填写 6 位数字。")
		return
	}
	a.warning.Set("")
	a.stage.Set("waiting")
	ctx, id := a.begin(scanning, 65*time.Second)
	go func() {
		card, status := a.read(ctx, number, birth, expiry, func(stage string) {
			a.post(func() {
				if id == a.generation && a.page.Peek() == scanning {
					a.stage.Set(stage)
				}
			})
		})
		a.post(func() {
			if id != a.generation {
				return
			}
			switch {
			case status == "ready" && card != nil && card.Status() == "ready":
				a.clear()
				a.card = card
				a.lookup()
			case status == "cancelled":
				a.back()
			default:
				a.stop()
				a.problem = status
				a.page.Set(failure)
			}
		})
	}()
}

func (a *app) lookup() {
	a.report = core.Report{}
	ctx, id := a.begin(checking, 16*time.Second)
	a.fetch(ctx, id)
}

// Keep the existing results visible and the scroll position stable while refreshing.
func (a *app) refresh() {
	if a.page.Peek() != result || a.cancel != nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 16*time.Second)
	a.cancel = cancel
	a.refreshing.Set(true)
	a.fetch(ctx, a.generation)
}

func (a *app) fetch(ctx context.Context, id uint64) {
	card := a.card
	go func() {
		r := a.query(ctx, card)
		a.post(func() {
			if id != a.generation {
				return
			}
			a.stop()
			a.report = r
			a.revision.Set(a.revision.Peek() + 1)
			a.page.Set(result)
		})
	}()
}
