package common

type GetUserInput struct {
	ID string
	_  struct{}
}

type GetUserOutput struct {
	Account   string
	Namespace string
	MfaSecret string
	_         struct{}
}
