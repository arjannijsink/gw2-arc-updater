// gw2-updater shows a small splash screen, keeps ArcDPS up to date (or
// switches it off), and then starts Guild Wars 2.
package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/lxn/walk"
	. "github.com/lxn/walk/declarative"

	"github.com/arjannijsink/gw2-arc-updater/internal/arcdps"
	"github.com/arjannijsink/gw2-arc-updater/internal/config"
	"github.com/arjannijsink/gw2-arc-updater/internal/gw2"
)

type app struct {
	cfg config.Config

	win       *walk.MainWindow
	status    *walk.Label
	pathLbl   *walk.Label
	arcCheck  *walk.CheckBox
	progress  *walk.ProgressBar
	playBtn   *walk.PushButton
	changeBtn *walk.PushButton

	countdown int
	ticker    *time.Ticker
	busy      bool
}

func main() {
	cfg, err := config.Load()
	if err != nil {
		walk.MsgBox(nil, "GW2 Updater", "Could not read settings, using defaults:\n"+err.Error(), walk.MsgBoxIconWarning)
		cfg = config.Default()
	}
	for _, a := range os.Args[1:] {
		switch a {
		case "-noarc", "--noarc":
			cfg.LoadArcDPS = false
		case "-arc", "--arc":
			cfg.LoadArcDPS = true
		}
	}
	a := &app{cfg: cfg}
	if err := a.run(); err != nil {
		walk.MsgBox(nil, "GW2 Updater", err.Error(), walk.MsgBoxIconError)
	}
}

func (a *app) run() error {
	title := Font{Family: "Segoe UI", PointSize: 20, Bold: true}
	body := Font{Family: "Segoe UI", PointSize: 9}

	err := MainWindow{
		AssignTo: &a.win,
		Title:    "GW2 Updater",
		Size:     Size{Width: 440, Height: 260},
		Font:     body,
		Layout:   VBox{Margins: Margins{Left: 18, Top: 14, Right: 18, Bottom: 14}},
		Children: []Widget{
			Label{Text: "Guild Wars 2", Font: title},
			Label{AssignTo: &a.status, Text: "Getting ready…"},
			ProgressBar{AssignTo: &a.progress, MarqueeMode: true, Visible: false},
			VSpacer{Size: 6},
			CheckBox{
				AssignTo:         &a.arcCheck,
				Text:             "Load ArcDPS (turn off after a game patch if it crashes)",
				Checked:          a.cfg.LoadArcDPS,
				OnCheckedChanged: func() { a.stopCountdown(); a.cfg.LoadArcDPS = a.arcCheck.Checked() },
			},
			Composite{
				Layout: HBox{MarginsZero: true},
				Children: []Widget{
					Label{AssignTo: &a.pathLbl, EllipsisMode: EllipsisPath},
					PushButton{AssignTo: &a.changeBtn, Text: "Change…", MaxSize: Size{Width: 80}, OnClicked: a.choosePath},
				},
			},
			VSpacer{},
			Composite{
				Layout: HBox{MarginsZero: true},
				Children: []Widget{
					HSpacer{},
					PushButton{Text: "Quit", OnClicked: func() { a.win.Close() }},
					PushButton{AssignTo: &a.playBtn, Text: "Play", OnClicked: a.play},
				},
			},
		},
	}.Create()
	if err != nil {
		return err
	}

	a.win.Synchronize(a.start)
	a.win.Run()
	return nil
}

// start resolves the game path and kicks off the auto-launch countdown.
func (a *app) start() {
	if !gw2.Valid(a.cfg.GamePath) {
		if p, err := gw2.Detect(); err == nil {
			a.cfg.GamePath = p
			a.save()
		}
	}
	if !gw2.Valid(a.cfg.GamePath) {
		a.setPath("")
		a.status.SetText("Guild Wars 2 was not found. Pick Gw2-64.exe to continue.")
		a.choosePath()
		return
	}
	a.setPath(a.cfg.GamePath)
	a.startCountdown()
}

func (a *app) setPath(p string) {
	if p == "" {
		a.pathLbl.SetText("No game selected")
		a.playBtn.SetEnabled(false)
		return
	}
	a.pathLbl.SetText(p)
	a.pathLbl.SetToolTipText(p)
	a.playBtn.SetEnabled(true)
}

