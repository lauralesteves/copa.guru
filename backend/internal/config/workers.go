package config

import "os"

// GetCalculateScoresFunction returns the name or ARN of the calculate_scores
// Lambda, invoked when a match finishes. Empty disables the invocation.
func GetCalculateScoresFunction() string {
	return os.Getenv("CALCULATE_SCORES_FUNCTION")
}
