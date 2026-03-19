package main

import (
	"fmt"
	"math/rand"
	"strings"
)

// QuizBrain manages quiz state: question progression and scoring.
type QuizBrain struct {
	Questions      []Question
	QuestionNo     int
	Score          int
	CorrectAnswers int
}

func newQuizBrain(questions []Question) *QuizBrain {
	return &QuizBrain{Questions: questions}
}

func (q *QuizBrain) HasMore() bool {
	return q.QuestionNo < len(q.Questions)
}

// NextQuestion returns the current question text, shuffled answer options, and the correct answer string.
func (q *QuizBrain) NextQuestion() (question string, answers []string, correct string) {
	current := q.Questions[q.QuestionNo]
	q.QuestionNo++

	answers = make([]string, 0, 4)
	answers = append(answers, current.IncorrectAnswers...)
	answers = append(answers, current.CorrectAnswer)
	rand.Shuffle(len(answers), func(i, j int) { answers[i], answers[j] = answers[j], answers[i] })

	return current.Question, answers, current.CorrectAnswer
}

// CheckAnswer returns true if the answer is correct and updates the score accordingly.
func (q *QuizBrain) CheckAnswer(userAnswer, correct string) bool {
	if strings.EqualFold(userAnswer, correct) {
		q.CorrectAnswers++
		q.Score += 5
		return true
	}
	q.Score -= 3
	return false
}

// FinalMessage returns a summary string for the quiz results dialog.
func (q *QuizBrain) FinalMessage() string {
	pct := float64(q.CorrectAnswers) / float64(q.QuestionNo) * 100
	return fmt.Sprintf(
		"You answered %d out of %d questions correctly.\nYour score is %.0f%%.",
		q.CorrectAnswers, q.QuestionNo, pct,
	)
}
