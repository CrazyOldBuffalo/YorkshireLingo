package question

import "fmt"

type NewQuestionError struct {
	Err error
}

type CheckAnswerError struct {
	Err error
}

type SetAnsweredError struct {
	Err error
}

type InvalidOptionError struct {
	OptionID int
}

type NilValidatorError struct {
}

type NilQuestionError struct {
}

func (e *NewQuestionError) Error() string {
	return fmt.Sprintf("Failed to Create New Question, Error: %s", e.Err)
}

func (e *CheckAnswerError) Error() string {
	return fmt.Sprintf("Failed to Check the Answer for Question, Error: %s", e.Err)
}

func (e *SetAnsweredError) Error() string {
	return fmt.Sprintf("Failed to Set if the Question was Answered, Error: %s", e.Err)
}

func (e *InvalidOptionError) Error() string {
	return fmt.Sprintf("Chosen Option: %d, is not a valid ID for this Question", e.OptionID)
}

func (e *NilValidatorError) Error() string {
	return "Validation is Nil"
}

func (e *NilQuestionError) Error() string {
	return "Question is Nil"
}
