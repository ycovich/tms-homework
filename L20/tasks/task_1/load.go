package task1

import "errors"

var ErrValue = errors.New("value")
var ErrRequired = errors.New("required")

type OrderStatus int

const (
	StatusPending OrderStatus = iota
	StatusPaid
	StatusCancelled
)

func (s OrderStatus) String() string { return "" }

func Load(getenv func(string) (string, bool), v any) error {
	_, _ = getenv, v
	return nil
}
