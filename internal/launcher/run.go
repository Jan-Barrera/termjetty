package launcher

import (
	"github.com/wailsapp/wails/v3/pkg/application"

	termjettyfrontend "github.com/Jan-Barrera/termjetty/frontend"
	"github.com/Jan-Barrera/termjetty/internal/app"
)

func Run() error {
	svc, err := app.New()
	if err != nil {
		return err
	}

	wailsApp := application.New(application.Options{
		Name:        "TermJetty",
		Description: "macOS SSH Terminal Manager",
		Services: []application.Service{
			application.NewService(svc),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(termjettyfrontend.Dist),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})
	app.WireWailsApplication(svc, wailsApp)

	wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:     "TermJetty",
		Width:     1280,
		Height:    800,
		MinWidth:  900,
		MinHeight: 600,
		URL:       "/",
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 0,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		BackgroundColour: application.NewRGB(22, 22, 26),
	})

	return wailsApp.Run()
}