package models

import (
	"encoding/json"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestMatchToDTO(t *testing.T) {
	goals1, goals2 := 2, 0
	now := time.Now()
	m := &Match{
		ID:          bson.NewObjectID(),
		ExternalID:  "537327",
		MatchNumber: 1,
		Team1:       "México",
		Team2:       "África do Sul",
		Goals1:      &goals1,
		Goals2:      &goals2,
		Date:        now,
		Stadium:     "Estadio Azteca",
		City:        "Cidade do México",
		Group:       "A",
		Stage:       "GROUP_STAGE",
		Status:      MatchStatusFinished,
		UpdatedAt:   now,
	}

	want := MatchDTO{
		ID:          m.ID.Hex(),
		ExternalID:  "537327",
		MatchNumber: 1,
		Team1:       "México",
		Team2:       "África do Sul",
		Goals1:      &goals1,
		Goals2:      &goals2,
		Date:        now,
		Stadium:     "Estadio Azteca",
		City:        "Cidade do México",
		Group:       "A",
		Stage:       "GROUP_STAGE",
		Status:      MatchStatusFinished,
		UpdatedAt:   now,
	}
	if got := m.ToDTO(); *got != want {
		t.Errorf("ToDTO() = %+v, want %+v", *got, want)
	}
}

func TestMatchToDTO_Unplayed(t *testing.T) {
	dto := (&Match{Status: MatchStatusScheduled}).ToDTO()
	if dto.Goals1 != nil || dto.Goals2 != nil {
		t.Errorf("goals = %v-%v, want nil until the match is played", dto.Goals1, dto.Goals2)
	}
}

func TestMatchStatusIsValid(t *testing.T) {
	for _, s := range []MatchStatus{
		MatchStatusScheduled, MatchStatusLive, MatchStatusFinished, MatchStatusPostponed, MatchStatusCancelled,
	} {
		if !s.IsValid() {
			t.Errorf("%s reported as invalid", s)
		}
	}
	for _, s := range []MatchStatus{"", "finished", "IN_PLAY"} {
		if s.IsValid() {
			t.Errorf("%q reported as valid", s)
		}
	}
}

func TestMatchFiltersIsEmpty(t *testing.T) {
	if !(MatchFilters{}).IsEmpty() {
		t.Error("empty filters reported as not empty")
	}
	if (MatchFilters{Status: MatchStatusLive}).IsEmpty() {
		t.Error("status filter reported as empty")
	}
}

func TestIsValidStage(t *testing.T) {
	for _, s := range []string{StageGroup, StageRoundOf32, StageRoundOf16, StageQuarterFinals, StageSemiFinals, StageThirdPlace, StageFinal} {
		if !IsValidStage(s) {
			t.Errorf("IsValidStage(%q) = false, want true", s)
		}
	}
	for _, s := range []string{"", "group", "ROUND_OF_8"} {
		if IsValidStage(s) {
			t.Errorf("IsValidStage(%q) = true, want false", s)
		}
	}
}

func TestIsValidGroup(t *testing.T) {
	for _, g := range []string{"A", "F", "L"} {
		if !IsValidGroup(g) {
			t.Errorf("IsValidGroup(%q) = false, want true", g)
		}
	}
	for _, g := range []string{"", "M", "a", "AB"} {
		if IsValidGroup(g) {
			t.Errorf("IsValidGroup(%q) = true, want false", g)
		}
	}
}

func TestMatchDetailToDTO(t *testing.T) {
	m := &Match{ID: bson.NewObjectID(), MatchNumber: 1, Status: MatchStatusFinished}
	d := &MatchDetail{
		Match:           m,
		PredictionCount: 10,
		Distribution:    &PredictionDistribution{MatchID: m.ID.Hex(), Total: 10, HomeWin: 6, Draw: 3, AwayWin: 1},
	}

	dto := d.ToDTO()
	if dto.MatchNumber != 1 || dto.ID != m.ID.Hex() {
		t.Errorf("match fields not mapped: %+v", dto.MatchDTO)
	}
	if dto.PredictionCount != 10 {
		t.Errorf("PredictionCount = %d, want 10", dto.PredictionCount)
	}
	want := PredictionDistributionDTO{HomeWin: 6, Draw: 3, AwayWin: 1}
	if dto.Distribution == nil || *dto.Distribution != want {
		t.Errorf("Distribution = %+v, want %+v", dto.Distribution, want)
	}
}

func TestMatchDetailToDTO_WithoutDistribution(t *testing.T) {
	d := &MatchDetail{Match: &Match{ID: bson.NewObjectID(), Status: MatchStatusScheduled}, PredictionCount: 3}

	dto := d.ToDTO()
	if dto.Distribution != nil {
		t.Errorf("Distribution = %+v, want nil", dto.Distribution)
	}

	body, err := json.Marshal(dto)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var fields map[string]any
	json.Unmarshal(body, &fields)
	if _, ok := fields["distribution"]; ok {
		t.Error("distribution should be omitted")
	}
	if fields["predictionCount"] != float64(3) {
		t.Errorf("predictionCount = %v, want 3", fields["predictionCount"])
	}
	if _, ok := fields["matchNumber"]; !ok {
		t.Error("match fields should be inlined")
	}
}

func TestMatchStatusRequiresScore(t *testing.T) {
	tests := map[MatchStatus]bool{
		MatchStatusScheduled: false,
		MatchStatusLive:      true,
		MatchStatusFinished:  true,
		MatchStatusPostponed: false,
		MatchStatusCancelled: false,
	}
	for status, want := range tests {
		if got := status.RequiresScore(); got != want {
			t.Errorf("%s.RequiresScore() = %v, want %v", status, got, want)
		}
	}
}

func TestMatchResultOutcomeToDTO(t *testing.T) {
	goals1, goals2 := 3, 1
	match := &Match{ID: bson.NewObjectID(), MatchNumber: 9, Goals1: &goals1, Goals2: &goals2, Status: MatchStatusFinished}

	t.Run("without recalculation", func(t *testing.T) {
		dto := (&MatchResultOutcome{Match: match}).ToDTO()
		if dto.Match.MatchNumber != 9 || *dto.Match.Goals1 != 3 || *dto.Match.Goals2 != 1 {
			t.Errorf("Match = %+v, want match 9 with 3-1", dto.Match)
		}
		if dto.Recalculation != nil {
			t.Errorf("Recalculation = %+v, want nil", dto.Recalculation)
		}

		data, _ := json.Marshal(dto)
		var raw map[string]interface{}
		json.Unmarshal(data, &raw)
		if _, ok := raw["recalculation"]; ok {
			t.Errorf("recalculation should be omitted, got %s", data)
		}
	})

	t.Run("with recalculation", func(t *testing.T) {
		dto := (&MatchResultOutcome{
			Match: match,
			Score: &ScoreResult{Total: 8, ExactScores: 2, CorrectResults: 3},
		}).ToDTO()
		want := RecalculationDTO{Total: 8, ExactScores: 2, CorrectResults: 3}
		if dto.Recalculation == nil || *dto.Recalculation != want {
			t.Errorf("Recalculation = %+v, want %+v", dto.Recalculation, want)
		}
	})
}
