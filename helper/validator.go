package helper

import (
	"fmt"
	"reflect"
	"strings"

	playvalidator "github.com/go-playground/validator/v10"
)

var requestValidator = playvalidator.New()

func init() {
	requestValidator.RegisterTagNameFunc(func(f reflect.StructField) string {
		name := strings.Split(f.Tag.Get("json"), ",")[0]
		if name == "-" || name == "" {
			return f.Name
		}
		return name
	})
	_ = requestValidator.RegisterValidation("roomcode", func(fl playvalidator.FieldLevel) bool {
		value := fl.Field().String()
		if len(value) < 2 || len(value) > 20 {
			return false
		}
		for _, r := range value {
			if !(r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-') {
				return false
			}
		}
		return true
	})
}

func ValidateStruct(value any) map[string]string {
	err := requestValidator.Struct(value)
	if err == nil {
		return nil
	}
	result := map[string]string{}
	if validationErrors, ok := err.(playvalidator.ValidationErrors); ok {
		for _, fieldErr := range validationErrors {
			label := fieldErr.Field()
			switch fieldErr.Tag() {
			case "required":
				result[label] = fmt.Sprintf("%s wajib diisi", label)
			case "email":
				result[label] = fmt.Sprintf("%s harus berupa alamat email yang valid", label)
			case "min":
				result[label] = fmt.Sprintf("%s minimal %s karakter/nilai", label, fieldErr.Param())
			case "max":
				result[label] = fmt.Sprintf("%s maksimal %s karakter/nilai", label, fieldErr.Param())
			case "gte":
				result[label] = fmt.Sprintf("%s minimal %s", label, fieldErr.Param())
			case "lte":
				result[label] = fmt.Sprintf("%s maksimal %s", label, fieldErr.Param())
			case "roomcode":
				result[label] = "kode kamar hanya boleh berisi huruf kapital, angka, dan tanda hubung (2-20 karakter)"
			default:
				result[label] = fmt.Sprintf("%s tidak valid", label)
			}
		}
	}
	return result
}

// Validate omits zero-valued fields so PATCH can validate only supplied values.
func Validate(value any) map[string]string { return ValidateStruct(value) }