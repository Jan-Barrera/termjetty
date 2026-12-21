package app

import "github.com/wailsapp/wails/v3/pkg/application"

// WireWailsApplication connects the service to the Wails app for frontend event emission.
func WireWailsApplication(svc *Service, app *application.App) {
	svc.app = app
}