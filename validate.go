package web

import (
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"strconv"
	"strings"
)

// ValidationError — одна ошибка по полю.
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ValidationErrors — список ошибок валидации (удобно отдавать в JSON).
type ValidationErrors []ValidationError

func (v ValidationErrors) Error() string {
	var b strings.Builder
	for i, e := range v {
		if i > 0 {
			b.WriteString("; ")
		}
		b.WriteString(e.Field)
		b.WriteString(": ")
		b.WriteString(e.Message)
	}
	return b.String()
}

// BindJSON декодирует body в v и провалидирует по тегу `web`.
// Теги: required, min=N, max=N (для чисел и длины строк), minlen=N, maxlen=N.
func BindJSON(r *http.Request, v any) error {
	if r.Body == nil {
		return errors.New("request body is empty")
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return err
	}
	return ValidateStruct(v)
}

// ValidateStruct проверяет структуру по тегам `web`.
func ValidateStruct(v any) error {
	val := reflect.ValueOf(v)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}
	if val.Kind() != reflect.Struct {
		return nil
	}
	var errs ValidationErrors
	typ := val.Type()
	for i := 0; i < val.NumField(); i++ {
		field := typ.Field(i)
		tag := field.Tag.Get("web")
		if tag == "" {
			continue
		}
		rules := strings.Split(tag, ",")
		fval := val.Field(i)
		name := field.Name
		if j := field.Tag.Get("json"); j != "" {
			name = strings.Split(j, ",")[0]
		}
		for _, rule := range rules {
			rule = strings.TrimSpace(rule)
			if msg := checkRule(fval, rule); msg != "" {
				errs = append(errs, ValidationError{Field: name, Message: msg})
				break
			}
		}
	}
	if len(errs) > 0 {
		return errs
	}
	return nil
}

func checkRule(fval reflect.Value, rule string) string {
	switch {
	case rule == "required":
		if isEmpty(fval) {
			return "is required"
		}
	case strings.HasPrefix(rule, "min="):
		n, _ := strconv.Atoi(strings.TrimPrefix(rule, "min="))
		if num, ok := toInt64(fval); ok && num < int64(n) {
			return "min value is " + strconv.Itoa(n)
		}
		if l := strLen(fval); l >= 0 && l < n {
			return "min length is " + strconv.Itoa(n)
		}
	case strings.HasPrefix(rule, "max="):
		n, _ := strconv.Atoi(strings.TrimPrefix(rule, "max="))
		if num, ok := toInt64(fval); ok && num > int64(n) {
			return "max value is " + strconv.Itoa(n)
		}
		if l := strLen(fval); l > n {
			return "max length is " + strconv.Itoa(n)
		}
	case strings.HasPrefix(rule, "minlen="):
		n, _ := strconv.Atoi(strings.TrimPrefix(rule, "minlen="))
		if l := strLen(fval); l >= 0 && l < n {
			return "min length is " + strconv.Itoa(n)
		}
	case strings.HasPrefix(rule, "maxlen="):
		n, _ := strconv.Atoi(strings.TrimPrefix(rule, "maxlen="))
		if l := strLen(fval); l > n {
			return "max length is " + strconv.Itoa(n)
		}
	}
	return ""
}

func isEmpty(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.String:
		return v.Len() == 0
	case reflect.Slice, reflect.Map:
		return v.Len() == 0
	case reflect.Ptr, reflect.Interface:
		return v.IsNil()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int() == 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return v.Uint() == 0
	case reflect.Float32, reflect.Float64:
		return v.Float() == 0
	case reflect.Bool:
		return !v.Bool()
	}
	return false
}

func toInt64(v reflect.Value) (int64, bool) {
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int(), true
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return int64(v.Uint()), true
	}
	return 0, false
}

func strLen(v reflect.Value) int {
	if v.Kind() == reflect.String {
		return v.Len()
	}
	return -1
}
