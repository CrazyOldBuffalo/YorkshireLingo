package lessons

import (
	"github.com/CrazyOldBuffalo/Yorkshirelingo/v2/internal/api/question"
	"github.com/CrazyOldBuffalo/Yorkshirelingo/v2/internal/api/slang"
	"github.com/go-playground/validator/v10"
)

func New(id int, title string, words *slang.SlangWords, validate *validator.Validate) (*Lesson, error) {
	if validate == nil {
		return nil, &NewLessonError{
			Err: &NilValidatorError{},
		}
	}
	if words == nil || len(words.Words) == 0 {
		return nil, &NewLessonError{
			Err: &NilQuestionsError{},
		}
	}
	wordsbyid := make(map[int]*slang.SlangWord)
	allIDs := make([]int, 0, len(words.Words))
	for _, w := range words.Words {
		wordsbyid[w.ID] = w
		allIDs = append(allIDs, w.ID)
	}
	l := &Lesson{
		ID:    id,
		Title: title,
	}
	if err := validate.Struct(l); err != nil {
		return nil, &NewLessonError{
			Err: err,
		}
	}
	return l, nil
}

func Lesson1Questions(words *slang.SlangWords, allIDs []int) ([]*question.Question, error) {
	var qs []*question.Question
	for i := 0; i < 10 && i < len(words.Words); i++ {
	}
	return qs, nil
}
