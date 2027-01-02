package main

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/jiayx/sealtrace/icon"
)

const canvasColor = "#EFF6F2"

var (
	paper = s.Hex(canvasColor)
	ink   = s.Hex("#162F2D")
	muted = s.Hex("#556B67")
	teal  = s.Hex("#07695B")
	mint  = s.Hex("#DDF1E9")
	line  = s.Hex("#D8E1DC")
	white = s.Hex("#FFFFFF")
	red   = s.Hex("#AC332F")
	amber = s.Hex("#885018")
	mark  = bitmap(icon.PNG)
)

func bitmap(data []byte) *ui.Bitmap {
	b, err := ui.DecodeBitmap(data)
	if err != nil {
		panic(err)
	}
	return b
}

func symbol(path string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="24" height="24"><path d="` + path + `" fill="none" stroke="#000" stroke-width="1.85" stroke-linejoin="round" stroke-linecap="round"/></svg>`))
}

var (
	question  = symbol("M9 9a3 3 0 1 1 4.5 2.6Q12 12.4 12 14M12 17h.01M22 12a10 10 0 1 1-20 0a10 10 0 1 1 20 0")
	lock      = symbol("M5 12Q5 10 7 10H17Q19 10 19 12V19Q19 21 17 21H7Q5 21 5 19ZM8 10V7a4 4 0 0 1 8 0V10M12 14V17")
	waves     = symbol("M5 9Q8 12 5 15M9 6Q15 12 9 18M13 3Q22 12 13 21M2 12H2.1")
	arrowBack = symbol("M20 12H4M11 5L4 12L11 19")
	left      = symbol("M15 5L8 12L15 19")
	right     = symbol("M9 5L16 12L9 19")
	list      = symbol("M8 3H17L21 7V19Q21 21 19 21H8Q6 21 6 19V5Q6 3 8 3ZM10 9H16M10 13H17M10 17H14")
	check     = symbol("M4 12L10 18L20 6")
	alert     = symbol("M12 4V14M12 19H12.1")
	reload    = symbol("M20 11A8 8 0 1 0 18 17M20 4V11H13")
	shield    = symbol("M12 2L20 5V11Q20 18 12 22Q4 18 4 11V5ZM8.5 11.5L11 14L15.5 9.5")
	cover     = coverArt()
)

func glyph(shape *ui.SVG, size float32, tint s.Color) {
	ui.Icon(shape).Style(s.Width(size), s.Height(size), s.TextColor(tint), s.NoShrink(true))
}

// The security lines scale to the card. The booklet and ticket keep their
// proportions even on wider tablets.
func coverArt() *ui.SVG {
	var v strings.Builder
	v.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="350" height="156" viewBox="0 0 350 156">
    <g fill="none" stroke="#33776B" stroke-width="0.55">`)
	for i := 0; i < 21; i++ {
		n := float64(i)
		fmt.Fprintf(&v, `<path d="M-5 %.1fC140 %.1f 173 %.1f 364 %.1f"/>`, 121+n*2.6, 215-n*1.7, 37+n*2.2, 136-n*8)
	}
	v.WriteString(`</g></svg>`)
	return ui.MustParseSVG([]byte(v.String()))
}

var booklet = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="147" height="156" viewBox="203 0 147 156">
<g transform="translate(309 79) rotate(18)">
  <rect x="-26" y="-52" width="53" height="103" rx="5" fill="#F5EFDB"/>
  <rect x="-26" y="-52" width="53" height="16" rx="5" fill="#D6BC86"/>
  <path d="M-26 -44H27V-36H-26Z" fill="#D6BC86"/>
  <path d="M-18 -27H19M-18 -21H19M-18 -15H3" fill="none" stroke="#8EA39D" stroke-width="2"/>
  <path d="M-17 26v14M-14 26v14M-11 26v14M-9 26v14M-7 26v14M-3 26v14M0 26v14M4 26v14M6 26v14M9 26v14M12 26v14M15 26v14M19 26v14" fill="none" stroke="#8EA39D" stroke-width="1.5"/>
</g>
<g transform="translate(268 78) rotate(-11)">
  <rect x="-41" y="-52" width="82" height="109" rx="7" fill="#164D45"/>
  <rect x="-42" y="-55" width="82" height="109" rx="7" fill="#F5E8C6"/>
  <rect x="-43" y="-57" width="82" height="109" rx="7" fill="#8A2937"/>
  <rect x="-43" y="-57" width="79" height="107" rx="7" fill="#A93847"/>
  <path d="M-36 -56V49" stroke="#842636" stroke-width="1.6"/>
  <g fill="none" stroke="#F2DFA5" stroke-width="1.45">
    <circle cy="-9" r="19"/><ellipse cy="-9" rx="9" ry="19"/>
    <path d="M-19 -9H19M-16 -19Q0 -14 16 -19M-16 1Q0 -4 16 1M0 -28V10"/>
    <path d="M-8 32H8V42H-8ZM-8 37H-3M3 37H8M3 37a3 3 0 1 1-6 0a3 3 0 1 1 6 0"/>
  </g>
  <text y="26" font-size="8" font-weight="bold" text-anchor="middle" fill="#F2DFA5">PASSPORT</text>
</g></svg>`))

var readerArt = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="220" height="212" viewBox="0 0 220 212">
<circle cx="110" cy="106" r="103" fill="#EBF3ED"/>
<circle cx="110" cy="106" r="85" fill="#DBEDE4"/>
<circle cx="110" cy="106" r="65" fill="#C6E3D6"/>
<g transform="translate(94 110) rotate(-11)">
<rect x="-38" y="-51" width="76" height="104" rx="7" fill="#9F3746"/>
<path fill="none" stroke="#F2DFA5" stroke-width="2" d="M17 0A17 17 0 1 1-17 0A17 17 0 1 1 17 0M-17 0H17M0 -17C-12 -10 -12 10 0 17C12 10 12 -10 0 -17M-11 32H11"/>
</g>
<g transform="translate(133 101) rotate(9)">
<rect x="-29" y="-56" width="58" height="112" rx="10" fill="#162F2D"/>
<rect x="-25" y="-52" width="50" height="104" rx="7" fill="#F9FCF9"/>
<rect x="-10" y="-48" width="20" height="4" rx="2" fill="#162F2D"/>
<path d="M-8 -4Q-4 0 -8 4M-2 -9Q7 0 -2 9M4 -14Q18 0 4 14" fill="none" stroke="#07695B" stroke-width="2.7" stroke-linecap="round"/>
</g></svg>`))
