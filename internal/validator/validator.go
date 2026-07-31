package validator

import (
	"sync"

	"github.com/go-playground/validator/v10"
)

var (
	validate *validator.Validate
	once     sync.Once
)

func Validate(v any) error {
	return Instance().Struct(v)
}

func Instance() *validator.Validate {
	once.Do(func() {
		validate = validator.New()
	})
	return validate
}
