package main

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func makeRegisterScreen(w fyne.Window) fyne.CanvasObject {
	title := widget.NewLabelWithStyle(
		"Registering to our quiz!",
		fyne.TextAlignCenter, fyne.TextStyle{Bold: true},
	)

	nameEntry := widget.NewEntry()
	nameEntry.SetPlaceHolder("Name")

	passwordEntry := widget.NewPasswordEntry()
	passwordEntry.SetPlaceHolder("Password (min 8 characters)")

	confirmEntry := widget.NewPasswordEntry()
	confirmEntry.SetPlaceHolder("Repeat Password")

	errLabel := widget.NewLabelWithStyle("", fyne.TextAlignCenter, fyne.TextStyle{})
	errLabel.Hide()

	showError := func(msg string) {
		errLabel.SetText(msg)
		errLabel.Show()
	}

	confirmBtn := widget.NewButtonWithIcon("Confirm", theme.ConfirmIcon(), func() {
		name := strings.TrimSpace(nameEntry.Text)
		pass := passwordEntry.Text
		confirm := confirmEntry.Text

		if name == "" {
			showError("Name cannot be empty")
			return
		}
		if len(pass) < 8 {
			showError("Password too short (min 8 characters)")
			return
		}
		if pass != confirm {
			showError("Passwords do not match")
			return
		}

		err := createUser(name, pass)
		if err != nil {
			if strings.Contains(err.Error(), "UNIQUE constraint failed") {
				showError("User already exists")
			} else {
				showError("Error: " + err.Error())
			}
			return
		}

		user := &User{Name: name, Password: pass, Points: 135}
		w.SetContent(makeSettingsScreen(w, user))
	})
	confirmBtn.Importance = widget.HighImportance

	backBtn := widget.NewButton("Go back", func() {
		w.SetContent(makeLoginScreen(w))
	})

	form := container.NewVBox(
		nameEntry,
		passwordEntry,
		confirmEntry,
		errLabel,
	)

	buttons := container.NewGridWithColumns(2, backBtn, confirmBtn)

	return container.NewVBox(
		title,
		form,
		buttons,
	)
}
