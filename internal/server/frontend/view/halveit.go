package view

import (
	"strconv"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/halveit"
	"github.com/sj14/darts-o-mat/internal/server/service"
	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
)

func halveItTargetName(t Texts, target halveit.Target) string {
	if target.Number != 0 {
		return targetLabel(t, target.Number)
	}
	if target.Segment == dartboard.Double {
		return t.AnyDouble()
	}
	return t.AnyTriple()
}

func halveItVisitValue(t Texts, visit halveit.Turn) string {
	if visit.Halved {
		return t.ScoreHalved()
	}
	return "+" + strconv.Itoa(visit.Points)
}

// The full route stays visible so players can see the next challenge as well.
func halveItTargets(t Texts, v service.GameView, p progress) m.Component {
	st, ok := v.State.(halveit.State)
	if !ok || p.BullingOff {
		return m.Fragment()
	}
	var rounds []m.Component
	for round := 1; round <= halveit.Rounds; round++ {
		current := p.running() && round == st.Round
		rounds = append(rounds, h.Span{
			Class: h.Classes("rounded-lg px-2 py-1 text-sm font-semibold", h.ClassIf(current, "bg-board-green text-board-cream"), h.ClassIf(!current, "bg-white/5 text-white/50")),
			Text:  halveItTargetName(t, halveit.TargetForRound(round)),
			Aria:  &h.Aria{Current: strconv.FormatBool(current)},
		})
	}
	return h.Div{Class: "mt-3"}.With(
		h.Div{Class: labelClass, Text: t.Target()},
		h.Div{Class: "flex flex-wrap gap-1"}.With(rounds...),
	)
}
