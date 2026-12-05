package models

// MatchSyncResult sums up a run of the football-data.org match sync.
type MatchSyncResult struct {
	// Fetched is how many matches the API returned.
	Fetched int `json:"fetched"`
	// Inserted is how many matches were created.
	Inserted int `json:"inserted"`
	// Updated is how many existing matches were written.
	Updated int `json:"updated"`
	// Skipped is how many API matches were not written: unknown status or
	// stage, or no existing match they could be linked to.
	Skipped int `json:"skipped"`
}
