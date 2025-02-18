package common

type GetUserIDInput struct {
	Account string
	_       struct{}
}

type GetUserIDOutput struct {
	ID string
	_  struct{}
}
