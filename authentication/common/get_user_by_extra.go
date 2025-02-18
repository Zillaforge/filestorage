package common

type GetUserByExtraInput struct {
	Key   string
	Value string
	_     struct{}
}

type GetUserByExtraOutput struct {
	UserID    string
	Account   string
	Namespace string
	_         struct{}
}
