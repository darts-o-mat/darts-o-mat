package service

import (
	"net/url"
	"testing"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/halveit"
	"github.com/sj14/darts-o-mat/internal/server/domain/stats"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
)

func TestHalveItGameAndResults(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	s := newService(t)
	anna := register(t, s, "anna")
	g := game.Game{Settings: game.Settings{Mode: game.ModeHalveIt, Rules: &halveit.Settings{}}, Participants: []game.Participant{{PlayerID: anna.PlayerID}}}
	v, err := createGame(ctx, s, anna, g, nil)
	if err != nil {
		t.Fatal(err)
	}
	id := v.Game.ID
	if v.Game.RoundLimit != halveit.Rounds {
		t.Fatalf("round limit: %d", v.Game.RoundLimit)
	}
	for round := 1; round <= halveit.Rounds; round++ {
		aim := halveit.Aim(v.State.(halveit.State))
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
	if err != nil || loaded.State.(halveit.State).Players[0].Points != 420 {
		t.Fatalf("reload: %+v, %v", loaded.State, err)
	}
	rematch, err := s.Rematch(ctx, anna, id)
	if err != nil {
		t.Fatal(err)
	}
	if rematch.Game.Mode != game.ModeHalveIt || rematch.Game.RoundLimit != halveit.Rounds {
		t.Fatalf("rematch: %+v", rematch.Game.Settings)
	}
	for range 2 {
		summaries, err := s.Stats(ctx, anna, stats.Filter{Mode: game.ModeHalveIt})
		if err != nil {
			t.Fatal(err)
		}
		got := summaries[0].HalveIt
		if got.Games != 1 || got.Wins != 1 || got.Legs != 1 || got.Darts != 24 || got.Hits != 8 || got.HitRate != 1.0/3 {
			t.Fatalf("stored statistics: %+v", got)
		}
		if summaries[0].X01.Games != 0 || summaries[0].SegmentTraining.Games != 0 {
			t.Fatal("Halve-It counted as another mode")
		}
	}
}

func TestHalveItQuickMatchAndFilter(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	s := newService(t)
	anna, ben := register(t, s, "anna"), register(t, s, "ben")
	a, err := s.QuickMatch(ctx, anna, game.ModeHalveIt, game.StandardDiscipline, nil)
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.QuickMatch(ctx, ben, game.ModeHalveIt, game.StandardDiscipline, nil)
	if err != nil || b.Game.ID != a.Game.ID || !b.Started || !IsQuickMatch(b.Game) {
		t.Fatalf("quick match: %+v, %v", b.Game, err)
	}
	f := LobbyFilterFromQuery(url.Values{"mode": {"halve_it"}})
	if f.Mode != game.ModeHalveIt || !f.Rules.Match(&halveit.Settings{}) || f.Match(OpenLobby{Settings: DefaultSettings(game.ModeX01)}) {
		t.Fatalf("filter: %+v", f)
	}
}
