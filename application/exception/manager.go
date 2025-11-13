package applicationexception

import (
	"errors"
	"fmt"
	"strings"
	"unicode"

	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5/pgconn"
)

func TranslateMessage(err error) string {
	if err.Error() == "mongo: no documents in result" { // mongo
		return "No data found"
	} else if err.Error() == "record not found" { // gorm
		return "No data found"
	}

	// Handle PostgreSQL error
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			// Unique constraint violation
			return fmt.Sprintf("Duplicate key error: a record with the same %s already exists", pgErr.Detail)
		case "23503":
			// Foreign key violation
			return fmt.Sprintf("Foreign key constraint error: related record not found or linked to %s", pgErr.ConstraintName)
		case "23502":
			// Not null violation
			return fmt.Sprintf("Not null constraint error: field %s cannot be null", pgErr.ColumnName)
		case "23514":
			// Check constraint violation
			return fmt.Sprintf("Check constraint error: %s", pgErr.ConstraintName)
		case "23504":
			// Exclusion constraint violation
			return fmt.Sprintf("Exclusion constraint error: conflict with existing data due to %s", pgErr.ConstraintName)
		default:
			// Other PostgreSQL errors can be handled generally
			return fmt.Sprintf("Database error: %s", pgErr.Message)
		}
	}

	if validationErrs, ok := err.(validator.ValidationErrors); ok {
		var errorMessages []string
		for _, e := range validationErrs {
			fieldName := snakeCase(e.Field())
			tag := e.Tag()

			switch tag {
			case "required":
				errorMessages = append(errorMessages, fmt.Sprintf("%s is required", fieldName))
			case "max":
				errorMessages = append(errorMessages, fmt.Sprintf("%s is too long", fieldName))
			case "min":
				errorMessages = append(errorMessages, fmt.Sprintf("%s is too short", fieldName))
			default:
				errorMessages = append(errorMessages, fmt.Sprintf("%s failed validation on the '%s' tag", fieldName, tag))
			}
		}

		return strings.Join(errorMessages, ",")
	}

	return err.Error()
}

func ConvertError(source string, err error) error {
	return errors.New(source + " " + TranslateMessage(err))
}

func snakeCase(input string) string {
	var result []rune
	for i, r := range input {
		if unicode.IsUpper(r) {
			// Add an underscore before the uppercase letter if it's not the first character
			if i > 0 {
				result = append(result, '_')
			}
			result = append(result, unicode.ToLower(r))
		} else {
			result = append(result, r)
		}
	}
	return string(result)
}
