package logger

import (
	"reflect"
	"regexp"
	"strings"
)

type MaskConfig struct {
	SensitiveFields []string
	MaskChar        string
	MaskLength      int
	PatternMasks    []PatternMask
}

type PatternMask struct {
	Pattern     *regexp.Regexp
	Replacement string
}

var DefaultMaskConfig = &MaskConfig{
	SensitiveFields: []string{
		"password", "pwd", "secret", "token", "authorization",
		"auth", "credential", "email", "phone", "ssn", "credit_card",
		"card_number", "cvv", "pin", "api_key", "access_token",
		"refresh_token", "private_key", "certificate",
	},
	MaskChar:   "*",
	MaskLength: 8,
	PatternMasks: []PatternMask{
		{
			Pattern:     regexp.MustCompile(`\b\d{4}[-\s]?\d{4}[-\s]?\d{4}[-\s]?\d{4}\b`),
			Replacement: "****-****-****-****",
		},
		{
			Pattern:     regexp.MustCompile(`\b[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Z|a-z]{2,}\b`),
			Replacement: "***@***.***",
		},
		{
			Pattern:     regexp.MustCompile(`\b\d{3}-?\d{2}-?\d{4}\b`),
			Replacement: "***-**-****",
		},
	},
}

// MaskSensitiveData masks sensitive information using the provided config
func MaskSensitiveData(data interface{}, config *MaskConfig) interface{} {
	if config == nil {
		config = DefaultMaskConfig
	}

	return maskValue(data, config)
}

func maskValue(value interface{}, config *MaskConfig) interface{} {
	if value == nil {
		return nil
	}

	v := reflect.ValueOf(value)
	t := reflect.TypeOf(value)

	switch v.Kind() {
	case reflect.String:
		str := v.String()
		return maskString(str, config)

	case reflect.Map:
		if t.Key().Kind() != reflect.String {
			return value
		}

		result := make(map[string]interface{})
		for _, key := range v.MapKeys() {
			keyStr := key.String()
			val := v.MapIndex(key).Interface()

			if isSensitiveField(keyStr, config.SensitiveFields) {
				result[keyStr] = strings.Repeat(config.MaskChar, config.MaskLength)
			} else {
				result[keyStr] = maskValue(val, config)
			}
		}
		return result

	case reflect.Struct:
		result := make(map[string]interface{})
		for i := 0; i < v.NumField(); i++ {
			field := t.Field(i)
			fieldValue := v.Field(i)

			if !fieldValue.CanInterface() {
				continue
			}

			fieldName := getFieldName(field)
			if isSensitiveField(fieldName, config.SensitiveFields) {
				result[fieldName] = strings.Repeat(config.MaskChar, config.MaskLength)
			} else {
				result[fieldName] = maskValue(fieldValue.Interface(), config)
			}
		}
		return result

	case reflect.Slice, reflect.Array:
		var result []interface{}
		for i := 0; i < v.Len(); i++ {
			result = append(result, maskValue(v.Index(i).Interface(), config))
		}
		return result

	case reflect.Ptr:
		if v.IsNil() {
			return nil
		}
		return maskValue(v.Elem().Interface(), config)

	default:
		return value
	}
}

func maskString(str string, config *MaskConfig) string {
	for _, patternMask := range config.PatternMasks {
		str = patternMask.Pattern.ReplaceAllString(str, patternMask.Replacement)
	}
	return str
}

func isSensitiveField(fieldName string, sensitiveFields []string) bool {
	fieldLower := strings.ToLower(fieldName)
	for _, sensitive := range sensitiveFields {
		sensitiveLower := strings.ToLower(sensitive)
		// Exact match or field contains the sensitive word with underscore boundary
		if fieldLower == sensitiveLower || 
		   strings.HasSuffix(fieldLower, "_"+sensitiveLower) ||
		   strings.HasPrefix(fieldLower, sensitiveLower+"_") ||
		   strings.Contains(fieldLower, "_"+sensitiveLower+"_") {
			return true
		}
	}
	return false
}

func getFieldName(field reflect.StructField) string {
	jsonTag := field.Tag.Get("json")
	if jsonTag != "" && jsonTag != "-" {
		parts := strings.Split(jsonTag, ",")
		if parts[0] != "" {
			return parts[0]
		}
	}
	return strings.ToLower(field.Name)
}
