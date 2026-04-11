package slang

const slangfilepath string = "data/slang.json"

type SlangWords struct {
	Words []*SlangWord `json:"slangwords"`
}

type SlangWord struct {
	ID         int    `json:"id" sql:"id" validate:"required"`
	Word       string `json:"word" sql:"word" validate:"required"`
	Definition string `json:"definition" sql:"definition" validate:"required"`
	Example    string `json:"example" sql:"example" validate:"required"`
}
