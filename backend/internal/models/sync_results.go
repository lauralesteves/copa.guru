package models

// SyncResultsSummary is the outcome of one sync_results run.
type SyncResultsSummary struct {
	// Skipped is true when no match was SCHEDULED today nor LIVE, so the API
	// was not called.
	Skipped bool
	// Fetched is how many LIVE/FINISHED matches the API returned.
	Fetched int
	// Updated is how many local matches had their score or status changed.
	Updated int
	// Finished lists the match numbers that turned FINISHED (or had a
	// finished score corrected) in this run.
	Finished []int
	// ScoringTriggered is how many score calculations were started.
	ScoringTriggered int
	// ScoringFailed is how many score calculations could not be started.
	ScoringFailed int
	// NotFound is how many API matches have no local match with their id.
	NotFound int
	// Invalid is how many API matches could not be converted or applied.
	Invalid int
}
