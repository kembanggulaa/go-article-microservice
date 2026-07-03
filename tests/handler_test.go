package tests

import (
	"testing"

	"go-article-microservice/internal/models"
)

func TestValidation(t *testing.T) {
	tests := []struct {
		name     string
		title    string
		content  string
		category string
		status   string
		wantErr  bool
		field    string
	}{
		{
			name:     "valid article",
			title:    "This is a valid article title with more than 20 characters",
			content:  "This is a valid article content that is definitely longer than 200 characters. It needs to be very long to pass the validation check for the content field in our article model. Lorem ipsum dolor sit amet, consectetur adipiscing elit. Sed do eiusmod tempor incididunt ut labore et dolore magna aliqua.",
			category: "Tech",
			status:   "publish",
			wantErr:  false,
		},
		{
			name:     "short title",
			title:    "Short",
			content:  "This is a valid article content that is definitely longer than 200 characters. It needs to be very long to pass the validation check for the content field in our article model. Lorem ipsum dolor sit amet, consectetur adipiscing elit. Sed do eiusmod tempor incididunt ut labore et dolore magna aliqua.",
			category: "Tech",
			status:   "publish",
			wantErr:  true,
			field:    "title",
		},
		{
			name:     "short content",
			title:    "This is a valid article title with more than 20 characters",
			content:  "Short content",
			category: "Tech",
			status:   "publish",
			wantErr:  true,
			field:    "content",
		},
		{
			name:     "short category",
			title:    "This is a valid article title with more than 20 characters",
			content:  "This is a valid article content that is definitely longer than 200 characters. It needs to be very long to pass the validation check for the content field in our article model. Lorem ipsum dolor sit amet, consectetur adipiscing elit. Sed do eiusmod tempor incididunt ut labore et dolore magna aliqua.",
			category: "Te",
			status:   "publish",
			wantErr:  true,
			field:    "category",
		},
		{
			name:     "invalid status",
			title:    "This is a valid article title with more than 20 characters",
			content:  "This is a valid article content that is definitely longer than 200 characters. It needs to be very long to pass the validation check for the content field in our article model. Lorem ipsum dolor sit amet, consectetur adipiscing elit. Sed do eiusmod tempor incididunt ut labore et dolore magna aliqua.",
			category: "Tech",
			status:   "invalid",
			wantErr:  true,
			field:    "status",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errors := models.ValidateArticle(tt.title, tt.content, tt.category, tt.status)
			if tt.wantErr {
				if len(errors) == 0 {
					t.Errorf("expected validation error for field %s, got none", tt.field)
					return
				}
				found := false
				for _, e := range errors {
					if e.Field == tt.field {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("expected error for field %s, got errors for other fields", tt.field)
				}
			} else {
				if len(errors) > 0 {
					t.Errorf("expected no errors, got %v", errors)
				}
			}
		})
	}
}
