package service

import (
	"errors"
	"strings"
	"testing"
)


func TestValidateUrl(t *testing.T) {
	// Valid URLs apart from their length, so only the length check can reject them
	base := "https://example.com/"
	longestURL := base + strings.Repeat("a", maxURLLength-len(base))
	tooLongURL := longestURL + "a"

	tests := []struct{
		name	string
		input	string
		want 	string
		wantErr	bool
	} {
		{"valid https", "https://example.com", "https://example.com", false},
		{"no scheme", "example.com", "", true},
		{"ftp", "ftp://example.com", "", true},
		{"no host", "https://", "", true},
		{"unparseable", "https://exa mple.com", "", true},
		{"empty", "", "", true},
		{"only spaces", "   ", "", true},
		{"valid http", "http://example.com", "http://example.com", false},
		{"path and query", "https://example.com/a?b=c", "https://example.com/a?b=c", false},
		{"spaces around valid URL", "  https://example.com  ", "https://example.com", false},
		{"longest allowed", longestURL, longestURL, false},
		{"too long", tooLongURL, "", true},
	}

	s := &urlService{}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T){
			got, err := s.validateURL(tt.input)

			if (tt.wantErr) {
				if !errors.Is(err, ErrInvalidURL) {
					t.Fatalf("expected ErrInvalidUrl, got %v", err)
				}

				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
