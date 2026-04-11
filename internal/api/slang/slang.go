package slang

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"

	"github.com/go-playground/validator/v10"
)

func NewFromFile(v *validator.Validate) (*SlangWords, error) {
	if v == nil {
		return nil, &NewFromFileError{
			Err: &NilValidatorError{},
		}
	}
	if err := checkFileExists(); err != nil {
		return nil, &NewFromFileError{
			Err: err,
		}
	}
	slangfile, err := os.ReadFile(slangfilepath)
	if err != nil {
		return nil, &NewFromFileError{
			Err: &ReadFileError{
				Path: slangfilepath,
				Err:  err,
			},
		}
	}
	if slangfile == nil {
		return nil, &NewFromFileError{
			Err: &NilWordsError{},
		}
	}
	var words *SlangWords
	if err := json.Unmarshal(slangfile, &words); err != nil {
		return nil, &NewFromFileError{
			Err: &ParseError{
				Path: slangfilepath,
				Err:  err,
			},
		}
	}
	if words == nil {
		return nil, &NewFromFileError{
			Err: &NilWordsError{},
		}
	}
	if err := v.Struct(words); err != nil {
		return nil, &NewFromFileError{
			Err: err,
		}
	}
	return words, nil
}

func checkFileExists() error {
	stat, err := os.Stat(slangfilepath)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return &CheckFileExistsError{
				Err: &SlangFileNotFound{
					Path: slangfilepath,
					Err:  err,
				},
			}
		}
		return &CheckFileExistsError{
			Err: err,
		}
	}
	if stat.IsDir() {
		return &CheckFileExistsError{
			Err: &SlangFileIsDirectory{
				Path: slangfilepath,
			},
		}
	}
	return nil
}
