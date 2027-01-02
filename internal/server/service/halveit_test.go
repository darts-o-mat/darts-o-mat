package service

import (
	"github.com/sj14/darts-o-mat/internal/server/domain/game/targets"
	"net/url"
	"reflect"
	"testing"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/segmenttraining"
	"github.com/sj14/darts-o-mat/internal/server/domain/stats"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
)

func TestHalveItGameAndResults(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	s := newService(t)
	anna := register(t, s, "anna")
	g := game.Game{Settings: game.Settings{Mode: game.ModeSegmentTraining, Rules: new(segmenttraining.HalveItSettings())}, Participants: []game.Participant{{PlayerID: anna.PlayerID}}}
	v, err := createGame(ctx, s, anna, g, nil)
	if err != nil {
		t.Fatal(err)
	}
	id := v.Game.ID
	if v.Game.Rules.(*segmenttraining.Settings).RoundLimit(v.Game.RoundLimit) != segmenttraining.HalveItRounds {
		t.Fatalf("round limit: %d", v.Game.RoundLimit)
	}
	for round := 1; round <= segmenttraining.HalveItRounds; round++ {
		aim := segmenttraining.Aim(segmenttraining.HalveItSettings(), v.State.(segmenttraining.State), anna.PlayerID)
		for _, d := range []throw.Dart{aim, {Segment: dartboard.Miss}, {Segment: dartboard.Miss}} {
			v, err = s.AddDart(ctx, anna, id, d)
			if err != nil {
				t.Fatal(err)
			}
		}
	}
	if !v.Common().GameOver || *v.Common().WinnerID != anna.PlayerID {
		t.Fatal("eight rounds did not finish the game")
	}
	loaded, err := s.Game(ctx, anna, id)
	if err != nil || loaded.State.(segmenttraining.State).Players[0].Points != 420 {
		t.Fatalf("reload: %+v, %v", loaded.State, err)
	}
	rematch, err := s.Rematch(ctx, anna, id)
	if err != nil {
		t.Fatal(err)
	}
	if rematch.Game.Mode != game.ModeSegmentTraining || rematch.Game.Discipline != game.TrainingHalveIt {
		t.Fatalf("rematch: %+v", rematch.Game.Settings)
	}
	for _, filter := range []stats.Filter{
		{Mode: game.ModeSegmentTraining},
		{Mode: game.ModeSegmentTraining, Discipline: game.TrainingClock},
	} {
		summaries, err := s.Stats(ctx, anna, filter)
		if err != nil {
			t.Fatal(err)
		}
		for _, summary := range summaries {
			if summary.SegmentTraining.Games != 0 {
				t.Fatal("Halve-It leaked into another discipline")
			}
		}
	}
	for range 2 {
		summaries, err := s.Stats(ctx, anna, stats.Filter{Mode: game.ModeSegmentTraining, Discipline: game.TrainingHalveIt})
		if err != nil {
			t.Fatal(err)
		}
		wantCounts := targets.KindCounts{
			"any": {Hits: 5, Attempts: 15}, "double": {Hits: 1, Attempts: 3},
			"triple": {Hits: 1, Attempts: 3}, "bull": {Hits: 1, Attempts: 3},
		}
		if !reflect.DeepEqual(summaries[0].TargetAttempts, wantCounts) {
			t.Fatalf("stored target breakdown: %v", summaries[0].TargetAttempts)
		}
		got := summaries[0].SegmentTraining
		if got.Games != 1 || got.Wins != 1 || got.Legs != 1 || got.Darts != 24 || got.Hits != 8 || got.HitRate != 1.0/3 {
			t.Fatalf("stored statistics: %+v", got)
		}
		if summaries[0].X01.Games != 0 {
			t.Fatal("Halve-It counted as another mode")
		}
	}
}

func TestHalveItQuickMatchAndFilter(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	s := newService(t)
	anna, ben := register(t, s, "anna"), register(t, s, "ben")
	var otherIDs []int64
	for i, discipline := range []game.Discipline{game.StandardDiscipline, game.TrainingClock} {
		account := register(t, s, []string{"carol", "dan"}[i])
		other, err := s.QuickMatch(ctx, account, game.ModeSegmentTraining, discipline, nil)
		if err != nil {
			t.Fatal(err)
		}
		otherIDs = append(otherIDs, other.Game.ID)
	}
	a, err := s.QuickMatch(ctx, anna, game.ModeSegmentTraining, game.TrainingHalveIt, nil)
	if err != nil {
		t.Fatal(err)
	}
	if a.Game.Discipline != game.TrainingHalveIt || !a.Game.Rules.(*segmenttraining.Settings).HalveIt {
		t.Fatalf("quick match did not select the preset: %+v", a.Game.Settings)
	}
	for _, id := range otherIDs {
		if id == a.Game.ID {
			t.Fatal("Halve-It joined another discipline's queue")
		}
	}
	b, err := s.QuickMatch(ctx, ben, game.ModeSegmentTraining, game.TrainingHalveIt, nil)
	if err != nil || b.Game.ID != a.Game.ID || !b.Started || !IsQuickMatch(b.Game) {
		t.Fatalf("quick match: %+v, %v", b.Game, err)
	}
	f := LobbyFilterFromQuery(url.Values{"mode": {"segment_training"}, "halve_it": {"yes"}})
	if f.Mode != game.ModeSegmentTraining || !f.Rules.Match(new(segmenttraining.HalveItSettings())) || f.Match(OpenLobby{Settings: DefaultSettings(game.ModeX01)}) {
		t.Fatalf("filter: %+v", f)
	}
}

func TestHalveItQuickMatchIgnoresStoredLimit(t *testing.T) {
	t.Parallel()
	g := game.Game{Settings: QuickSettings(game.ModeSegmentTraining, game.TrainingHalveIt), Lobby: game.Lobby{Seats: 2}}
	g.RoundLimit = 20
	if !IsQuickMatch(g) {
		t.Error("stored round limit excluded a Halve-It quick match")
	}
	g.Settings = QuickSettings(game.ModeSegmentTraining, game.StandardDiscipline)
	g.RoundLimit = 20
	if IsQuickMatch(g) {
		t.Error("ordinary training must respect the round limit")
	}
}

func TestHalveItLobbyTargetFilters(t *testing.T) {
	t.Parallel()
	lobby := OpenLobby{Settings: QuickSettings(game.ModeSegmentTraining, game.TrainingHalveIt)}
	for _, field := range []string{"bull", "double", "triple", "any"} {
		query := url.Values{"mode": {"segment_training"}, "halve_it": {"yes"}, field: {"yes"}}
		if !LobbyFilterFromQuery(query).Match(lobby) {
			t.Errorf("%s=yes excluded Halve-It", field)
		}
		query.Set(field, "no")
		if LobbyFilterFromQuery(query).Match(lobby) {
			t.Errorf("%s=no included Halve-It", field)
		}
	}
}
