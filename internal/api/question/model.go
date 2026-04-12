package question

type Question struct {
	Question  string `json:"question" validate:"required,min=5,max=60"`
	OptionIDs []int  `json:"optionids" validate:"required,min=1,max=5"`
	answerID  int    `validate:"required"`
	answered  bool   `validate:"required"`
}
