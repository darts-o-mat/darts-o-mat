package view

import (
	"context"
	"strconv"

	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/segmenttraining"
	"github.com/sj14/darts-o-mat/internal/server/service"
	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
	"github.com/sj14/htmlements/htmx"
)

func standardTraining(r segmenttraining.Settings) bool {
	defaults := rulesOf[segmenttraining.Settings](service.DefaultSettings(game.ModeSegmentTraining))
	r.First, r.Last = r.Start(), r.End()
	defaults.First, defaults.Last = defaults.Start(), defaults.End()
	return r == defaults
}

func trainingForm(t Texts, model HomeModel) m.Component {
	r := rulesOf[segmenttraining.Settings](model.Settings)
	selected := "custom"
	switch {
	case r.HalveIt:
		selected = "halve-it"
	case r.Shanghai:
		selected = "shanghai"
	case r.IsClock():
		selected = "around-the-clock"
	case standardTraining(r):
		selected = "segment"
	}
	if model.CustomTraining && !r.HalveIt {
		selected = "custom"
	}
	preset := func(key, label string) h.A {
		link := modeLink("/?mode=segment_training&preset="+key, "#training")
		// Only replace the training rules; keep the rest of the form intact.
		link.Class = h.Classes(btnSecondary, btnSmall)
		if key == selected {
			link.Class = h.Classes(btnPrimary, btnSmall)
			link.Aria = &h.Aria{Current: "true"}
		}
		link.Text = label
		return link
	}
	help := ruleHelp(t, t.TrainingRules(), t.TrainingHint())
	if r.HalveIt {
		help = ruleHelp(t, t.HalveItRules(), t.HalveItExample(), t.RoundLimitHint())
	}
	if r.Shanghai {
		help = ruleHelp(t, t.ShanghaiRules())
	}
	return h.Div{ID: "training", Class: "flex flex-col gap-4"}.With(
		fieldset(t.TrainingPresets(), chips(
			preset("segment", t.SegmentTraining()),
			preset("around-the-clock", t.AroundTheClock()),
			preset("shanghai", t.Shanghai()),
			preset("halve-it", t.HalveIt()),
			preset("custom", t.CustomPreset()),
		)),
		h.Div{Ext: htmx.Attrs{Get: "/training/goal", Trigger: "change from:closest form, load", Include: "closest form", Sync: "this:replace"}, Aria: &h.Aria{Live: "polite"}}.With(TrainingGoal(r, model.Settings.WithDefaults().RoundLimit)),
		help,
		m.If(r.HalveIt, h.Input{Type: h.InputHidden, Name: "hits", Value: new("halve-it")}),
		m.If(!r.HalveIt, h.Details{Open: selected == "custom", Class: "rounded-xl bg-white/5 p-4"}.With(
			h.Summary{Class: "cursor-pointer font-semibold", Text: t.CustomTraining()},
			h.Div{Class: "mt-4 flex flex-col gap-4"}.With(trainingRules(t, r)),
		)),
	)
}

func trainingRules(t Texts, r segmenttraining.Settings) m.Component {
	if r.Shanghai {
		return m.Fragment(
			h.Input{Type: h.InputHidden, Name: "hits", Value: new("shanghai")},
			trainingRange(t, r),
		)
	}
	target := func(name string, checked bool, label string) h.Label {
		return checkboxLabel("training-"+name, name, "on", checked, h.Text(label))
	}
	return m.Fragment(
		fieldset(t.TargetFields(), h.Div{Class: "flex flex-wrap gap-4"}.With(
			target("inner", r.Inner, t.Inner()),
			target("outer", r.Outer, t.Outer()),
			target("single", r.Single, t.Single()),
			target("double", r.Double, t.Double()),
			target("triple", r.Triple, t.Triple()),
			target("any", r.Any, t.AnyField()),
			target("bull", r.Bull, t.Bull()),
		)),
		fieldset(t.TrainingWinCondition(),
			chips(
				m.For(hitOptions, func(option filterOption) h.Label {
					return choice("hits", option.Value, option.Label, r.HasHitGoal() && option.Value == strconv.Itoa(r.Hits))
				}),
				choice("hits", "all", t.TrainingAll(), r.AllTargets),
				choice("hits", "sequence", t.TrainingFinishSequence(), r.FinishSequence),
			),
			h.P{Class: h.Classes(hintClass, "hidden group-has-[input[value=sequence]:checked]/start:block"), Text: t.TrainingSequenceRequirements()},
		),
		trainingOptions(t, r),
	)
}

