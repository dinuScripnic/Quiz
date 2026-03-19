package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

func makeQuizScreen(w fyne.Window, user *User, questions []Question) fyne.CanvasObject {
	brain := newQuizBrain(questions)

	// Placeholder that will be replaced for each question
	content := container.NewVBox()

	var showQuestion func()
	showQuestion = func() {
		question, answers, correct := brain.NextQuestion()

		questionLabel := widget.NewLabelWithStyle(question, fyne.TextAlignCenter, fyne.TextStyle{})
		questionLabel.Wrapping = fyne.TextWrapWord

		answerGroup := widget.NewRadioGroup(answers, nil)

		progressLabel := widget.NewLabelWithStyle(
			countLabel(brain.QuestionNo, len(brain.Questions)),
			fyne.TextAlignCenter, fyne.TextStyle{},
		)

		nextBtn := widget.NewButton("Next", nil)
		nextBtn.Importance = widget.HighImportance

		nextBtn.OnTapped = func() {
			selected := answerGroup.Selected
			if selected == "" {
				// Require an answer to be selected
				dialog.ShowInformation("No answer selected", "Please select an answer before continuing.", w)
				return
			}

			isCorrect := brain.CheckAnswer(selected, correct)

			if isCorrect {
				dialog.ShowInformation("Correct!", "You are correct!", w)
			} else {
				dialog.ShowError(
					errMsg("Incorrect! The correct answer is: "+correct),
					w,
				)
			}

			if brain.HasMore() {
				showQuestion()
			} else {
				// Quiz finished
				finalMsg := brain.FinalMessage()
				user.Points += brain.Score
				_ = updateUser(user)

				dialog.ShowInformation("Quiz Results", finalMsg, w)
				w.SetContent(makeLoginScreen(w))
			}
		}

		content.Objects = []fyne.CanvasObject{
			progressLabel,
			questionLabel,
			answerGroup,
			nextBtn,
		}
		content.Refresh()
	}

	showQuestion()

	return container.NewVBox(
		widget.NewLabelWithStyle("Quiz", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		content,
	)
}

func countLabel(current, total int) string {
	return "Question " + itoa(current) + " of " + itoa(total)
}

func itoa(i int) string {
	s := ""
	if i == 0 {
		return "0"
	}
	for i > 0 {
		s = string(rune('0'+i%10)) + s
		i /= 10
	}
	return s
}

// errMsg wraps a string as an error for dialog.ShowError.
type errMsg string

func (e errMsg) Error() string { return string(e) }
