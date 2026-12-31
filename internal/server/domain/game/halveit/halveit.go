// Package halveit scores eight rounds of targets, halving a player's total after
// a visit without a hit. Odd totals are rounded up.
package halveit

import (
	"cmp"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/turn"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
)

const Rounds = 8

type Settings struct{}

func (Settings) Validate() error { return nil }

// Target is a whole number, either bull, or any double or triple (Number zero).
type Target struct {
	Number  uint8             `json:"number"`
	Segment dartboard.Segment `json:"segment"`
}

func TargetForRound(round int) Target {
	switch round {
	case 1:
		return Target{Number: 20}
	case 2:
		return Target{Number: 16}
	case 3:
		return Target{Segment: dartboard.Double}
	case 4:
		return Target{Number: 17}
	case 5:
		return Target{Segment: dartboard.Triple}
	case 6:
		return Target{Number: 18}
	case 7:
		return Target{Number: 19}
	case 8:
		return Target{Number: dartboard.BullNumber}
	}
	return Target{}
}

func (t Target) Hit(d throw.Dart) bool {
	if d.Score() == 0 {
		return false
	}
	if t.Number != 0 {
		return d.Number == t.Number
	}
	if t.Segment == dartboard.Double {
		return d.Segment == dartboard.Double || d.Segment == dartboard.Bullseye
	}
	return t.Segment == dartboard.Triple && d.Segment == dartboard.Triple
}

type Stats struct {
	Darts   int     `json:"darts"`
	Hits    int     `json:"hits"`
	HitRate float64 `json:"hit_rate"`
}

type PlayerState struct {
	PlayerID int64 `json:"player_id"`
	Points   int   `json:"points"`
	turn.Record
	Stats Stats `json:"stats"`
}

type Turn struct {
	turn.Visit
	Target Target `json:"target"`
	Points int    `json:"points"` // points added by this visit, before any penalty
	Total  int    `json:"total"`
	Halved bool   `json:"halved"`
}

type State struct {
	turn.State
	Players []PlayerState `json:"players"`
	Turns   []Turn        `json:"turns"`
	hits    map[int64]bool
}

func (s State) TurnCount() int { return len(s.Turns) }

// Hit reports whether a logged dart scored on its round's target.
func (s State) Hit(id int64) (hit, ok bool) {
	hit, ok = s.hits[id]
	return hit, ok
}

func (s State) Player(id int64) (PlayerState, bool) {
	for _, p := range s.Players {
		if p.PlayerID == id {
			return p, true
		}
	}
	return PlayerState{}, false
}

func PlayLog(s Settings, playerIDs []int64, log turn.Log) (State, error) {
	st := State{Turns: []Turn{}, hits: make(map[int64]bool)}
	for _, id := range playerIDs {
		st.Players = append(st.Players, PlayerState{PlayerID: id})
	}
	// All eight targets are always played, regardless of the general round limit.
	log.RoundLimit = Rounds
	t := log.Turn(len(playerIDs))
	t.OnLegStart = func() {
		for i := range st.Players {
			st.Players[i].Points = 0
		}
	}
	t.OnRoundLimit = func() int {
		return t.Leader(func(a, b int) int { return cmp.Compare(st.Players[b].Points, st.Players[a].Points) })
	}
	t.OnTurnEnd = func() {
		p := &st.Players[t.Player]
		var visit *Turn
		if t.Dart > 0 {
			visit = &st.Turns[len(st.Turns)-1]
		}
		if visit == nil || visit.Points == 0 {
			p.Points = (p.Points + 1) / 2
			if visit != nil {
				visit.Halved = true
			}
		}
		if visit != nil {
			visit.Total = p.Points
		}
	}
	err := log.Replay(t, func(d throw.Dart) {
		p := &st.Players[t.Player]
		visit := turn.RecordDart(t, &st.Turns, p.PlayerID, d)
		visit.Target = TargetForRound(t.Round)
		hit := visit.Target.Hit(d)
		st.hits[d.ID] = hit
		p.Stats.Darts++
		if hit {
			points := int(d.Score())
			p.Points += points
			visit.Points += points
			p.Stats.Hits++
		}
		visit.Total = p.Points
		t.Advance()
	})
	if err != nil {
		return State{}, err
	}
	for i := range st.Players {
		p := &st.Players[i]
		p.Record = t.Records[i]
		if p.Stats.Darts > 0 {
			p.Stats.HitRate = float64(p.Stats.Hits) / float64(p.Stats.Darts)
		}
	}
	st.State = t.State(playerIDs)
	return st, nil
}

// Aim scores on the current target; the double round prefers D20 to the smaller bullseye.
func Aim(st State) throw.Dart {
	target := TargetForRound(st.Round)
	if target.Number == dartboard.BullNumber {
		return throw.Dart{Number: dartboard.BullNumber, Segment: dartboard.Bullseye}
	}
	if target.Number == 0 {
		return throw.Dart{Number: 20, Segment: target.Segment}
	}
	return throw.Dart{Number: target.Number, Segment: dartboard.Triple}
}
