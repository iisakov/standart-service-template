package model

import "time"

type Response struct {
	Message   string    `json:"message"`
	Status    string    `json:"status"`
	Result    any       `json:"result,omitempty"`
	TimeStamp time.Time `json:"timeStamp"`
}

func NewResponse(message, status string, result any) Response {
	return Response{
		Message:   message,
		Status:    status,
		Result:    result,
		TimeStamp: time.Now(),
	}
}
