package model

type WebResponse[T any] struct {
	Status  bool    `json:"status"`
	Message string  `json:"message"`
	Errors  *string `json:"errors"`
	Data    *T      `json:"data"`
}