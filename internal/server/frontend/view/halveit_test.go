package view

import (
	"strings"
	"testing"
	"time"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/segmenttraining"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/turn"
	"github.com/sj14/darts-o-mat/internal/server/domain/stats"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
	"github.com/sj14/darts-o-mat/internal/server/service"
)

func TestHalveItBoardTargets(t *testing.T) {
	t.Parallel()
	for round := 1; round <= segmenttraining.HalveItRounds; round++ {
		v := service.GameView{State: segmenttraining.State{State: turn.State{Round: round, CurrentPlayerID: new(int64(1))}, Players: []segmenttraining.PlayerState{{PlayerID: 1, Target: segmenttraining.HalveItTargets()[round-1]}}}}
		goals := boardTargetsOf(v, progressOf(v))
		target := segmenttraining.HalveItTargets()[round-1]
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
	g := game.Game{Settings: game.Settings{Mode: game.ModeSegmentTraining, Rules: new(segmenttraining.HalveItSettings())}.WithDefaults(), Participants: []game.Participant{{PlayerID: 1}}}
	miss := throw.Dart{Segment: dartboard.Miss}
	st, err := g.Play([]throw.Dart{{Number: 20, Segment: dartboard.Triple}, miss, miss, miss, miss, miss})
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if err := GameHistory(t.Context(), service.GameView{Game: g, State: st}, 0).Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{T(t.Context()).ScoreHalved(), "+60", ">30<", targetName(T(t.Context()), segmenttraining.Target{Number: 16})} {
		if !strings.Contains(out.String(), text) {
			t.Errorf("history missing %q", text)
		}
	}
}

func TestHalveItHidesBestLeg(t *testing.T) {
	t.Parallel()
	for _, discipline := range []game.Discipline{game.TrainingHalveIt, game.TrainingShanghai, game.StandardDiscipline} {
		var out strings.Builder
		texts := T(t.Context())
		component := targetStats(texts, stats.TargetStats{}, stats.Filter{Mode: game.ModeSegmentTraining, Discipline: discipline})
		if err := component.Render(t.Context(), &out); err != nil {
			t.Fatal(err)
		}
		if got, want := strings.Contains(out.String(), texts.BestLeg()), discipline != game.TrainingHalveIt; got != want {
			t.Errorf("discipline %q: best leg shown %v, want %v", discipline, got, want)
		}
	}
}

func TestHalveItPresetHasNoSequenceEditor(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	model := HomeModel{Mode: game.ModeSegmentTraining, Settings: game.Settings{Mode: game.ModeSegmentTraining, Rules: new(segmenttraining.HalveItSettings())}}
	if err := trainingForm(T(t.Context()), model).Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	html := out.String()
	if !strings.Contains(html, `name="hits" value="halve-it"`) || !strings.Contains(html, T(t.Context()).HalveItRules()) {
		t.Fatal("preset missing rules or submitted preset identifier")
	}
	for _, field := range []string{`name="first"`, `name="last"`, `name="after_hits"`, `name="order"`} {
		if strings.Contains(html, field) {
			t.Errorf("fixed preset exposes %s", field)
		}
	}
}

// The badge of an open game shows the limit it is played with: a Halve-It leg ends
// after eight rounds, whatever round limit the game stores.
func TestHalveItLobbyBadge(t *testing.T) {
	t.Parallel()
	settings := game.Settings{Mode: game.ModeSegmentTraining, Rules: new(segmenttraining.HalveItSettings()), RoundLimit: 50}
	lobby := service.OpenLobby{ID: 42, Settings: settings, Seats: 2, CreatedAt: time.Now()}
	var out strings.Builder
	if err := lobbyRow(t.Context(), lobby, nil).Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	texts := T(t.Context())
	if !strings.Contains(out.String(), texts.MaxRounds(segmenttraining.HalveItRounds)) {
		t.Errorf("lobby row missing the eight-round badge: %s", out.String())
	}
	if strings.Contains(out.String(), texts.MaxRounds(50)) {
		t.Error("lobby row shows the stored round limit instead of the played one")
	}
}
