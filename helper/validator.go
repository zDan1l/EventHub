package helper

import (
	"errors"
	"reflect"
	"strconv"
	"strings"
	"unicode"

	"github.com/go-playground/validator/v10"
)

var validate = newValidator()

func newValidator() *validator.Validate {
	v := validator.New()

	v.RegisterTagNameFunc(func(field reflect.StructField) string {
		name := strings.SplitN(field.Tag.Get("json"), ",", 2)[0]
		if name == "" || name == "-" {
			return field.Name
		}
		return name
	})

	_ = v.RegisterValidation("nospace", func(fl validator.FieldLevel) bool {
		return !strings.ContainsAny(fl.Field().String(), " \t\n\r")
	})
	_ = v.RegisterValidation("username", func(fl validator.FieldLevel) bool {
		for _, r := range fl.Field().String() {
			if !unicode.IsLetter(r) && !unicode.IsDigit(r) &&
				r != '.' && r != '_' {
				return false
			}
		}
		return true
	})
	_ = v.RegisterValidation("strongpassword", func(fl validator.FieldLevel) bool {
		return passwordStrength(fl.Field().String()) == ""
	})
	return v
}

func ValidateStruct(s any) map[string]string {
	err := validate.Struct(s)
	if err == nil {
		return nil
	}
	var invalid *validator.InvalidValidationError
	if errors.As(err, &invalid) {
		return map[string]string{"_": "objek yang divalidasi tidak sah"}
	}
	var fieldErrors validator.ValidationErrors
	if !errors.As(err, &fieldErrors) {
		return map[string]string{"_": "validasi gagal"}
	}
	result := make(map[string]string, len(fieldErrors))
	for _, fe := range fieldErrors {
		if _, exists := result[fe.Field()]; !exists {
			result[fe.Field()] = messageFor(fe)
		}
	}
	return result
}

func messageFor(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "must be filled"
	case "email":
		return "invalid email format"
	case "min":
		switch fe.Kind() {
		case reflect.String:
			return "minimum " + fe.Param() + " characters"
		case reflect.Slice, reflect.Array, reflect.Map:
			return "minimum " + fe.Param() + " items"
		}
		return "minimum value " + fe.Param()
	case "max":
		switch fe.Kind() {
		case reflect.String:
			return "maximum " + fe.Param() + " characters"
		case reflect.Slice, reflect.Array, reflect.Map:
			return "maximum " + fe.Param() + " items"
		}
		return "maximum value " + fe.Param()
	case "alphanum":
		return "only letters and numbers allowed"
	case "nospace":
		return "can't contain space"
	case "username":
		return "only letters, numbers, underscore ang dot allowed"
	case "strongpassword":
		if value, ok := fe.Value().(string); ok {
			return passwordStrength(value)
		}
		return "password isn't strong enough"
	case "oneof":
		return "must be one of: " +
			strings.ReplaceAll(fe.Param(), " ", ", ")
	default:
		return "password isn't valid " + fe.Tag()
	}
}

const minPasswordLength = 8

func passwordStrength(password string) string {
	if len(password) < minPasswordLength {
		return strconv.Itoa(minPasswordLength) + "characters minimum"
	}
	var hasLetter, hasDigit bool
	for _, r := range password {
		switch {
		case unicode.IsLetter(r):
			hasLetter = true
		case unicode.IsDigit(r):
			hasDigit = true
		}
	}
	if !hasLetter || !hasDigit {
		return "must contain letters and digits"
	}
	weak := map[string]bool{
		"password1": true, "12345678": true, "qwerty123": true,
		"admin123": true, "password123": true,
	}
	if weak[strings.ToLower(password)] {
		return "password to weak"
	}

	return ""
}
