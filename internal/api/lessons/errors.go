package lessons

import "fmt"

type NewLessonError struct {
	Err error
}

type NilLessonError struct {
}

type NilValidatorError struct {
}

type NilQuestionsError struct {
}

type NilQuestionError struct {
}

func (e *NewLessonError) Error() string {
	return fmt.Sprintf("Failed to Create New Lesson, Error: %s", e.Err)
}

func (e *NilLessonError) Error() string {
	return "Lesson is Nil"
}

func (e *NilValidatorError) Error() string {
	return "Validation is Nil"
}

func (e *NilQuestionsError) Error() string {
	return "Questions are Nil"
}

func (e *NilQuestionError) Error() string {
	return "Question is Nil"
}
