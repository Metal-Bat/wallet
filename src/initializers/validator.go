package initializers

import (
	"regexp"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

func InitValidator() {
	if validate, ok := binding.Validator.Engine().(*validator.Validate); ok {

		// mobile validator
		validate.RegisterValidation("mobile", func(fl validator.FieldLevel) bool {
			matched, _ := regexp.MatchString(`^09[0-9]{9}$`, fl.Field().String())
			return matched
		})

		// national code validator
		validate.RegisterValidation("national_code", func(fl validator.FieldLevel) bool {
			matched, _ := regexp.MatchString(`^[0-9]{10}$`, fl.Field().String())
			return matched
		})
	}
}
