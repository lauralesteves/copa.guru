package models

import "time"

type MatchDTO struct {
	ID          string      `json:"id"`
	ExternalID  string      `json:"externalId,omitempty"`
	MatchNumber int         `json:"matchNumber"`
	Team1       string      `json:"team1"`
	Team2       string      `json:"team2"`
	Goals1      *int        `json:"goals1"`
	Goals2      *int        `json:"goals2"`
	Date        time.Time   `json:"date"`
	Stadium     string      `json:"stadium,omitempty"`
	City        string      `json:"city,omitempty"`
	Group       string      `json:"group,omitempty"`
	Stage       string      `json:"stage"`
	Status      MatchStatus `json:"status"`
	UpdatedAt   time.Time   `json:"updatedAt"`
}

// MatchDetailDTO is the response of GET /matches/{matchNumber}.
type MatchDetailDTO struct {
	*MatchDTO
	PredictionCount int64                      `json:"predictionCount"`
	Distribution    *PredictionDistributionDTO `json:"distribution,omitempty"`
}

// PredictionDistributionDTO counts the predicted outcomes of a finished match.
type PredictionDistributionDTO struct {
	HomeWin int `json:"homeWin"`
	Draw    int `json:"draw"`
	AwayWin int `json:"awayWin"`
}

// MatchFilters narrows MatchRepository.FindAll. Empty fields are ignored.
type MatchFilters struct {
	Stage  string
	Group  string
	Status MatchStatus
}

func (f MatchFilters) IsEmpty() bool {
	return f.Stage == "" && f.Group == "" && f.Status == ""
}

// UpdateMatchResultDTO is the body of PUT /admin/matches/{matchNumber}/result.
// Goals are required for LIVE and FINISHED and must be omitted otherwise.
type UpdateMatchResultDTO struct {
	Goals1 *int   `json:"goals1" validate:"omitempty,min=0,max=99"`
	Goals2 *int   `json:"goals2" validate:"omitempty,min=0,max=99"`
	Status string `json:"status" validate:"required"`
}

// MatchResultDTO is the response of PUT /admin/matches/{matchNumber}/result.
type MatchResultDTO struct {
	Match         *MatchDTO         `json:"match"`
	Recalculation *RecalculationDTO `json:"recalculation,omitempty"`
}

// RecalculationDTO summarizes the predictions scored after a result update.
type RecalculationDTO struct {
	Total          int `json:"total"`
	ExactScores    int `json:"exactScores"`
	CorrectResults int `json:"correctResults"`
}
