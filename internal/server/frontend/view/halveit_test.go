package view

import (
	"strings"
	"testing"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/halveit"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/turn"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
	"github.com/sj14/darts-o-mat/internal/server/service"
)

func TestHalveItBoardTargets(t *testing.T) {
	t.Parallel()
	for round := 1; round <= halveit.Rounds; round++ {
		v := service.GameView{State: halveit.State{State: turn.State{Round: round}}}
		goals := boardTargetsOf(v, progressOf(v))
		target := halveit.TargetForRound(round)
		for _, field := range boardFields {
			highlighted := false
			for _, goal := range goals {
				if goal.Number == field.Number && (goal.Segment == dartboard.NoSegment || goal.Segment == field.Segment) {
					highlighted = true
				}
			}
			if hit := target.Hit(throw.Dart{Number: field.Number, Segment: field.Segment}); highlighted != hit {
				t.Errorf("round %d, %d %s: highlight %v, scores %v", round, field.Number, field.Segment, highlighted, hit)
			}
		}
		if round == 8 && dimPath(goals) != circlePath(dartboard.DoubleOuterRadius)+circlePath(dartboard.BullRadius) {
			t.Error("bull round must illuminate both bulls without overlapping holes in the mask")
		}
		p := progressOf(v)
		p.BullingOff = true
		if len(boardTargetsOf(v, p)) != 0 {
			t.Error("targets highlighted during bull-off")
		}
	}
}

func TestHalveItPenaltyInHistory(t *testing.T) {
	t.Parallel()
	g := game.Game{Settings: service.DefaultSettings(game.ModeHalveIt), Participants: []game.Participant{{PlayerID: 1}}}
	miss := throw.Dart{Segment: dartboard.Miss}
	st, err := g.Play([]throw.Dart{{Number: 20, Segment: dartboard.Triple}, miss, miss, miss, miss, miss})
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if err := GameHistory(t.Context(), service.GameView{Game: g, State: st}, 0).Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{T(t.Context()).ScoreHalved(), "+60", ">30<", ">16<"} {
		if !strings.Contains(out.String(), text) {
			t.Errorf("history missing %q", text)
		}
	}
}
