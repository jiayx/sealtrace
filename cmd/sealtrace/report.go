package main

import (
	"fmt"
	"path"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/jiayx/sealtrace/core"
)

var reasons = map[string]string{
	"noList":           "没有可用的已验签清单。请检查网络、系统日期和下方的来源状态。",
	"conflict":         "两个来源的已签名清单存在冲突，请稍后刷新。",
	"issuer":           "清单签发机构与芯片证书的签发机构不匹配。",
	"validity":         "签发证书不在有效期内，清单可能已不再包含该证书。",
	"authorityRevoked": "清单包含上级签发机构证书的吊销记录，无法确认签发证书状态。",
	"predates":         "最新可用清单发布时，这张证书还未生效。",
	"trustError":       "本地信任证书未能验证，请更新应用后重试。",
	"untrusted":        "未能确认签发证书，请重新扫描。",
}
var states = map[string]string{
	"verified": "验签通过", "invalid": "格式不支持", "badSignature": "验签失败",
	"expired": "已过期", "future": "尚未生效", "unavailable": "下载失败",
}

type summary struct {
	title, message     string
	accent, background s.Color
	icon               *ui.SVG
}

func describe(r core.Report, lists bool) summary {
	verified := r.Selected != "" && slices.ContainsFunc(r.Sources, func(src core.Source) bool {
		return src.State == "verified" && src.Number == r.Selected
	})
	if verified && r.Reason == "" {
		switch {
		case lists && r.Verdict == "sources" && r.Serial == "":
			return summary{"清单可用", "这里显示的是公开的证书吊销清单，尚未查询任何护照。", teal, mint, check}
		case !lists && r.Serial != "" && r.Verdict == "revoked":
			return summary{"签发证书已吊销", "签发证书的序列号与清单中的一条记录一致。请联系签发机关了解影响。", red, s.Hex("#FBE6E4"), alert}
		case !lists && r.Serial != "" && r.Verdict == "notListed":
			return summary{"未列入吊销清单", "在本次采用的清单中，未找到这张签发证书的序列号。", teal, mint, check}
		}
	}
	message := reasons[r.Reason]
	if message == "" {
		message = "没有取得可核对的结果，请检查网络后重试。"
	}
	heading := "无法判断吊销状态"
	if lists {
		heading = "暂无可用清单"
	}
	return summary{heading, message, amber, s.Hex("#FBEED7"), alert}
}
func date(value string) string {
	when, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return "—"
	}
	return when.UTC().Format("2006-01-02 15:04")
}

func detail(name, value string) {
	ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Start)).Children(func() {
		ui.Text(name).Style(note)
		ui.Text(value).Style(note, s.Grow(1), s.Basis(0), s.MinWidth(0), s.TextAlign(s.End), s.FontWeight(s.Semibold), s.TextColor(ink))
	})
}

func sourceCard(src core.Source) {
	state := states[src.State]
	if state == "" {
		state = "状态未知"
	}
	accent, icon := amber, alert
	if src.State == "verified" {
		accent, icon = teal, check
	}
	ui.Column().Style(panel, s.Gap(8)).Children(func() {
		ui.Row().Style(row, s.Gap(4)).Children(func() {
			ui.Text(path.Base(src.URL)).Style(label, s.Grow(1))
			glyph(icon, 16, accent)
			ui.Text(state).Style(note, s.TextColor(accent))
		})
		ui.Text(strings.TrimPrefix(src.URL, "https://")).Style(note)
		if src.Number == "" {
			return
		}
		ui.Column().Style(s.Gap(5), s.Width(s.Fill), s.BorderWidth(1, 0, 0, 0), s.BorderColor(line), s.PaddingTop(9)).Children(func() {
			detail("清单编号", src.Number)
			detail("吊销记录", fmt.Sprintf("%d 条", src.Entries))
			detail("发布时间", date(src.Issued))
			detail("下次更新", date(src.Next))
		})
	})
}

func (a *app) result() {
	r, lists := a.report, a.card == nil
	info := describe(r, lists)
	refresh, done := "重新查询", "完成并清除"
	if lists {
		refresh, done = "刷新清单", "返回填写"
	}

	ui.Column().Style(panel, s.Background(info.background), s.BorderWidth(0)).Children(func() {
		ui.Row().Style(row).Children(func() {
			ui.Box().Style(s.Width(29), s.Height(29), s.Radius(15), s.Background(info.accent), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				glyph(info.icon, 21, white)
			})
			ui.Text(info.title).Style(title, s.FontSize(21), s.TextColor(info.accent), s.Grow(1))
		})
		ui.Text(info.message).Style(body, s.TextColor(ink))
		if r.Selected != "" {
			ui.Text("采用第 "+r.Selected+" 号清单").Style(note, s.TextColor(info.accent))
		}
		if r.RevokedAt != "" {
			ui.Text("吊销时间 "+date(r.RevokedAt)+" UTC").Style(note, s.TextColor(info.accent))
		}
	})
	if !lists {
		scope()
		if r.Serial != "" {
			ui.Column().Style(panel, s.Gap(8)).Children(func() {
				ui.Text("签发证书").Style(label, s.FontSize(16))
				ui.Text("序列号（十六进制）").Style(note)
				ui.Text(r.Serial).Style(note, s.TextColor(ink), s.FontWeight(s.Semibold))
				detail("签发机构", "中国护照国家签名认证机构")
				detail("芯片访问方式", r.Protocol)
				detail("证书到期", date(r.Expires))
				detail("签名验证", "EF.SOD 与证书链通过")
			})
		}
	}
	ui.Column().Style(s.Gap(5)).Children(func() {
		ui.Text("ICAO PKD 数据源").Style(title)
		stamp := "时间均为 UTC"
		if checked, err := time.Parse(time.RFC3339, r.CheckedAt); err == nil {
			stamp = "查询于 " + checked.UTC().Format(time.DateTime) + "  ·  " + stamp
		}
		ui.Text(stamp).Style(note)
	})
	for _, src := range r.Sources {
		sourceCard(src)
	}
	ui.Dynamic(func() {
		if a.refreshing.Get() {
			ui.Box().Style(s.Height(54), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Text("正在刷新清单…").Style(label, s.TextColor(teal))
			})
			return
		}
		action(refresh, reload, true, a.refresh)
	})
	action(done, nil, false, func() { a.home(!lists) })
}
