package football_data

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/lauralesteves/copa-guru-backend/internal/models"
)

func loadFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return data
}

func loadMatches(t *testing.T, name string) []*ExternalMatch {
	t.Helper()
	var resp MatchesResponse
	if err := json.Unmarshal(loadFixture(t, name), &resp); err != nil {
		t.Fatalf("decode fixture %s: %v", name, err)
	}
	return resp.Matches
}

func intPtr(v int) *int { return &v }

func assertGoals(t *testing.T, m *models.Match, want1, want2 *int) {
	t.Helper()
	check := func(field string, got, want *int) {
		switch {
		case want == nil && got != nil:
			t.Errorf("%s = %d, want nil", field, *got)
		case want != nil && got == nil:
			t.Errorf("%s = nil, want %d", field, *want)
		case want != nil && *got != *want:
			t.Errorf("%s = %d, want %d", field, *got, *want)
		}
	}
	check("Goals1", m.Goals1, want1)
	check("Goals2", m.Goals2, want2)
}

func TestExternalMatch_ParsesFixture(t *testing.T) {
	matches := loadMatches(t, "matches_all.json")
	if len(matches) != 4 {
		t.Fatalf("len(matches) = %d, want 4", len(matches))
	}

	m := matches[0]
	if m.ID != 537327 || m.Status != "FINISHED" || m.Stage != "GROUP_STAGE" {
		t.Errorf("unexpected match header: %+v", m)
	}
	if m.Group == nil || *m.Group != "GROUP_A" {
		t.Errorf("Group = %v, want GROUP_A", m.Group)
	}
	if m.Matchday == nil || *m.Matchday != 1 {
		t.Errorf("Matchday = %v, want 1", m.Matchday)
	}
	if m.HomeTeam.TLA != "MEX" || m.AwayTeam.TLA != "RSA" || m.HomeTeam.Name != "Mexico" {
		t.Errorf("teams = %+v / %+v", m.HomeTeam, m.AwayTeam)
	}
	if m.Score.Winner == nil || *m.Score.Winner != "HOME_TEAM" {
		t.Errorf("Winner = %v, want HOME_TEAM", m.Score.Winner)
	}
	if *m.Score.FullTime.Home != 2 || *m.Score.HalfTime.Home != 1 {
		t.Errorf("score = %+v", m.Score)
	}

	tbd := matches[3]
	if tbd.HomeTeam.ID != nil || tbd.HomeTeam.TLA != "" || tbd.Group != nil || tbd.Matchday != nil {
		t.Errorf("expected undecided final, got %+v", tbd)
	}
}

func TestExternalMatch_ToMatch(t *testing.T) {
	matches := loadMatches(t, "matches_all.json")

	tests := []struct {
		name   string
		match  *ExternalMatch
		want   models.Match
		goals1 *int
		goals2 *int
	}{
		{
			name:  "finished group match",
			match: matches[0],
			want: models.Match{
				ExternalID: "537327", Team1: "MEX", Team2: "RSA",
				Date:    time.Date(2026, 6, 11, 19, 0, 0, 0, time.UTC),
				Stadium: "Estadio Azteca", Group: "A", Stage: models.StageGroup,
				Status:    models.MatchStatusFinished,
				UpdatedAt: time.Date(2026, 6, 11, 21, 5, 12, 0, time.UTC),
			},
			goals1: intPtr(2), goals2: intPtr(0),
		},
		{
			name:  "timed match without score",
			match: matches[1],
			want: models.Match{
				ExternalID: "537328", Team1: "BRA", Team2: "MAR",
				Date:    time.Date(2026, 6, 13, 22, 0, 0, 0, time.UTC),
				Stadium: "MetLife Stadium", Group: "C", Stage: models.StageGroup,
				Status:    models.MatchStatusScheduled,
				UpdatedAt: time.Date(2026, 6, 10, 8, 0, 0, 0, time.UTC),
			},
		},
		{
			name:  "knockout decided on penalties keeps goals without shootout",
			match: matches[2],
			want: models.Match{
				ExternalID: "537400", Team1: "GER", Team2: "ARG",
				Date:    time.Date(2026, 7, 4, 17, 0, 0, 0, time.UTC),
				Stadium: "Lincoln Financial Field", Stage: models.StageRoundOf16,
				Status:    models.MatchStatusFinished,
				UpdatedAt: time.Date(2026, 7, 4, 19, 40, 0, 0, time.UTC),
			},
			goals1: intPtr(1), goals2: intPtr(1),
		},
		{
			name:  "undecided final",
			match: matches[3],
			want: models.Match{
				ExternalID: "537420",
				Date:       time.Date(2026, 7, 19, 19, 0, 0, 0, time.UTC),
				Stadium:    "MetLife Stadium", Stage: models.StageFinal,
				Status:    models.MatchStatusScheduled,
				UpdatedAt: time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.match.ToMatch()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			assertGoals(t, got, tt.goals1, tt.goals2)

			got.Goals1, got.Goals2 = nil, nil
			if *got != tt.want {
				t.Errorf("ToMatch() =\n%+v\nwant\n%+v", *got, tt.want)
			}
		})
	}
}

