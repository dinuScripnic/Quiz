package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
)

// Categories matches the original Python list (index 0 = Any Category, indices 1-24 map to opentdb category 9-32).
var Categories = []string{
	"Any Category",
	"General Knowledge",
	"Entertainment: Books",
	"Entertainment: Film",
	"Entertainment: Music",
	"Entertainment: Musicals & Theatres",
	"Entertainment: Television",
	"Entertainment: Video Games",
	"Entertainment: Board Games",
	"Science & Nature",
	"Science: Computers",
	"Science: Mathematics",
	"Mythology",
	"Sports",
	"Geography",
	"History",
	"Politics",
	"Art",
	"Celebrities",
	"Animals",
	"Vehicles",
	"Entertainment: Comics",
	"Science: Gadgets",
	"Entertainment: Japanese Anime & Manga",
	"Entertainment: Cartoon & Animations",
}

type apiResponse struct {
	Results []apiQuestion `json:"results"`
}

type apiQuestion struct {
	Question         string   `json:"question"`
	CorrectAnswer    string   `json:"correct_answer"`
	IncorrectAnswers []string `json:"incorrect_answers"`
}

// FetchQuestions retrieves trivia questions from opentdb.
// categoryIndex 0 = any; 1-24 map to opentdb categories 9-32.
func FetchQuestions(amount int, difficulty string, categoryIndex int) ([]Question, error) {
	url := fmt.Sprintf(
		"https://opentdb.com/api.php?amount=%d&difficulty=%s&type=multiple&encode=base64",
		amount, difficulty,
	)
	if categoryIndex > 0 {
		url += fmt.Sprintf("&category=%d", categoryIndex+8)
	}

	resp, err := http.Get(url) //nolint:gosec
	if err != nil {
		return nil, fmt.Errorf("fetch questions: %w", err)
	}
	defer resp.Body.Close()

	var data apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	questions := make([]Question, 0, len(data.Results))
	for _, q := range data.Results {
		question, err := decodeB64(q.Question)
		if err != nil {
			return nil, err
		}
		correct, err := decodeB64(q.CorrectAnswer)
		if err != nil {
			return nil, err
		}
		incorrect := make([]string, len(q.IncorrectAnswers))
		for i, a := range q.IncorrectAnswers {
			incorrect[i], err = decodeB64(a)
			if err != nil {
				return nil, err
			}
		}
		questions = append(questions, Question{
			Question:         question,
			CorrectAnswer:    correct,
			IncorrectAnswers: incorrect,
		})
	}
	return questions, nil
}

func decodeB64(s string) (string, error) {
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return "", fmt.Errorf("base64 decode %q: %w", s, err)
	}
	return string(b), nil
}
