package api

type ApplicationError struct {
	HttpStatus int    `json:"httpStatus"`
	Type       string `json:"type"`
	Detail     string `json:"detail"`
}

type ClientError struct {
	Message string
}

func (e *ClientError) Error() string {
	return e.Message
}

type ServerError struct {
	Message string
}

func (e *ServerError) Error() string {
	return e.Message
}
