package football_data

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/lauralesteves/copa-guru-backend/internal/models"
)

// External match statuses returned by football-data.org v4.
const (
	ExternalStatusScheduled       = "SCHEDULED"
	ExternalStatusTimed           = "TIMED"
	ExternalStatusInPlay          = "IN_PLAY"
	ExternalStatusPaused          = "PAUSED"
	ExternalStatusExtraTime       = "EXTRA_TIME"
	ExternalStatusPenaltyShootout = "PENALTY_SHOOTOUT"
	ExternalStatusLive            = "LIVE"
	ExternalStatusFinished        = "FINISHED"
	ExternalStatusAwarded         = "AWARDED"
	ExternalStatusSuspended       = "SUSPENDED"
	ExternalStatusPostponed       = "POSTPONED"
	ExternalStatusCancelled       = "CANCELLED"
)

// Score durations returned by football-data.org v4.
const (
	DurationRegular         = "REGULAR"
	DurationExtraTime       = "EXTRA_TIME"
	DurationPenaltyShootout = "PENALTY_SHOOTOUT"
)

// MatchesResponse is the body of GET /v4/competitions/{code}/matches.
type MatchesResponse struct {
	ResultSet ResultSet        `json:"resultSet"`
	Matches   []*ExternalMatch `json:"matches"`
}

type ResultSet struct {
	Count  int    `json:"count"`
	First  string `json:"first"`
	Last   string `json:"last"`
	Played int    `json:"played"`
}

// ExternalMatch mirrors a match object of the football-data.org v4 API.
type ExternalMatch struct {
	ID          int          `json:"id"`
	UTCDate     time.Time    `json:"utcDate"`
	Status      string       `json:"status"`
	Matchday    *int         `json:"matchday"`
	Stage       string       `json:"stage"`
	Group       *string      `json:"group"`
	Venue       string       `json:"venue"`
	LastUpdated time.Time    `json:"lastUpdated"`
	HomeTeam    ExternalTeam `json:"homeTeam"`
	AwayTeam    ExternalTeam `json:"awayTeam"`
	Score       Score        `json:"score"`
}

// ExternalTeam fields are null for knockout slots not yet decided.
type ExternalTeam struct {
	ID        *int   `json:"id"`
	Name      string `json:"name"`
	ShortName string `json:"shortName"`
	TLA       string `json:"tla"`
	Crest     string `json:"crest"`
}

type Score struct {
	Winner      *string   `json:"winner"`
	Duration    string    `json:"duration"`
	FullTime    ScorePair `json:"fullTime"`
	HalfTime    ScorePair `json:"halfTime"`
	RegularTime ScorePair `json:"regularTime"`
	ExtraTime   ScorePair `json:"extraTime"`
	Penalties   ScorePair `json:"penalties"`
}

type ScorePair struct {
	Home *int `json:"home"`
	Away *int `json:"away"`
}

var stageMap = map[string]string{
	"GROUP_STAGE":    models.StageGroup,
	"LAST_32":        models.StageRoundOf32,
	"ROUND_OF_32":    models.StageRoundOf32,
	"LAST_16":        models.StageRoundOf16,
	"ROUND_OF_16":    models.StageRoundOf16,
	"QUARTER_FINALS": models.StageQuarterFinals,
	"SEMI_FINALS":    models.StageSemiFinals,
	"THIRD_PLACE":    models.StageThirdPlace,
	"FINAL":          models.StageFinal,
}

// ToMatchStatus maps an external status to the internal one.
func ToMatchStatus(status string) (models.MatchStatus, error) {
	switch status {
	case ExternalStatusScheduled, ExternalStatusTimed:
		return models.MatchStatusScheduled, nil
	case ExternalStatusInPlay, ExternalStatusPaused, ExternalStatusExtraTime,
		ExternalStatusPenaltyShootout, ExternalStatusLive:
		return models.MatchStatusLive, nil
	case ExternalStatusFinished, ExternalStatusAwarded:
		return models.MatchStatusFinished, nil
	case ExternalStatusSuspended, ExternalStatusPostponed:
		return models.MatchStatusPostponed, nil
	case ExternalStatusCancelled:
		return models.MatchStatusCancelled, nil
	}
	return "", fmt.Errorf("unknown football-data match status %q", status)
}

// ToStage maps an external stage to the internal Stage* constants.
func ToStage(stage string) (string, error) {
	if s, ok := stageMap[stage]; ok {
		return s, nil
	}
	return "", fmt.Errorf("unknown football-data match stage %q", stage)
}

// ToMatch converts the external match to the internal model.
//
// MatchNumber is not provided by football-data.org and is left as zero; the
// match is identified by ExternalID (the API id as a string). Teams use the
// three-letter code (TLA) and are empty while a knockout slot is undecided.
// Goals exclude penalty shootout goals, which the API adds to fullTime.
func (e *ExternalMatch) ToMatch() (*models.Match, error) {
	status, err := ToMatchStatus(e.Status)
	if err != nil {
		return nil, err
	}
	stage, err := ToStage(e.Stage)
	if err != nil {
		return nil, err
	}

	goals1, goals2 := e.Score.Goals()

	return &models.Match{
		ExternalID: strconv.Itoa(e.ID),
		Team1:      e.HomeTeam.TLA,
		Team2:      e.AwayTeam.TLA,
		Goals1:     goals1,
		Goals2:     goals2,
		Date:       e.UTCDate.UTC(),
		Stadium:    e.Venue,
		Group:      groupLetter(e.Group),
		Stage:      stage,
		Status:     status,
		UpdatedAt:  e.LastUpdated.UTC(),
	}, nil
}

// Goals returns the score after regular and extra time, without penalties.
// Both values are nil while the match has no score.
func (s Score) Goals() (*int, *int) {
	home, away := s.FullTime.Home, s.FullTime.Away
	if home == nil || away == nil {
		return nil, nil
	}
	h, a := *home, *away
	if s.Duration == DurationPenaltyShootout && s.Penalties.Home != nil && s.Penalties.Away != nil {
		h -= *s.Penalties.Home
		a -= *s.Penalties.Away
	}
	return &h, &a
}

// ToMatches converts a list of external matches, failing on the first error.
func ToMatches(external []*ExternalMatch) ([]*models.Match, error) {
	matches := make([]*models.Match, 0, len(external))
	for _, e := range external {
		m, err := e.ToMatch()
		if err != nil {
			return nil, fmt.Errorf("match %d: %w", e.ID, err)
		}
		matches = append(matches, m)
	}
	return matches, nil
}

// groupLetter turns "GROUP_A" into "A".
func groupLetter(group *string) string {
	if group == nil {
		return ""
	}
	return strings.TrimPrefix(*group, "GROUP_")
}