func trainingRange(t Texts, r segmenttraining.Settings) h.Fieldset {
	number := func(name string, value int, label string) h.Input {
		return h.Input{
			Type: h.InputNumber, Name: name, Min: "1", Max: "20", Required: true,
			Value: new(strconv.Itoa(value)), Aria: &h.Aria{Label: label}, Class: inputClass,
		}
	}
	return fieldset(t.TrainingRange(), h.Div{Class: "grid grid-cols-2 gap-3"}.With(
		number("first", r.Start(), t.TrainingStart()),
		number("last", r.End(), t.TrainingEnd()),
	))
}

func trainingChangeChoice(t Texts, selected int) h.Select {
	options := make([]m.Component, segmenttraining.MaxHits+1)
	for steps := range options {
		options[steps] = h.Option{Value: new(strconv.Itoa(steps)), Selected: steps == selected, Text: trainingChangeLabel(t, steps)}
	}
	return h.Select{Name: "after_hits", Class: inputClass, Aria: &h.Aria{Label: t.TrainingChange()}}.With(options...)
}

func trainingOptions(t Texts, r segmenttraining.Settings) m.Component {
	return m.Fragment(
		trainingRange(t, r),
		fieldset(t.TrainingOrder(), chips(m.For(trainingOrders(t, ""), func(o filterOption) h.Label {
			return choice("order", o.Value, o.Label, r.Order == o.Value)
		}))),
		checkboxLabel("training-personal", "personal", "on", r.Personal, h.Text(t.TrainingPersonal())),
		fieldset(t.TrainingChange(), trainingChangeChoice(t, r.AfterHits)),
		h.Div{}.With(
			checkboxLabel("training-skips", "multiplier_skips", "on", r.MultiplierSkips, h.Text(t.FilterSkips())),
			h.Div{ID: "training-skips-hint", Aria: &h.Aria{Live: "polite"}}.With(trainingSkipsHint(t, r)),
			m.If(r.CanSkip(), h.Noscript{}.With(h.P{Class: hintClass, Text: t.TrainingSkipsUnavailable()})),
		),
	)
}

// TrainingPreview updates the goal and the skip hint without resetting the form controls.
func TrainingPreview(r segmenttraining.Settings, roundLimit int) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		if r.PointsScoring() {
			return TrainingGoal(r, roundLimit)
		}
		return m.Fragment(
			TrainingGoal(r, roundLimit),
			h.Div{ID: "training-skips-hint", Ext: htmx.Attrs{SwapOOB: "innerHTML"}}.With(trainingSkipsHint(T(ctx), r)),
		)
	})
}

func trainingSkipsHint(t Texts, r segmenttraining.Settings) h.P {
	text := t.TrainingSkipsUnavailable()
	if r.CanSkip() {
		text = t.TrainingSkips()
	}
	return h.P{Class: hintClass, Text: text}
}

// TrainingGoal previews the goal using the same rules as the replay.
func TrainingGoal(r segmenttraining.Settings, roundLimit int) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		if r.Validate() != nil {
			return m.Fragment()
		}
		text := trainingDetails(t, &r)
		switch {
		case standardTraining(r):
			text = t.TrainingDefault()
		case r.IsClock() && r.Bull && !r.MultiplierSkips:
			text = t.TrainingClock()
		case r.HalveIt:
			text = t.HalveIt() + " · " + t.HalveItDescription()
		case r.Shanghai:
			text = t.Shanghai() + " · " + text + " · " + t.LimitShanghai()
		}
		summary := h.P{Class: "text-sm text-white/80", Text: text}
		if !r.AllTargets {
			return m.Fragment(summary, m.If(r.FinishSequence && r.Bull && r.MultiplierSkips, h.P{Class: hintClass, Text: t.TrainingBullFinish()}))
		}
		count := r.Goal()
		return m.Fragment(summary,
			h.P{Class: "font-semibold", Text: t.TrainingGoalCount(count)},
			h.P{Class: "text-sm text-white/70", Text: t.TrainingGoalScoring()},
			m.If(r.AfterHits == 0 && count > roundLimit, h.P{Class: "mt-2 text-sm text-amber-300", Text: t.TrainingGoalLimit(roundLimit)}),
		)
	})
}
