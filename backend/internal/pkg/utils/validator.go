package utils

import (
	"fmt"
	"net/mail"
	"regexp"
	"strings"
	"unicode"
)

// ValidationError represents a validation error with field information
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

// ValidationErrors is a collection of validation errors
type ValidationErrors []ValidationError

func (v ValidationErrors) Error() string {
	var msgs []string
	for _, e := range v {
		msgs = append(msgs, e.Error())
	}
	return strings.Join(msgs, "; ")
}

func (v ValidationErrors) HasErrors() bool {
	return len(v) > 0
}

// Validator provides validation utilities
type Validator struct {
	errors ValidationErrors
}

// NewValidator creates a new validator
func NewValidator() *Validator {
	return &Validator{
		errors: make(ValidationErrors, 0),
	}
}

// AddError adds a validation error
func (v *Validator) AddError(field, message string) {
	v.errors = append(v.errors, ValidationError{Field: field, Message: message})
}

// HasErrors returns true if there are validation errors
func (v *Validator) HasErrors() bool {
	return len(v.errors) > 0
}

// Errors returns all validation errors
func (v *Validator) Errors() ValidationErrors {
	return v.errors
}

// ValidateEmail validates an email address
func ValidateEmail(email string) error {
	if email == "" {
		return fmt.Errorf("email is required")
	}

	_, err := mail.ParseAddress(email)
	if err != nil {
		return fmt.Errorf("invalid email format")
	}

	return nil
}

// ValidatePassword validates a password
// Requirements: minimum 8 characters, 1 uppercase, 1 lowercase, 1 number, 1 special character
func ValidatePassword(password string) error {
	if len(password) < 8 {
		return fmt.Errorf("password must be at least 8 characters long")
	}

	var (
		hasUpper   bool
		hasLower   bool
		hasNumber  bool
		hasSpecial bool
	)

	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsNumber(char):
			hasNumber = true
		case unicode.IsPunct(char) || unicode.IsSymbol(char):
			hasSpecial = true
		}
	}

	if !hasUpper {
		return fmt.Errorf("password must contain at least one uppercase letter")
	}
	if !hasLower {
		return fmt.Errorf("password must contain at least one lowercase letter")
	}
	if !hasNumber {
		return fmt.Errorf("password must contain at least one number")
	}
	if !hasSpecial {
		return fmt.Errorf("password must contain at least one special character")
	}

	return nil
}

// ValidateUsername validates a username
// Requirements: 3-30 characters, alphanumeric and underscores only, must start with letter
func ValidateUsername(username string) error {
	if len(username) < 3 {
		return fmt.Errorf("username must be at least 3 characters long")
	}
	if len(username) > 30 {
		return fmt.Errorf("username must be at most 30 characters long")
	}

	// Must start with a letter
	if !unicode.IsLetter(rune(username[0])) {
		return fmt.Errorf("username must start with a letter")
	}

	// Only alphanumeric and underscores
	validUsername := regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_]*$`)
	if !validUsername.MatchString(username) {
		return fmt.Errorf("username can only contain letters, numbers, and underscores")
	}

	return nil
}

// ValidateDisplayName validates a display name
func ValidateDisplayName(name string) error {
	if len(name) < 1 {
		return fmt.Errorf("display name is required")
	}
	if len(name) > 50 {
		return fmt.Errorf("display name must be at most 50 characters long")
	}
	return nil
}

// ValidateBio validates a user bio
func ValidateBio(bio string) error {
	if len(bio) > 200 {
		return fmt.Errorf("bio must be at most 200 characters long")
	}
	return nil
}

// ValidateConnectionMessage validates a connection request message
func ValidateConnectionMessage(message string) error {
	// Message is optional, but if provided, must not exceed max length
	if len(message) > 500 {
		return fmt.Errorf("message must be at most 500 characters long")
	}
	return nil
}

// ValidateMessageContent validates a chat message
func ValidateMessageContent(content string) error {
	if len(content) == 0 {
		return fmt.Errorf("message cannot be empty")
	}
	if len(content) > 5000 {
		return fmt.Errorf("message must be at most 5000 characters long")
	}
	return nil
}

// ValidateGroupName validates a group name
func ValidateGroupName(name string) error {
	if len(name) < 3 {
		return fmt.Errorf("group name must be at least 3 characters long")
	}
	if len(name) > 100 {
		return fmt.Errorf("group name must be at most 100 characters long")
	}
	return nil
}

// ValidateGroupDescription validates a group description
func ValidateGroupDescription(description string) error {
	if len(description) > 500 {
		return fmt.Errorf("group description must be at most 500 characters long")
	}
	return nil
}

// ValidateLanguageCode validates an ISO 639-1 language code
func ValidateLanguageCode(code string) error {
	if code == "" {
		return fmt.Errorf("language code is required")
	}
	if len(code) != 2 {
		return fmt.Errorf("invalid language code format")
	}
	// Check if it's a valid 2-letter code (basic validation)
	for _, r := range code {
		if !unicode.IsLetter(r) || !unicode.IsLower(r) {
			return fmt.Errorf("language code must be lowercase letters")
		}
	}
	return nil
}

// ValidateOTP validates an OTP code
func ValidateOTP(code string) error {
	if len(code) != 6 {
		return fmt.Errorf("OTP must be 6 digits")
	}
	for _, r := range code {
		if !unicode.IsDigit(r) {
			return fmt.Errorf("OTP must contain only digits")
		}
	}
	return nil
}

// ValidatePollQuestion validates a poll question
func ValidatePollQuestion(question string) error {
	if len(question) < 3 {
		return fmt.Errorf("poll question must be at least 3 characters long")
	}
	if len(question) > 200 {
		return fmt.Errorf("poll question must be at most 200 characters long")
	}
	return nil
}

// ValidatePollOptions validates poll options
func ValidatePollOptions(options []string) error {
	if len(options) < 2 {
		return fmt.Errorf("poll must have at least 2 options")
	}
	if len(options) > 10 {
		return fmt.Errorf("poll can have at most 10 options")
	}
	for i, opt := range options {
		if len(opt) == 0 {
			return fmt.Errorf("option %d cannot be empty", i+1)
		}
		if len(opt) > 100 {
			return fmt.Errorf("option %d must be at most 100 characters long", i+1)
		}
	}
	return nil
}
