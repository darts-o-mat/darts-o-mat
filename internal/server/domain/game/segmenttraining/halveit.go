package segmenttraining

import "github.com/sj14/darts-o-mat/internal/common/dartboard"

const HalveItRounds = 8

func HalveItSettings() Settings {
	return Settings{HalveIt: true}
}

// HalveItTargets returns the fixed route. A fresh slice keeps callers from changing it.
func HalveItTargets() []Target {
	return []Target{
		{Number: 20}, {Number: 16}, {Segment: dartboard.Double},
		{Number: 17}, {Segment: dartboard.Triple}, {Number: 18},
		{Number: 19}, {Number: dartboard.BullNumber},
	}
}