func TestExternalMatch_ToMatch_UnknownStatus(t *testing.T) {
	m := &ExternalMatch{ID: 1, Status: "WHATEVER", Stage: "FINAL"}
	if _, err := m.ToMatch(); err == nil {
		t.Fatal("expected error for unknown status")
	}
}

func TestExternalMatch_ToMatch_UnknownStage(t *testing.T) {
	m := &ExternalMatch{ID: 1, Status: "TIMED", Stage: "PRELIMINARY_ROUND"}
	if _, err := m.ToMatch(); err == nil {
		t.Fatal("expected error for unknown stage")
	}
}

func TestToMatchStatus(t *testing.T) {
	tests := map[string]models.MatchStatus{
		ExternalStatusScheduled:       models.MatchStatusScheduled,
		ExternalStatusTimed:           models.MatchStatusScheduled,
		ExternalStatusInPlay:          models.MatchStatusLive,
		ExternalStatusPaused:          models.MatchStatusLive,
		ExternalStatusExtraTime:       models.MatchStatusLive,
		ExternalStatusPenaltyShootout: models.MatchStatusLive,
		ExternalStatusLive:            models.MatchStatusLive,
		ExternalStatusFinished:        models.MatchStatusFinished,
		ExternalStatusAwarded:         models.MatchStatusFinished,
		ExternalStatusSuspended:       models.MatchStatusPostponed,
		ExternalStatusPostponed:       models.MatchStatusPostponed,
		ExternalStatusCancelled:       models.MatchStatusCancelled,
	}
	for in, want := range tests {
		got, err := ToMatchStatus(in)
		if err != nil || got != want {
			t.Errorf("ToMatchStatus(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
}

func TestToStage(t *testing.T) {
	tests := map[string]string{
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
	for in, want := range tests {
		got, err := ToStage(in)
		if err != nil || got != want {
			t.Errorf("ToStage(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
}

func TestScore_Goals_ExtraTime(t *testing.T) {
	s := Score{Duration: DurationExtraTime, FullTime: ScorePair{Home: intPtr(2), Away: intPtr(1)}}
	h, a := s.Goals()
	if *h != 2 || *a != 1 {
		t.Errorf("Goals() = %d-%d, want 2-1", *h, *a)
	}
}

func TestToMatches(t *testing.T) {
	got, err := ToMatches(loadMatches(t, "matches_all.json"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 4 {
		t.Fatalf("len = %d, want 4", len(got))
	}
	if got[0].ExternalID != "537327" || got[3].ExternalID != "537420" {
		t.Errorf("order not preserved: %s ... %s", got[0].ExternalID, got[3].ExternalID)
	}
}

func TestToMatches_PropagatesError(t *testing.T) {
	_, err := ToMatches([]*ExternalMatch{{ID: 7, Status: "BOGUS", Stage: "FINAL"}})
	if err == nil {
		t.Fatal("expected error")
	}
}
