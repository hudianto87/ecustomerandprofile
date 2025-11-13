package infrastructureutilities

import (
	corerepository "E-CustomerAndProfile-Service/core/repository"
	"reflect"
	"slices"
	"strings"

	"github.com/bytesaddict/dancok"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

func Filter[T any](data []T, param corerepository.QueryInfo) ([]T, error) {
	var result []T
	result = data

	if param.Search != "" {
		objects, err := Search(data, param.Search)
		if err != nil {
			return nil, err
		}

		result = objects
	}

	var newList []T
	if len(param.SelectParameter.FilterDescriptors) > 0 {
		for _, filter := range param.SelectParameter.FilterDescriptors {
			fieldName := snakeToPascal(filter.FieldName)
			value := filter.Value
			for _, item := range result {
				itemValue := reflect.ValueOf(item)
				field := itemValue.FieldByName(fieldName)

				if !field.IsValid() {
					continue
				}

				switch filter.Operator {
				case dancok.IsEqual:
					if field.Interface() == value {
						newList = append(newList, item)
					}

				case dancok.IsNotEqual:
					if field.Interface() != value {
						newList = append(newList, item)
					}

				case dancok.IsLessThan:
					if compareNumeric(field, value) < 0 {
						newList = append(newList, item)
					}

				case dancok.IsLessThanOrEqual:
					if compareNumeric(field, value) <= 0 {
						newList = append(newList, item)
					}

				case dancok.IsMoreThan:
					if compareNumeric(field, value) > 0 {
						newList = append(newList, item)
					}

				case dancok.IsMoreThanOrEqual:
					if compareNumeric(field, value) >= 0 {
						newList = append(newList, item)
					}

				case dancok.IsContain:
					if field.Kind() == reflect.String {
						fieldValue := strings.ToLower(field.String())
						searchValue := strings.ToLower(value.(string))

						if strings.Contains(fieldValue, searchValue) {
							newList = append(newList, item)
						}
					}

				case dancok.IsBeginWith:
					if field.Kind() == reflect.String && strings.HasPrefix(field.String(), value.(string)) {
						newList = append(newList, item)
					}

				case dancok.IsEndWith:
					if field.Kind() == reflect.String && strings.HasSuffix(field.String(), value.(string)) {
						newList = append(newList, item)
					}

				case dancok.IsBetween:
					rangeVals := value.([]interface{})
					if len(rangeVals) == 2 && compareNumeric(field, rangeVals[0]) >= 0 && compareNumeric(field, rangeVals[1]) <= 0 {
						newList = append(newList, item)
					}

				case dancok.IsIn:
					if field.Kind() == reflect.String && slices.Contains(value.([]string), field.String()) {
						newList = append(newList, item)
					}

				case dancok.IsNotIn:
					if field.Kind() == reflect.String && !slices.Contains(value.([]string), field.String()) {
						newList = append(newList, item)
					}
				}
			}
		}

		result = newList
	}

	return result, nil
}

func Search[T any](objects []T, query string) ([]T, error) {
	query = strings.ToLower(query)

	var result []T
	for _, obj := range objects {
		val := reflect.ValueOf(obj)
		if val.Kind() == reflect.Ptr {
			val = val.Elem()
		}
		if val.Kind() != reflect.Struct {
			continue
		}

		match := false
		for i := 0; i < val.NumField(); i++ {
			field := val.Field(i)
			if field.Kind() == reflect.String {
				if strings.Contains(strings.ToLower(field.String()), query) {
					match = true
					break
				}
			}
		}

		if match {
			result = append(result, obj)
		}
	}

	return result, nil
}

func snakeToPascal(fieldName string) string {
	if fieldName == "" {
		return ""
	}

	fieldName = strings.Trim(fieldName, "_")
	words := strings.Split(fieldName, "_")

	titleCaser := cases.Title(language.English)

	for i, word := range words {
		// Handle special cases like "id" -> "ID"
		if strings.ToLower(word) == "id" {
			words[i] = "ID"
		} else {
			words[i] = titleCaser.String(word)
		}
	}

	return strings.Join(words, "")
}

func compareNumeric(field reflect.Value, value interface{}) int {
	fieldValue := reflect.ValueOf(field.Interface()).Convert(reflect.TypeOf(float64(0))).Float()
	compValue := reflect.ValueOf(value).Convert(reflect.TypeOf(float64(0))).Float()

	switch {
	case fieldValue < compValue:
		return -1
	case fieldValue > compValue:
		return 1
	default:
		return 0
	}
}
