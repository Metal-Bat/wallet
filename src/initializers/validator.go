package initializers

import (
	"log"
	"regexp"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

func InitValidator() {
	if validate, ok := binding.Validator.Engine().(*validator.Validate); ok {

		// mobile validator
		if err := validate.RegisterValidation("mobile", func(fl validator.FieldLevel) bool {
			matched, _ := regexp.MatchString(`^09[0-9]{9}$`, fl.Field().String())
			return matched
		}); err != nil {
			log.Fatalf("failed to register 'mobile' validator: %v", err)
		}

		// national code validator
		if err := validate.RegisterValidation("national_code", func(fl validator.FieldLevel) bool {
			matched, _ := regexp.MatchString(`^[0-9]{10}$`, fl.Field().String())
			return matched
		}); err != nil {
			log.Fatalf("failed to register 'mobile' validator: %v", err)
		}
	}
}
