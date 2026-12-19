package logger

import "errors"

var (
	ERROR_PATH_NOT_A_DIRECTORY = errors.New("logger write file path not a directory")
)
