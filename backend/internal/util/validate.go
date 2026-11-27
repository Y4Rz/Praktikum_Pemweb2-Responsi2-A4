package util

import (
	"fmt"

	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

func Validate(s any) map[string]string {
	if err := validate.Struct(s); err == nil {
		return nil
	} else {
		out := map[string]string{}
		for _, e := range err.(validator.ValidationErrors) {
			out[e.Field()] = fmt.Sprintf("validasi gagal pada '%s' (%s)", e.Field(), e.Tag())
		}
		return out
	}
}
