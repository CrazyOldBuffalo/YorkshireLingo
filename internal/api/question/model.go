package question

import "github.com/CrazyOldBuffalo/Yorkshirelingo/v2/internal/api/slang"

type Question struct {
	Question string
	Options  []*slang.SlangWord
	Answer   slang.SlangWord
}
