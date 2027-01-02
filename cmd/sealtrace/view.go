package main

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"
)

var (
	row   = s.Of(s.Align(s.Center), s.Gap(8))
	title = s.Of(s.FontSize(19), s.FontWeight(s.Bold), s.TextColor(ink))
	label = s.Of(s.FontSize(15), s.FontWeight(s.Semibold), s.TextColor(ink))
	note  = s.Of(s.FontSize(13), s.LineHeight(1.45), s.TextColor(muted))
	body  = s.Of(s.FontSize(15), s.LineHeight(1.53), s.TextColor(muted))
	panel = s.Of(s.Width(s.Fill), s.Padding(17), s.Radius(17), s.Gap(10), s.Background(white), s.BorderWidth(1), s.BorderColor(line))
	bare  = s.Of(s.Padding(0), s.BorderWidth(0), s.Background(paper), s.TextColor(teal),
		s.Height(42), s.Hover(s.Background(mint)), s.Pressed(s.Background(mint)))
)

func (a *app) view() {
	c := ui.Current()
	a.post = c.Post
	a.blur = c.Blur
	compact := ui.NewMemo(func() bool { return c.Size().Get().Width < 365 })
	// The root paints behind the transparent system bars, outside the safe area.
	theme := ui.LightTheme().WithAccent(teal)
	theme.Background, theme.Text = paper, ink
	c.SetTheme(theme)
	ui.Column().Style(s.Align(s.Center), s.Width(s.Fill), s.Height(s.Fill), s.Background(paper), s.TextColor(ink)).Children(func() {
		ui.Dynamic(func() {
			current := a.page.Get()
			small := compact.Get()
			inset := float32(20)
			if small {
				inset = 15
			}
			if current != form {
				ui.Shortcut(0, ui.KeyEscape, a.back)
			}
			a.toolbar(current, inset)
			scroll := ui.ScrollView().KeyboardDismiss().Style(s.Width(s.Fill), s.Grow(1), s.Basis(0), s.MinHeight(0), s.Align(s.Center))
			if current == result {
				scroll.PullToRefresh(a.refreshing, a.refresh)
			}
			scroll.Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.MaxWidth(560), s.Padding(12, inset, 26), s.Gap(18), s.NoShrink(true)).Children(func() {
					switch current {
					case form:
						a.form(small)
					case help:
						a.help()
					case scanning, checking:
						a.pending(current)
					case failure:
						a.failure()
					case result:
						ui.Dynamic(func() {
							a.revision.Get()
							a.result()
						})
					}
				})
			})
		})
	})
}

func action(text string, icon *ui.SVG, primary bool, press func()) {
	bg, fg, border, active := white, teal, line, mint
	if primary {
		bg, fg, border, active = teal, white, teal, s.Hex("#064E44")
	}
	radius := float32(15)
	if mobile.Current() == mobile.Material {
		radius = 27
	}
	button := ui.Button("").Label(text).OnClick(press).Style(row, s.Justify(s.Center), s.Padding(0, 12), s.Width(s.Fill), s.Height(54), s.Radius(radius),
		s.Background(bg), s.BorderWidth(1), s.BorderColor(border), s.Hover(s.Background(bg)), s.Pressed(s.Background(active))).Children(func() {
		if icon != nil {
			glyph(icon, 22, fg)
		}
		ui.Text(text).Style(s.FontSize(17), s.FontWeight(s.Semibold), s.TextColor(fg))
	})
	pressFeedback(button)
}

func pressFeedback(button ui.Element) {
	if mobile.Current() == mobile.Material {
		mobile.Ink(button)
	}
}

func (a *app) toolbar(current page, inset float32) {
	if current == form {
		ui.Column().Style(s.Width(s.Fill), s.MaxWidth(560), s.Padding(0, inset), s.NoShrink(true)).Children(func() {
			ui.Row().Style(row, s.Height(56), s.Width(s.Fill)).Children(func() {
				ui.Image(mark).Style(s.Width(33), s.Height(33), s.Radius(10))
				ui.Text("签迹").Style(title, s.FontSize(21))
				ui.Text("SealTrace").Style(label, s.TextColor(teal), s.Grow(1))
				helpButton := ui.Button("").Label("使用说明").OnClick(func() { a.stop(); a.page.Set(help) }).
					Style(bare, s.Height(48), row, s.Gap(5), s.Padding(0, 2)).Children(func() {
					glyph(question, 18, teal)
					ui.Text("使用说明").Style(s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(teal))
				})
				pressFeedback(helpButton)
			})

		})
		return
	}
	heading := map[page]string{help: "使用说明", scanning: "扫描护照", checking: "核对清单", failure: "扫描未完成", result: "证书核对结果"}[current]
	if current == result && a.card == nil {
		heading = "吊销清单"
	}
	mobile.TopBar(mobile.TopBarOptions{Title: heading, Background: paper, Leading: func() {
		height := float32(44)
		icon := left
		if mobile.Current() == mobile.Material {
			height = 48
			icon = arrowBack
		}
		b := ui.Button("").Label("返回首页").OnClick(a.back).Style(bare, s.Width(48), s.Height(height), s.Radius(height/2)).Children(func() { glyph(icon, 24, teal) })
		pressFeedback(b)
	}})
}

