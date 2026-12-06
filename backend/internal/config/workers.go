package config

import "os"

// GetCalculateScoresFunction returns the name or ARN of the calculate_scores
// Lambda, invoked when a match finishes. Empty disables the invocation.
func GetCalculateScoresFunction() string {
	return os.Getenv("CALCULATE_SCORES_FUNCTION")
}

// GetRebuildLeaderboardFunction returns the name or ARN of the
// rebuild_leaderboard Lambda, invoked after the points of a match are
// calculated. Empty disables the invocation.
func GetRebuildLeaderboardFunction() string {
	return os.Getenv("REBUILD_LEADERBOARD_FUNCTION")
}
