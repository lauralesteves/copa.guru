package models

// CalculateScoresRequest is the event of the calculate_scores worker. Exactly
// one of MatchID (hex ObjectID, as sent by sync_results) or MatchNumber
// identifies the match.
type CalculateScoresRequest struct {
	MatchID     string `json:"matchId,omitempty"`
	MatchNumber int    `json:"matchNumber,omitempty"`
}

// CalculateScoresOutcome is the scored match and its scoring summary.
type CalculateScoresOutcome struct {
	Match *Match
	Score *ScoreResult
}