func (a *app) choosePath() {
	a.stopCountdown()
	dlg := walk.FileDialog{
		Title:  "Select Gw2-64.exe",
		Filter: "Guild Wars 2 (Gw2-64.exe)|Gw2-64.exe|Programs (*.exe)|*.exe",
	}
	if a.cfg.GamePath != "" {
		dlg.InitialDirPath = filepath.Dir(a.cfg.GamePath)
	}
	ok, err := dlg.ShowOpen(a.win)
	if err != nil || !ok {
		return
	}
	if !gw2.Valid(dlg.FilePath) {
		walk.MsgBox(a.win, "GW2 Updater", "Please select Gw2-64.exe.", walk.MsgBoxIconWarning)
		return
	}
	a.cfg.GamePath = dlg.FilePath
	a.save()
	a.setPath(a.cfg.GamePath)
	a.status.SetText("Ready.")
}

func (a *app) startCountdown() {
	if a.cfg.AutoLaunchSeconds <= 0 {
		a.status.SetText("Ready.")
		return
	}
	a.countdown = a.cfg.AutoLaunchSeconds
	a.tick()
	a.ticker = time.NewTicker(time.Second)
	t := a.ticker
	go func() {
		for range t.C {
			a.win.Synchronize(func() {
				if a.ticker != t {
					return
				}
				a.countdown--
				if a.countdown <= 0 {
					a.stopCountdown()
					a.play()
					return
				}
				a.tick()
			})
		}
	}()
}

func (a *app) tick() {
	a.status.SetText(fmt.Sprintf("Starting in %d… change anything to wait.", a.countdown))
	a.playBtn.SetText(fmt.Sprintf("Play (%d)", a.countdown))
}

func (a *app) stopCountdown() {
	if a.ticker != nil {
		a.ticker.Stop()
		a.ticker = nil
	}
	if a.playBtn != nil {
		a.playBtn.SetText("Play")
	}
	if a.status != nil && !a.busy {
		a.status.SetText("Ready.")
	}
}

func (a *app) play() {
	if a.busy || !gw2.Valid(a.cfg.GamePath) {
		return
	}
	a.stopCountdown()
	a.busy = true
	a.save()
	for _, w := range []walk.Widget{a.playBtn, a.changeBtn, a.arcCheck} {
		w.SetEnabled(false)
	}
	a.progress.SetVisible(true)

	exe, args, loadArc := a.cfg.GamePath, a.cfg.LaunchArgs, a.cfg.LoadArcDPS
	arc := arcdps.New(filepath.Dir(exe))

	go func() {
		if loadArc {
			a.setStatus("Checking for ArcDPS updates…")
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			res, err := arc.Update(ctx)
			cancel()
			if err != nil {
				msg := "ArcDPS could not be updated:\n" + err.Error() + "\n\nStart the game anyway?"
				if !a.ask(msg) {
					a.reset()
					return
				}
			} else {
				a.setStatus(res.String() + ".")
			}
		} else {
			a.setStatus("Starting without ArcDPS…")
			if err := arc.Disable(); err != nil {
				msg := "ArcDPS could not be switched off:\n" + err.Error() + "\n\nStart the game anyway?"
				if !a.ask(msg) {
					a.reset()
					return
				}
			}
		}

		a.setStatus("Starting Guild Wars 2…")
		if err := gw2.Launch(exe, args); err != nil {
			a.win.Synchronize(func() {
				walk.MsgBox(a.win, "GW2 Updater", "Could not start the game:\n"+err.Error(), walk.MsgBoxIconError)
			})
			a.reset()
			return
		}
		time.Sleep(800 * time.Millisecond)
		a.win.Synchronize(func() { a.win.Close() })
	}()
}

func (a *app) setStatus(s string) { a.win.Synchronize(func() { a.status.SetText(s) }) }

// ask shows a Yes/No box on the UI thread and waits for the answer.
func (a *app) ask(msg string) bool {
	answer := make(chan bool, 1)
	a.win.Synchronize(func() {
		answer <- walk.MsgBox(a.win, "GW2 Updater", msg, walk.MsgBoxYesNo|walk.MsgBoxIconWarning) == walk.DlgCmdYes
	})
	return <-answer
}

func (a *app) reset() {
	a.win.Synchronize(func() {
		a.busy = false
		a.progress.SetVisible(false)
		for _, w := range []walk.Widget{a.playBtn, a.changeBtn, a.arcCheck} {
			w.SetEnabled(true)
		}
		a.status.SetText("Ready.")
	})
}

func (a *app) save() {
	if err := a.cfg.Save(); err != nil {
		a.status.SetText("Could not save settings: " + err.Error())
	}
}
