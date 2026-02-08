package errors

import "errors"

var (
	ErrInternalServer = errors.New("Internal server error")
	ErrBadRequest = errors.New("Incorrect request")
	ErrSuccess = errors.New("Successful")
	ErrAccessDenied = errors.New("Access denied")
	ErrEmailAlreadyExists = errors.New("This email already exists")
	ErrUserNotFound = errors.New("User not found")
	ErrUserAlreadyDeleted = errors.New("User already deleted")
)

var StatusCodes map[string]int = map[string]int{
	ErrInternalServer.Error(): 500,
	ErrBadRequest.Error(): 400,
	ErrSuccess.Error(): 200,
	ErrAccessDenied.Error(): 403,
	ErrEmailAlreadyExists.Error(): 409,
	ErrUserNotFound.Error(): 404,
	ErrUserAlreadyDeleted.Error(): 409,

}