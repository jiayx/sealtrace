package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/jiayx/sealtrace/internal/nfc"
)

func main() {
	mygo.SystemBars.SetStyle(mygo.BarStyleDark)
	mygo.App.WhenReady(func() {
		app := newApp()
		mygo.NewWindow(mygo.WindowOptions{
			Title: "签迹", Width: 390, Height: 800, BackgroundColor: canvasColor,
			Content: ui.View(app.view),
		})
		mygo.Power.OnSuspend(func() { app.home(true) })
		mygo.Power.OnResume(func() { go nfc.Protect() })
		go nfc.Protect()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
