package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type MatchStatus string

const (
	MatchStatusScheduled MatchStatus = "SCHEDULED"
	MatchStatusLive      MatchStatus = "LIVE"
	MatchStatusFinished  MatchStatus = "FINISHED"
	MatchStatusPostponed MatchStatus = "POSTPONED"
	MatchStatusCancelled MatchStatus = "CANCELLED"
)

// Match stages, stored in Match.Stage.
const (
	StageGroup         = "GROUP_STAGE"
	StageRoundOf32     = "ROUND_OF_32"
	StageRoundOf16     = "ROUND_OF_16"
	StageQuarterFinals = "QUARTER_FINALS"
	StageSemiFinals    = "SEMI_FINALS"
	StageThirdPlace    = "THIRD_PLACE"
	StageFinal         = "FINAL"
)

// IsValidStage reports whether stage is one of the known match stages.
func IsValidStage(stage string) bool {
	switch stage {
	case StageGroup, StageRoundOf32, StageRoundOf16, StageQuarterFinals, StageSemiFinals, StageThirdPlace, StageFinal:
		return true
	}
	return false
}

// IsValidGroup reports whether group is one of the twelve World Cup 2026
// groups, "A" to "L".
func IsValidGroup(group string) bool {
	return len(group) == 1 && group[0] >= 'A' && group[0] <= 'L'
}

type Match struct {
	ID          bson.ObjectID `json:"id" bson:"_id,omitempty"`
	ExternalID  string        `json:"externalId" bson:"externalId,omitempty"`
	MatchNumber int           `json:"matchNumber" bson:"matchNumber"`
	Team1       string        `json:"team1" bson:"team1"`
	Team2       string        `json:"team2" bson:"team2"`
	Goals1      *int          `json:"goals1" bson:"goals1,omitempty"`
	Goals2      *int          `json:"goals2" bson:"goals2,omitempty"`
	Date        time.Time     `json:"date" bson:"date"`
	Stadium     string        `json:"stadium" bson:"stadium,omitempty"`
	City        string        `json:"city" bson:"city,omitempty"`
	Group       string        `json:"group" bson:"group,omitempty"`
	Stage       string        `json:"stage" bson:"stage"`
	Status      MatchStatus   `json:"status" bson:"status"`
	UpdatedAt   time.Time     `json:"updatedAt" bson:"updatedAt"`
}

func (s MatchStatus) IsValid() bool {
	switch s {
	case MatchStatusScheduled, MatchStatusLive, MatchStatusFinished, MatchStatusPostponed, MatchStatusCancelled:
		return true
	}
	return false
}

func (m *Match) ToDTO() *MatchDTO {
	return &MatchDTO{
		ID:          m.ID.Hex(),
		ExternalID:  m.ExternalID,
		MatchNumber: m.MatchNumber,
		Team1:       m.Team1,
		Team2:       m.Team2,
		Goals1:      m.Goals1,
		Goals2:      m.Goals2,
		Date:        m.Date,
		Stadium:     m.Stadium,
		City:        m.City,
		Group:       m.Group,
		Stage:       m.Stage,
		Status:      m.Status,
		UpdatedAt:   m.UpdatedAt,
	}
}

// MatchDetail is a match with the prediction stats shown on its page.
// Distribution is only set once the match is FINISHED.
type MatchDetail struct {
	Match           *Match
	PredictionCount int64
	Distribution    *PredictionDistribution
}

func (d *MatchDetail) ToDTO() *MatchDetailDTO {
	dto := &MatchDetailDTO{
		MatchDTO:        d.Match.ToDTO(),
		PredictionCount: d.PredictionCount,
	}
	if d.Distribution != nil {
		dto.Distribution = &PredictionDistributionDTO{
			HomeWin: d.Distribution.HomeWin,
			Draw:    d.Distribution.Draw,
			AwayWin: d.Distribution.AwayWin,
		}
	}
	return dto
}

// Score bounds accepted for a manually entered result.
const (
	MinGoals = 0
	MaxGoals = 99
)

// RequiresScore reports whether a match in this status must carry a score:
// a LIVE match shows the current one and a FINISHED match the final one.
func (s MatchStatus) RequiresScore() bool {
	return s == MatchStatusLive || s == MatchStatusFinished
}

// MatchResultUpdate is a manual change to a match result. Goals are nil when
// the status carries no score. Recalculate asks for prediction points and the
// leaderboard to be recalculated after the update.
type MatchResultUpdate struct {
	Goals1      *int
	Goals2      *int
	Status      MatchStatus
	Recalculate bool
}

// MatchResultOutcome is the updated match and, when a recalculation was
// requested, the scoring summary.
type MatchResultOutcome struct {
	Match *Match
	Score *ScoreResult
}

func (o *MatchResultOutcome) ToDTO() *MatchResultDTO {
	dto := &MatchResultDTO{Match: o.Match.ToDTO()}
	if o.Score != nil {
		dto.Recalculation = &RecalculationDTO{
			Total:          o.Score.Total,
			ExactScores:    o.Score.ExactScores,
			CorrectResults: o.Score.CorrectResults,
		}
	}
	return dto
}
