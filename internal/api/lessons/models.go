package lessons

import "github.com/CrazyOldBuffalo/Yorkshirelingo/v2/internal/api/question"

type Lesson struct {
	Questions    []*question.Question
	TotalScore   int
	CurrentScore int
}
