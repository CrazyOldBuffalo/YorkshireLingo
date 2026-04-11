package slang

import "fmt"

type NewFromFileError struct {
	Err error
}

type ReadFileError struct {
	Path string
	Err  error
}

type ParseError struct {
	Path string
	Err  error
}

type CheckFileExistsError struct {
	Err error
}

type SlangFileIsDirectory struct {
	Path string
}

type SlangFileNotFound struct {
	Path string
	Err  error
}

type NilWordsError struct {
}

type NilValidatorError struct {
}

func (e *NewFromFileError) Error() string {
	return fmt.Sprintf("Failed to Load Slang Words from Local File, Error: %s", e.Err)
}

func (e *ReadFileError) Error() string {
	return fmt.Sprintf("Failed to Read from Local Slang File: %s, Error: %s", e.Path, e.Err)
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("Failed to Parse Slang Words from Local File: %s, Error: %s", e.Path, e.Err)
}

func (e *CheckFileExistsError) Error() string {
	return fmt.Sprintf("Failed to Check Slang File Exists Error: %s", e.Err)
}

func (e *SlangFileIsDirectory) Error() string {
	return fmt.Sprintf("Slang File: %s is a Directory", e.Path)
}

func (e *SlangFileNotFound) Error() string {
	return fmt.Sprintf("Slang File Not Found at Path: %s, Error: %s", e.Path, e.Err)
}

func (e *NilWordsError) Error() string {
	return "No Words Parsed from Local Slang File"
}

func (e *NilValidatorError) Error() string {
	return "Validator is Nil"
}
