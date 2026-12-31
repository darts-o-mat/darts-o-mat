package halveit

import (
	"errors"
	"testing"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/turn"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
)

func replay(t *testing.T, log turn.Log) State {
	t.Helper()
	st, err := PlayLog(Settings{}, log.PlayerIDs, log)
	if err != nil {
		t.Fatal(err)
	}
	return st
}

func TestTargets(t *testing.T) {
	t.Parallel()
	tests := []struct {
		round int
		dart  throw.Dart
		hit   bool
	}{
		{1, throw.Dart{Number: 20, Segment: dartboard.Triple}, true},
		{1, throw.Dart{Number: 20, Segment: dartboard.Inner}, true},
		{1, throw.Dart{Number: 20, Segment: dartboard.Miss}, false},
		{1, throw.Dart{Number: 19, Segment: dartboard.Triple}, false},
		{2, throw.Dart{Number: 16, Segment: dartboard.Double}, true},
		{3, throw.Dart{Number: 1, Segment: dartboard.Double}, true},
		{3, throw.Dart{Number: 25, Segment: dartboard.Bullseye}, true},
		{3, throw.Dart{Number: 25, Segment: dartboard.Bull}, false},
		{3, throw.Dart{Number: 20, Segment: dartboard.Triple}, false},
		{4, throw.Dart{Number: 17, Segment: dartboard.Single}, true},
		{5, throw.Dart{Number: 3, Segment: dartboard.Triple}, true},
		{5, throw.Dart{Number: 20, Segment: dartboard.Double}, false},
		{6, throw.Dart{Number: 18, Segment: dartboard.Outer}, true},
		{7, throw.Dart{Number: 19, Segment: dartboard.Single}, true},
		{8, throw.Dart{Number: 25, Segment: dartboard.Bull}, true},
		{8, throw.Dart{Number: 25, Segment: dartboard.Bullseye}, true},
		{8, throw.Dart{Number: 20, Segment: dartboard.Double}, false},
	}
	for _, tt := range tests {
		if got := TargetForRound(tt.round).Hit(tt.dart); got != tt.hit {
			t.Errorf("round %d, %v: hit %v, want %v", tt.round, tt.dart, got, tt.hit)
		}
	}
	for round := 1; round <= Rounds; round++ {
		st := State{State: turn.State{Round: round}}
		if d := Aim(st); d.Validate() != nil || !TargetForRound(round).Hit(d) {
			t.Errorf("round %d: invalid aim %v", round, d)
		}
	}
}

// A full solo leg includes wrong-number darts, any double/triple, both bulls,
// a halved total, and a finish after exactly eight visits.
func TestEightRounds(t *testing.T) {
	t.Parallel()
	miss := throw.Dart{Segment: dartboard.Miss}
	darts := []throw.Dart{
		{Number: 20, Segment: dartboard.Triple}, {Number: 20, Segment: dartboard.Single}, miss, // 80
		{Number: 16, Segment: dartboard.Double}, miss, miss, // 112
		{Number: 25, Segment: dartboard.Bullseye}, {Number: 1, Segment: dartboard.Double}, miss, // 164
		{Number: 17, Segment: dartboard.Single}, miss, miss, // 181
		{Number: 3, Segment: dartboard.Triple}, {Number: 19, Segment: dartboard.Single}, miss, // 190
		{Number: 18, Segment: dartboard.Single}, miss, miss, // 208
		miss, miss, miss, // 104
		{Number: 25, Segment: dartboard.Bull}, {Number: 25, Segment: dartboard.Bullseye}, miss, // 179
	}
	log := turn.Log{PlayerIDs: []int64{1}, Entries: darts[:23], RoundLimit: 5}
	before := replay(t, log)
	if before.GameOver || before.Round != 8 {
		t.Fatalf("ended before all eight rounds: %+v", before.State)
	}
	log.Entries = darts
	st := replay(t, log)
	if !st.GameOver || st.WinnerID == nil || *st.WinnerID != 1 || st.Players[0].Points != 179 {
		t.Fatalf("final state: %+v", st)
	}
	p := st.Players[0]
	if p.Stats.Darts != 24 || p.Stats.Hits != 10 || p.Stats.HitRate != 10.0/24 {
		t.Errorf("stats: %+v", p.Stats)
	}
	totals := []int{80, 112, 164, 181, 190, 208, 104, 179}
	for i, v := range st.Turns {
		if !v.Complete || v.Total != totals[i] || v.Halved != (i == 6) {
			t.Errorf("visit %d: %+v", i+1, v)
		}
	}
	log.Entries = append(darts, miss)
	if _, err := PlayLog(Settings{}, log.PlayerIDs, log); !errors.Is(err, turn.ErrGameOver) {
		t.Errorf("extra dart: %v", err)
	}
}

