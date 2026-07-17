package runtime

import "regexp"

var secretAssignment = regexp.MustCompile(`(?i)(TOKEN|KEY|SECRET|PASSWORD|AUTH|COOKIE)=([^\s]+)`)

func RedactText(value string) string {
	return secretAssignment.ReplaceAllString(value, "$1=[REDACTED]")
}
