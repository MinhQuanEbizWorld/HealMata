package validators

import "regexp"

var emailRegex = regexp.MustCompile(`(?i)^[A-Z0-9._%+-]+@[A-Z0-9.-]+\.[A-Z]{2,}$`)

// IsEmail checks if a string is a valid email address.
func IsEmail(s string) bool {
	return emailRegex.MatchString(s)
}
