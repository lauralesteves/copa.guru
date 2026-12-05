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
