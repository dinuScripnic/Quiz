package main

import (
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
)

func main() {
	if err := createDatabase(); err != nil {
		log.Fatalf("failed to initialize database: %v", err)
	}

	a := app.New()
	w := a.NewWindow("QUIZ by DS")
	w.Resize(fyne.NewSize(500, 350))
	w.SetFixedSize(false)

	w.SetContent(makeLoginScreen(w))
	w.ShowAndRun()
}
