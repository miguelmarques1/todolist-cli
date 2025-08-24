package errors

import "errors"

var (
	ErrTaskNotFound  = errors.New("task not found")
	ErrInvalidTask   = errors.New("invalid task")
	ErrTaskDuplicate = errors.New("task already exists")

	ErrStoreReadFail  = errors.New("failed to read from store")
	ErrStoreWriteFail = errors.New("failed to write to store")
)
