package models

import (
	"fmt"
	"time"
)

type Article struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	Content     string    `json:"content"`
	Category    string    `json:"category"`
	Status      string    `json:"status"`
	CreatedDate time.Time `json:"created_date"`
	UpdatedDate time.Time `json:"updated_date"`
}

type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type ValidationErrors []ValidationError

func (v ValidationErrors) Error() string {
	if len(v) == 0 {
		return ""
	}
	return fmt.Sprintf("validation failed: %d errors", len(v))
}

func ValidateArticle(title, content, category, status string) ValidationErrors {
	var errors ValidationErrors

	if len(title) < 20 {
		errors = append(errors, ValidationError{
			Field:   "title",
			Message: "Title is required and must be at least 20 characters",
		})
	}

	if len(content) < 200 {
		errors = append(errors, ValidationError{
			Field:   "content",
			Message: "Content is required and must be at least 200 characters",
		})
	}

	if len(category) < 3 {
		errors = append(errors, ValidationError{
			Field:   "category",
			Message: "Category is required and must be at least 3 characters",
		})
	}

	validStatuses := map[string]bool{"publish": true, "draft": true, "thrash": true}
	if !validStatuses[status] {
		errors = append(errors, ValidationError{
			Field:   "status",
			Message: "Status must be 'publish', 'draft', or 'thrash'",
		})
	}

	return errors
}
