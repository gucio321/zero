package app

import "github.com/AllenDang/giu"

const (
	windowTitle      = "Zero"
	windowW, windowH = 800, 600
)

type App struct {
	mw *giu.MasterWindow
}

func New() *App {
	return &App{}
}

func (a *App) Init() {
	// Initialize the application
	a.mw = giu.NewMasterWindow(windowTitle, windowW, windowH, 0)
}

func (a *App) Run() error {
	a.Init()
	a.mw.Run(a.render)
	return nil
}

func (a *App) render() {
}
