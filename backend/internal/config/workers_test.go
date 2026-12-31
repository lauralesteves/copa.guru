package config

import "testing"

func TestGetCalculateScoresFunction(t *testing.T) {
	t.Setenv("CALCULATE_SCORES_FUNCTION", "copa-guru-calculate-scores")
	if got := GetCalculateScoresFunction(); got != "copa-guru-calculate-scores" {
		t.Errorf("GetCalculateScoresFunction() = %q, want copa-guru-calculate-scores", got)
	}

	t.Setenv("CALCULATE_SCORES_FUNCTION", "")
	if got := GetCalculateScoresFunction(); got != "" {
		t.Errorf("GetCalculateScoresFunction() = %q, want empty", got)
	}
}

func TestGetRebuildLeaderboardFunction(t *testing.T) {
	t.Setenv("REBUILD_LEADERBOARD_FUNCTION", "copa-guru-rebuild-leaderboard")
	if got := GetRebuildLeaderboardFunction(); got != "copa-guru-rebuild-leaderboard" {
		t.Errorf("GetRebuildLeaderboardFunction() = %q, want copa-guru-rebuild-leaderboard", got)
	}

	t.Setenv("REBUILD_LEADERBOARD_FUNCTION", "")
	if got := GetRebuildLeaderboardFunction(); got != "" {
		t.Errorf("GetRebuildLeaderboardFunction() = %q, want empty", got)
	}
}
