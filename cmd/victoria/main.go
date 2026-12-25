package main

import (
	"log"

	"fyne.io/fyne/v2/app"

	"github.com/Arefxxxx/VICTORIA/internal/platform"
	"github.com/Arefxxxx/VICTORIA/ui"
)

func main() {
	application := app.NewWithID("com.victoria.app")
	// This fallback is intentionally explicit. Platform providers must be
	// implemented and validated before claiming real counters on a target OS.
	provider := platform.NewUnsupportedProvider("The Go platform provider has not been validated for this target yet.")
	applicationUI, err := ui.New(application, provider)
	if err != nil {
		log.Printf("could not initialize VICTORIA: %v", err)
		return
	}
	applicationUI.Run()
}
