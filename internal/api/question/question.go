package question

import (
	"slices"

	"github.com/go-playground/validator/v10"
)

func New(question string, optionid []int, answerid int, validate *validator.Validate) (*Question, error) {
	if validate == nil {
		return nil, &NewQuestionError{
			Err: &NilValidatorError{},
		}
	}
	q := &Question{
		Question:  question,
		OptionIDs: optionid,
		answerID:  answerid,
		answered:  false,
	}
	if err := validate.Struct(q); err != nil {
		return nil, &NewQuestionError{
			Err: err,
		}
	}
	return q, nil
}

func (q *Question) CheckAnswer(chosenid int) (bool, error) {
	if q == nil {
		return false, &CheckAnswerError{
			Err: &NilQuestionError{},
		}
	}
	if !slices.Contains(q.OptionIDs, chosenid) {
		return false, &CheckAnswerError{
			Err: &InvalidOptionError{
				OptionID: chosenid,
			},
		}
	}
	if chosenid == q.answerID {
		return true, nil
	}
	return false, nil
}

func (q *Question) SetAnswered(answered bool) error {
	if q == nil {
		return &SetAnsweredError{
			Err: &NilQuestionError{},
		}
	}
	q.answered = answered
	return nil
}
