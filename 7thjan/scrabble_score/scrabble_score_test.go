package scrabble_score_test

import (
	"testing"

	"example.com/scrabble_score/scrabble_score"
)

type ScrabbleScoreStruct struct {
	name           string
	word           string
	expectedresult int
}

func TestScrabbleScore(t *testing.T) {
	testcases := []ScrabbleScoreStruct{
		{
			name:           "Basic Test",
			word:           "abc",
			expectedresult: 7,
		},
		{
			name:           "All Alphabets",
			word:           "abcdefghijklmnopqrstuvwxyz",
			expectedresult: 87,
		},
	}
	for _, test := range testcases {
		t.Run(test.name, func(t *testing.T) {
			result := scrabble_score.Score(test.word)
			if result != test.expectedresult {
				t.Errorf("Expected Result %d , but got %d", test.expectedresult, result)
			}
		})
	}
}