func (a *app) form(small bool) {
	hero(small)
	number, birth, expiry := &a.fields[0], &a.fields[1], &a.fields[2]
	ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
		ui.Row().Style(row, s.Height(44)).Children(func() {
			ui.Text("护照信息").Style(title, s.Grow(1))
			ui.Show(func() bool { return a.number.Get() != "" || a.birth.Get() != "" || a.expiry.Get() != "" }, func() {
				ui.Button("清空").OnClick(func() { a.blur(); a.clear() }).Style(bare, s.Height(44), s.MinWidth(48), s.FontSize(14), s.Padding(0, 5))
			})
		})
		a.field("护照号码", "9 位字母或数字", a.number, number, func() { birth.Focus() })
		ui.Row().Style(s.Width(s.Fill), s.Gap(13)).Children(func() {
			a.field("出生日期", "YYMMDD", a.birth, birth, func() { expiry.Focus() })
			a.field("有效期至", "YYMMDD", a.expiry, expiry, nil)
		})
		ui.Show(func() bool { return a.warning.Get() != "" }, func() {
			ui.Text(a.warning).Style(note, s.TextColor(red))
		})
	})
	ui.Column().Style(s.Gap(11), s.Width(s.Fill)).Children(func() {
		action("开始 NFC 扫描", waves, true, a.scan)
		ui.Row().Style(row, s.Gap(4), s.Justify(s.Center)).Children(func() {
			glyph(lock, 15, muted)
			ui.Text("信息仅用于连接芯片，不上传、不保存。").Style(note)
		})
	})
	ui.Column().Style(s.Width(s.Fill), s.BorderColor(line), s.BorderWidth(1, 0, 0, 0), s.PaddingTop(7)).Children(func() {
		entry := ui.Button("").Label("查看吊销清单").OnClick(a.lookup).Style(bare, row, s.Width(s.Fill), s.Height(52), s.Radius(12), s.Gap(8)).Children(func() {
			glyph(list, 21, teal)
			ui.Text("查看吊销清单").Style(label, s.Grow(1), s.TextAlign(s.Start))
			ui.Text("ICAO PKD").Style(note)
			glyph(right, 17, muted)
		})
		pressFeedback(entry)
	})
}

func hero(small bool) {
	font, inset := float32(25), float32(19)
	if small {
		font, inset = 22, 14
	}
	ui.Column().Style(s.Width(s.Fill), s.Height(156), s.Overflow(s.Clip), s.Radius(21), s.Background(s.Hex("#0D544A")),
		s.Gap(9), s.Justify(s.Center)).Children(func() {
		ui.Image(cover).Fit(ui.FillBox).Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Width(s.Fill), s.Height(s.Fill))
		ui.Image(booklet).Fit(ui.Contain).Style(s.Position(s.Absolute), s.Top(0), s.Right(0), s.Width(s.Percent(42)), s.Height(s.Fill))
		ui.Column().Style(s.Gap(9), s.PaddingLeft(inset)).Children(func() {
			ui.Text("中国内地电子护照").Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Hex("#C1E6D9")))
			ui.Text("证书吊销查询").Style(s.FontSize(font), s.FontWeight(s.Bold), s.TextColor(white))
			ui.Text("在本机核对签发证书").Style(s.FontSize(14), s.TextColor(s.Hex("#E0F1EA")))
		})
	})
}

func (a *app) field(name, hint string, value *ui.Signal[string], ref *ui.Element, next func()) {
	date := value != a.number
	box := ui.Column().Style(s.Gap(8))
	if date {
		box.Style(s.Grow(1), s.Basis(0), s.MinWidth(0))
	} else {
		box.Style(s.Width(s.Fill))
	}
	box.Children(func() {
		ui.Text(name).Style(label)
		input := ui.TextInput(value).Placeholder(hint).Autocorrect(false).Autofill(ui.AutofillNone)
		if date {
			input.Keyboard(ui.KeyboardNumber).MaxLength(6)
		} else {
			input.Keyboard(ui.KeyboardASCII).Capitalize(ui.CapitalizeCharacters).MaxLength(9)
		}
		if next != nil {
			input.ReturnKey(ui.ReturnNext).OnSubmit(next)
		} else {
			input.ReturnKey(ui.ReturnDone).OnSubmit(a.blur)
		}
		input.OnChange(func() {
			a.warning.Set("")
			raw := value.Peek()
			cleaned := strings.Map(func(r rune) rune {
				if r >= '0' && r <= '9' {
					return r
				}
				if !date {
					if r >= 'a' && r <= 'z' {
						return r - 'a' + 'A'
					}
					if r >= 'A' && r <= 'Z' {
						return r
					}
				}
				return -1
			}, raw)
			if cleaned != raw {
				value.Set(cleaned)
			}
		})
		input.Ref(ref)
		input.Label(name+"输入框").Style(s.Width(s.Fill), s.MinWidth(0), s.Height(54), s.FontSize(17), s.Background(white),
			s.Radius(13), s.BorderWidth(1.2), s.BorderColor(line), s.Padding(0, 13), s.TextColor(ink),
			s.Focused(s.BorderColor(teal), s.BorderWidth(1.6)))
	})
}
