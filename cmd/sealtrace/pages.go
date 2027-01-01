package main

import (
	"fmt"
	"runtime"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func scope() {
	ui.Row().Style(s.Gap(10), s.Align(s.Start)).Children(func() {
		glyph(shield, 20, teal)
		ui.Text("多本护照可能共用一张签发证书。查询结果不能证明护照仍有效、未挂失或可用于出入境。").Style(note, s.Grow(1), s.Basis(0))
	})
}

func (a *app) help() {
	a.header("使用说明")
	for i, step := range [][2]string{
		{"填写资料页信息", "请使用本人或经持有人同意的中国内地电子护照。输入 9 位护照号码，出生日期和有效期各填 6 位数字。例如 2031 年 5 月 8 日填 310508。"},
		{"贴近芯片", "打开 NFC，取下厚手机壳。点击扫描，将手机顶部或背面贴近护照封面、资料页或封底。感应到芯片后保持不动。"},
		{"核对签发证书", "签迹核验芯片中的签名文件和签发证书链，再从 ICAO 的两个来源获取中国证书吊销清单，核对签发机构和证书序列号。"},
		{"保护个人信息", "护照信息仅在本机内存中使用。应用不读取姓名、照片或指纹数据组，不向查询源发送护照信息或证书序列号。扫描成功后清空输入，切到后台会清除本次查询。"},
	} {
		ui.Column().Style(panel).Children(func() {
			ui.Row().Style(row).Children(func() {
				ui.Text(fmt.Sprintf("%02d", i+1)).Style(label, s.TextColor(teal))
				ui.Text(step[0]).Style(label, s.FontSize(16))
			})
			ui.Text(step[1]).Style(body)
		})
	}
	scope()
	action("返回填写", nil, false, a.back)
}

var steps = map[string]string{
	"waiting":   "将手机贴近护照",
	"access":    "正在建立安全连接",
	"reading":   "正在读取签发证书",
	"verifying": "正在验证芯片签名",
}

func (a *app) pending(current page) {
	scanningNow := current == scanning
	heading, tip, button := "核对清单", "正在连接 ICAO 的两个公开数据源。", "取消查询"
	if scanningNow {
		heading, button = "扫描护照", "取消扫描"
		tip = "将手机背面的 NFC 感应区贴近护照封面或资料页，感应到芯片后保持不动。"
		if runtime.GOOS == "ios" {
			tip = "将 iPhone 顶部贴近护照封面或资料页，感应到芯片后保持不动。"
		}
	} else if a.card != nil {
		tip = "芯片读取完成，可以移开护照。签迹将在本机比对证书序列号。"
	}
	a.header(heading)
	ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(20), s.Padding(32, 14)).Children(func() {
		if scanningNow {
			ui.Image(readerArt).Style(s.Width(220), s.Height(212))
			ui.Text(func() string { return steps[a.stage.Get()] }).Style(title, s.FontSize(22))
		} else {
			ui.Box().Style(s.Width(132), s.Height(132), s.Radius(66), s.Background(mint), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				glyph(list, 64, teal)
			})
			ui.Text("正在下载并验证吊销清单").Style(title, s.TextAlign(s.Center))
		}
		ui.Text(tip).Style(body, s.TextAlign(s.Center), s.Width(s.Fill))
		if scanningNow {
			ui.Row().Style(s.Gap(6)).Children(func() {
				for i := range 4 {
					ui.Box().Style(s.Width(33), s.Height(5), s.Radius(3), s.Background(func() s.Color {
						if i <= map[string]int{"waiting": 0, "access": 1, "reading": 2, "verifying": 3}[a.stage.Get()] {
							return teal
						}
						return line
					}))
				}
			})
		} else {
			ui.Spinner().Style(s.TextColor(teal))
		}
	})
	action(button, nil, false, a.back)
}

var problems = map[string][2]string{
	"busy":         {"读卡器正在使用", "请先关闭其他正在使用 NFC 的应用，再重新扫描。"},
	"unsupported":  {"无法使用 NFC", "请使用支持 NFC 的真机。iPhone 还需要带 NFC 权限的签名。"},
	"disabled":     {"NFC 未开启", "请在手机系统设置中打开 NFC，再返回扫描。"},
	"invalidInput": {"请核对护照信息", "请按护照资料页上的号码、出生日期和有效期填写。"},
	"notPassport":  {"未识别到护照芯片", "请移开银行卡等其他感应卡，确认使用的是带芯片标志的电子护照。"},
	"accessDenied": {"无法建立安全连接", "请核对护照号码和两个日期，尤其注意字母 O 和数字 0。部分芯片的访问协议可能暂不受支持。"},
	"interrupted":  {"扫描中断", "请取下厚手机壳，把手机贴紧护照。感应到芯片后保持不动，直到读取完成。"},
	"timeout":      {"扫描超时", "试着把手机背面从封面缓慢移动到资料页或封底，感应到芯片后保持不动。"},
	"invalidSod":   {"无法读取签发证书", "芯片中的签名文件缺失或格式不受支持，无法判断吊销状态。"},
	"untrusted":    {"签名未能验证", "仅支持中国内地护照签发机构。芯片签名或签发证书链未能通过验证，无法判断是否吊销。"},
	"trustError":   {"证书库不可用", "本地信任证书未能验证，请更新应用后重试。"},
}

func (a *app) failure() {
	problem, ok := problems[a.problem]
	if !ok {
		problem = problems["interrupted"]
	}
	a.header("扫描未完成")
	ui.Column().Style(panel, s.Align(s.Center), s.Padding(36, 20), s.Gap(14)).Children(func() {
		ui.Box().Style(s.Width(64), s.Height(64), s.Radius(32), s.Background(s.Hex("#FBEED7")), s.Align(s.Center), s.Justify(s.Center)).Children(func() { glyph(alert, 33, amber) })
		ui.Text(problem[0]).Style(title)
		ui.Text(problem[1]).Style(body, s.TextAlign(s.Center), s.Width(s.Fill))
	})
	action("返回核对信息", nil, true, a.back)
	action("清除并退出扫描", nil, false, func() { a.home(true) })
}
