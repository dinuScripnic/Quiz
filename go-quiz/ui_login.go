package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func makeLoginScreen(w fyne.Window) fyne.CanvasObject {
	title := widget.NewLabelWithStyle(
		"Welcome to our quiz. Hope you'll have fun!",
		fyne.TextAlignCenter, fyne.TextStyle{Bold: true},
	)

	nameEntry := widget.NewEntry()
	nameEntry.SetPlaceHolder("Name")

	passwordEntry := widget.NewPasswordEntry()
	passwordEntry.SetPlaceHolder("Password")

	errLabel := widget.NewLabelWithStyle("", fyne.TextAlignCenter, fyne.TextStyle{})
	errLabel.Hide()

	showError := func(msg string) {
		errLabel.SetText(msg)
		errLabel.Show()
	}

	loginBtn := widget.NewButtonWithIcon("Log In", theme.LoginIcon(), func() {
		user, err := getUser(nameEntry.Text, passwordEntry.Text)
		if err == errUserNotFound {
			showError("User does not exist")
			return
		}
		if err == errWrongPassword {
			showError("Wrong password")
			return
		}
		if err != nil {
			showError("Error: " + err.Error())
			return
		}
		w.SetContent(makeSettingsScreen(w, user))
	})
	loginBtn.Importance = widget.HighImportance

	registerBtn := widget.NewButton("Register now!", func() {
		w.SetContent(makeRegisterScreen(w))
	})

	form := container.NewVBox(
		nameEntry,
		passwordEntry,
		errLabel,
	)

	buttons := container.NewGridWithColumns(2, registerBtn, loginBtn)

	return container.NewVBox(
		title,
		form,
		buttons,
	)
}
