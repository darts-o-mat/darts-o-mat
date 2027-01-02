package view

import (
	"strconv"

	"github.com/sj14/darts-o-mat/internal/server/domain/game/segmenttraining"
	"github.com/sj14/darts-o-mat/internal/server/service"
	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
)

func halveItVisitValue(t Texts, visit segmenttraining.Turn) string {
	if visit.Halved {
		return t.ScoreHalved()
	}
	return "+" + strconv.Itoa(visit.Points)
}

// The full route stays visible so players can see the next challenge as well.
func halveItTargets(t Texts, v service.GameView, p progress) m.Component {
	st, ok := v.State.(segmenttraining.State)
	if !ok || !isHalveIt(v.Game.Rules) || p.BullingOff {
		return m.Fragment()
	}
	var rounds []m.Component
	for i, target := range segmenttraining.HalveItTargets() {
		round := i + 1
		current := p.running() && round == st.Round
		rounds = append(rounds, h.Span{
			Class: h.Classes("rounded-lg px-2 py-1 text-sm font-semibold", h.ClassIf(current, "bg-board-green text-board-cream"), h.ClassIf(!current, "bg-white/5 text-white/50")),
			Text:  targetName(t, target),
			Aria:  &h.Aria{Current: strconv.FormatBool(current)},
		})
	}
	return h.Div{Class: "mt-3"}.With(
		h.Div{Class: labelClass, Text: t.Target()},
		h.Div{Class: "flex flex-wrap gap-1"}.With(rounds...),
	)
}
