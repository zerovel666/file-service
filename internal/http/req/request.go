package req

import (
	"encoding/json"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"net/url"
	"reflect"
	"strconv"
	"strings"
)

func Parse[T any](r *http.Request) (T, error) {
	var result T
	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		return parseQuery[T](r)
	}

	contentType, _, err := mime.ParseMediaType(r.Header.Get("Content-type"))
	if err != nil {
		return result, err
	}

	switch contentType {
	case "application/json":
		return parseApplicationJson[T](r)
	default:
		return result, errors.New("Неизвестный тип тела запроса")
	}
}

func parseApplicationJson[T any](r *http.Request) (T, error) {
	var result T

	t := reflect.TypeOf(&result).Elem()
	if t.Kind() != reflect.Struct && (t.Kind() != reflect.Slice || t.Elem().Kind() != reflect.Struct) {
		return result, errors.New("T должен быть структурой или срезом структур")
	}

	if err := json.NewDecoder(r.Body).Decode(&result); err != nil {
		return result, err
	}

	if err := validateRequired(result, "json"); err != nil {
		return result, err
	}

	return result, nil
}

func parseQuery[T any](r *http.Request) (T, error) {
	var result T
	v := reflect.ValueOf(&result).Elem()
	if v.Kind() != reflect.Struct {
		return result, errors.New("T должен быть структурой")
	}
	query, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		return result, err
	}
	for i := 0; i < v.NumField(); i++ {
		field := v.Type().Field(i)
		name := strings.Split(field.Tag.Get("query"), ",")[0]
		if !field.IsExported() || name == "" || name == "-" {
			continue
		}
		values, exists := query[name]
		if !exists {
			continue
		}
		if len(values) != 1 {
			return result, fmt.Errorf("Параметр %s должен быть указан один раз", name)
		}
		value := v.Field(i)
		switch value.Kind() {
		case reflect.String:
			value.SetString(values[0])
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			var number int64
			number, err = strconv.ParseInt(values[0], 10, value.Type().Bits())
			value.SetInt(number)
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			var number uint64
			number, err = strconv.ParseUint(values[0], 10, value.Type().Bits())
			value.SetUint(number)
		case reflect.Bool:
			var boolean bool
			boolean, err = strconv.ParseBool(values[0])
			value.SetBool(boolean)
		default:
			return result, fmt.Errorf("Параметр %s: тип %s не поддерживается", name, value.Type())
		}
		if err != nil {
			return result, fmt.Errorf("Параметр %s: %w", name, err)
		}
	}
	return result, validateRequired(result, "query")
}

func validateRequired[T any](value T, tagName string) error {
	v := reflect.ValueOf(value)
	if v.Kind() == reflect.Slice {
		for i := 0; i < v.Len(); i++ {
			if err := validateRequired(v.Index(i).Interface(), tagName); err != nil {
				return fmt.Errorf("Элемент [%d]: %w", i, err)
			}
		}
		return nil
	}

	t := v.Type()
	var missing []string

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		name := strings.Split(field.Tag.Get(tagName), ",")[0]
		if !field.IsExported() || name == "-" {
			continue
		}

		for rule := range strings.SplitSeq(field.Tag.Get("validate"), ",") {
			if rule == "required" && v.Field(i).IsZero() {
				if name == "" {
					name = field.Name
				}
				missing = append(missing, name)
				break
			}
		}
	}

	if len(missing) > 0 {
		return fmt.Errorf("Обязательные поля не заполнены: %s", strings.Join(missing, ", "))
	}

	return nil
}
