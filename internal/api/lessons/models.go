package lessons

import "github.com/CrazyOldBuffalo/Yorkshirelingo/v2/internal/api/question"

type Lesson struct {
	ID        int                  `json:"id" validate:"required,min=1"`
	Title     string               `json:"title" validate:"required,min=2,max=40"`
	Questions []*question.Question `json:"questions" validate:"required,min=1,max=10"`
	Complete  bool                 `json:"complete" validate:"requried"`
}
