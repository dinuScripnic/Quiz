package main

import (
	"fmt"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

func makeSettingsScreen(w fyne.Window, user *User) fyne.CanvasObject {
	title := widget.NewLabelWithStyle(
		"Quiz Settings",
		fyne.TextAlignCenter, fyne.TextStyle{Bold: true},
	)

	// Number of questions slider
	questionCountLabel := widget.NewLabel("Number of questions: 10")
	questionSlider := widget.NewSlider(1, 50)
	questionSlider.Value = 10
	questionSlider.Step = 1
	questionSlider.OnChanged = func(v float64) {
		questionCountLabel.SetText(fmt.Sprintf("Number of questions: %d", int(v)))
	}

	// Difficulty
	difficultyLabel := widget.NewLabel("Difficulty")
	difficultySelect := widget.NewSelect([]string{"Easy", "Medium", "Hard"}, nil)
	difficultySelect.SetSelected("Easy")

	// Category
	categoryLabel := widget.NewLabel("Category")
	categorySelect := widget.NewSelect(Categories, nil)
	categorySelect.SetSelected(Categories[0])

	// Generate button
	generateBtn := widget.NewButton("Generate Quiz", nil)
	generateBtn.Importance = widget.HighImportance

	generateBtn.OnTapped = func() {
		generateBtn.Disable()
		generateBtn.SetText("Loading...")

		amount := int(questionSlider.Value)
		difficulty := ""
		switch difficultySelect.Selected {
		case "Easy":
			difficulty = "easy"
		case "Medium":
			difficulty = "medium"
		case "Hard":
			difficulty = "hard"
		}

		catIndex := 0
		for i, c := range Categories {
			if c == categorySelect.Selected {
				catIndex = i
				break
			}
		}

		go func() {
			questions, err := FetchQuestions(amount, difficulty, catIndex)
			if err != nil {
				generateBtn.Enable()
				generateBtn.SetText("Generate Quiz")
				dialog.ShowError(err, w)
				return
			}
			w.SetContent(makeQuizScreen(w, user, questions))
		}()
	}

	countRow := container.NewBorder(nil, nil, questionCountLabel, nil, questionSlider)
	diffRow := container.NewGridWithColumns(2, difficultyLabel, difficultySelect)
	catRow := container.NewGridWithColumns(2, categoryLabel, categorySelect)

	// Points display
	pointsLabel := widget.NewLabelWithStyle(
		"Your points: "+strconv.Itoa(user.Points),
		fyne.TextAlignCenter, fyne.TextStyle{},
	)

	return container.NewVBox(
		title,
		pointsLabel,
		countRow,
		diffRow,
		catRow,
		generateBtn,
	)
}
