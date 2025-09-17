package validator

import (
	"fmt"
	mdlFeatureOne "go_template_v3/pkg/services/featureOne/model"
)

func ValidateBookInput(book mdlFeatureOne.Book) error {
	if book.Title == "" {
		return fmt.Errorf("title is required")
	}
	if len(book.Title) > 20 {
		return fmt.Errorf("title must not exceed 20 characters")
	}
	if book.Author == "" {
		return fmt.Errorf("author is required")
	}
	if len(book.Author) > 20 {
		return fmt.Errorf("author must not exceed 100 characters")
	}
	if book.Genre == "" {
		return fmt.Errorf("genre is required")
	}
	if len(book.Genre) > 20 {
		return fmt.Errorf("genre must not exceed 50 characters")
	}
	if book.Status == "" {
		return fmt.Errorf("status is required")
	}

	allowedStatus := map[string]bool{
		"reading":   true,
		"completed": true,
		"wishlist":  true,
	}
	if !allowedStatus[book.Status] {
		return fmt.Errorf("status must be one of: reading, completed, wishlist")
	}

	return nil
}