func TestPenaltyAtEveryTurnEnd(t *testing.T) {
	t.Parallel()
	miss := throw.Dart{Segment: dartboard.Miss}
	// Round one: 60, then rounds two and three missed: 30 and 15.
	prefix := []throw.Dart{{Number: 20, Segment: dartboard.Triple}, miss, miss, miss, miss, miss, miss, miss, miss}
	for _, tc := range []struct {
		name  string
		end   []throw.Dart
		visit bool
	}{
		{"third dart", []throw.Dart{miss, miss, miss}, true},
		{"early takeout", []throw.Dart{miss, {Takeout: true}}, true},
		{"partial timeout", []throw.Dart{miss, {Skip: true, PlayerID: 1}}, true},
		{"empty timeout", []throw.Dart{{Takeout: true}, {Skip: true, PlayerID: 1}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			entries := append(append([]throw.Dart{}, prefix...), tc.end...)
			log := turn.Log{PlayerIDs: []int64{1}, Entries: entries, WaitForTakeout: true}
			st := replay(t, log)
			if got := st.Players[0].Points; got != 8 {
				t.Errorf("15 halved = %d, want 8", got)
			}
			if tc.visit {
				v := st.Turns[len(st.Turns)-1]
				if !v.Halved || !v.Complete || v.Total != 8 {
					t.Errorf("penalty visit: %+v", v)
				}
			}
			log.Entries = append(entries, throw.Dart{Takeout: true})
			if got := replay(t, log).Players[0].Points; got != 8 {
				t.Errorf("takeout halves a second time: %d", got)
			}
		})
	}
	log := turn.Log{PlayerIDs: []int64{1}, Entries: append(prefix, miss, miss)}
	if got := replay(t, log).Players[0].Points; got != 15 {
		t.Errorf("penalty before turn ended: %d", got)
	}
}

func TestWinnerAndLegReset(t *testing.T) {
	t.Parallel()
	for _, wait := range []bool{false, true} {
		log := turn.Log{PlayerIDs: []int64{1, 2}, Legs: 2, WaitForTakeout: wait}
		for round := 1; round <= Rounds; round++ {
			for player := range 2 {
				d := throw.Dart{Segment: dartboard.Miss}
				if round == 8 && player == 0 {
					d = throw.Dart{Number: 25, Segment: dartboard.Bull}
				}
				log.Entries = append(log.Entries, d, throw.Dart{Segment: dartboard.Miss}, throw.Dart{Segment: dartboard.Miss})
			}
		}
		st := replay(t, log)
		if st.Players[0].Legs != 1 || st.GameOver {
			t.Fatalf("leader did not win: %+v", st)
		}
		if wait {
			if !st.LegOver || st.LegWinner == nil || *st.LegWinner != 1 || st.Players[0].Points != 25 {
				t.Fatalf("waiting finish: %+v", st)
			}
			log.Entries = append(log.Entries, throw.Dart{Takeout: true})
			st = replay(t, log)
		}
		if st.Round != 1 || st.Leg != 2 || *st.CurrentPlayerID != 2 || st.Players[0].Points != 0 {
			t.Fatalf("new leg: %+v", st)
		}
	}
	// A tied leg uses the project's common rule: the later thrower wins.
	log := turn.Log{PlayerIDs: []int64{1, 2}}
	for range Rounds * 2 * 3 {
		log.Entries = append(log.Entries, throw.Dart{Segment: dartboard.Miss})
	}
	st := replay(t, log)
	if st.WinnerID == nil || *st.WinnerID != 2 {
		t.Fatalf("tie: %+v", st.State)
	}
}

func TestLeavingDoesNotRepeatPenaltyWhileWaiting(t *testing.T) {
	t.Parallel()
	miss := throw.Dart{Segment: dartboard.Miss}
	log := turn.Log{PlayerIDs: []int64{1, 2, 3}, WaitForTakeout: true}
	// Everyone finishes the first round, then player one misses round two.
	log.Entries = append(log.Entries, throw.Dart{Number: 20, Segment: dartboard.Triple}, miss, miss)
	for range 9 {
		log.Entries = append(log.Entries, miss)
	}
	log.Entries = append(log.Entries, throw.Dart{Leave: true, PlayerID: 2})
	st := replay(t, log)
	if st.Players[0].Points != 30 || !st.WaitingForTakeout || !st.Players[1].Left {
		t.Fatalf("leaving repeated the penalty or cleared the board: %+v", st)
	}
	log.Entries = append(log.Entries, throw.Dart{Takeout: true})
	st = replay(t, log)
	if st.CurrentPlayerID == nil || *st.CurrentPlayerID != 3 || st.Players[0].Points != 30 {
		t.Fatalf("takeout after leaving: %+v", st)
	}
}

func TestBullOffAndUndo(t *testing.T) {
	t.Parallel()
	log := turn.Log{PlayerIDs: []int64{1, 2}, BullOff: true, Entries: []throw.Dart{
		{ID: 1, Number: 25, Segment: dartboard.Bull}, {ID: 2, Number: 25, Segment: dartboard.Bullseye},
		{ID: 3, Number: 20, Segment: dartboard.Triple}, {ID: 4, Segment: dartboard.Miss}, {ID: 5, Segment: dartboard.Miss},
		{ID: 6, Segment: dartboard.Miss}, {ID: 7, Segment: dartboard.Miss}, {ID: 8, Segment: dartboard.Miss},
		{ID: 9, Segment: dartboard.Miss}, {ID: 10, Segment: dartboard.Miss}, {ID: 11, Segment: dartboard.Miss},
	}}
	st := replay(t, log)
	if st.Players[1].Points != 30 || st.Players[1].Stats.Darts != 6 {
		t.Fatalf("bull-off or halving: %+v", st)
	}
	if _, ok := st.Hit(2); ok {
		t.Error("bull-off counted as a target attempt")
	}
	log.Entries = log.Entries[:10]
	st = replay(t, log)
	if st.Players[1].Points != 60 || st.Turns[2].Complete || st.Turns[2].Halved {
		t.Fatalf("undo did not restore score: %+v", st)
	}
	log.Entries[8] = throw.Dart{ID: 9, Number: 16, Segment: dartboard.Double}
	log.Entries = append(log.Entries, throw.Dart{ID: 11, Segment: dartboard.Miss})
	st = replay(t, log)
	if st.Players[1].Points != 92 || st.Turns[2].Halved {
		t.Fatalf("correction did not replace penalty: %+v", st)
	}
}
