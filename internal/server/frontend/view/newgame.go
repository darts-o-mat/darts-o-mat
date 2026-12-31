package view

import (
	"context"
	"strconv"
	"strings"

	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/cricket"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/x01"
	"github.com/sj14/darts-o-mat/internal/server/domain/player"
	"github.com/sj14/darts-o-mat/internal/server/domain/tournament"
	"github.com/sj14/darts-o-mat/internal/server/service"
	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
	"github.com/sj14/htmlements/htmx"
)

func fieldset(label string, fields ...m.Component) h.Fieldset {
	return h.Fieldset{}.With(h.Legend{Class: labelClass, Text: label}).With(fields...)
}

func chips(children ...m.Component) h.Div {
	return h.Div{Class: "flex flex-wrap gap-2"}.With(children...)
}

func numberChoices(name string, values []int, selected int) m.Component {
	return m.For(values, func(n int) h.Label {
		value := strconv.Itoa(n)
		return choice(name, value, value, selected == n)
	})
}

// Mode and preset links replace just the start form, with full navigation as fallback.
func modeLink(url, target string) h.A {
	return h.A{Href: url, Ext: htmx.Attrs{
		Get: url, Target: target, Select: target, Swap: htmx.OuterHTML, PushURL: "true",
	}}
}

func modeTile(mode, selected game.Mode, title, description, symbol string) h.A {
	link := modeLink("/?mode="+string(mode), "#new-game")
	colors := "border-white/10 bg-pub-800 hover:border-white/30"
	if mode == selected {
		colors = "border-board-green bg-board-green/15 [--glow-color:var(--color-board-green)] animate-glow"
		link.Aria = &h.Aria{Current: "true"}
	}
	link.Class = h.Classes("group relative block rounded-2xl border p-4 transition-colors", colors)
	return link.With(
		h.Div{Class: "pointer-events-none absolute right-3 bottom-1 font-display text-6xl leading-none font-extrabold text-white/5 transition-colors group-hover:text-white/10", Text: symbol},
		h.Div{Class: "font-display text-3xl font-extrabold uppercase", Text: title},
		h.Div{Class: "mt-1 text-sm text-white/60", Text: description},
	)
}

func newGame(model HomeModel) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		return h.Div{ID: "new-game"}.With(
			panelSection("flex flex-col gap-5").With(
				h.H2{Class: "font-display text-4xl font-extrabold uppercase tracking-wide text-board-cream", Text: t.NewGame()},
				h.Div{Class: "grid gap-3 sm:grid-cols-2"}.With(
					modeTile(game.ModeX01, model.Mode, "X01", t.X01Description(), "501"),
					modeTile(game.ModeSegmentTraining, model.Mode, t.TargetTraining(), t.SegmentTrainingDescription(), "T20"),
					modeTile(game.ModeCricket, model.Mode, t.Cricket(), t.CricketDescription(), t.CricketFifteenToTwenty()),
					modeTile(game.ModeHalveIt, model.Mode, t.HalveIt(), t.HalveItDescription(), "½"),
					modeTile(game.ModeFreeThrow, model.Mode, t.FreeThrow(), t.FreeThrowDescription(), "∞"),
				),
				startForm(t, model),
			),
		)
	})
}

func startForm(t Texts, model HomeModel) m.Component {
	s := model.Settings
	var title string
	var rules m.Component
	switch model.Mode {
	case game.ModeX01:
		title = "X01"
		r := rulesOf[x01.Settings](s)
		rules = m.Fragment(ruleHelp(t, t.X01Description(), t.SingleExample(), t.DoubleExample(), t.MasterExample()), h.Div{Class: "grid gap-5 sm:grid-cols-2"}.With(
			fieldset(t.StartScore(), chips(numberChoices("start_score", []int{301, 501, 701}, int(r.StartScore)))),
			fieldset(t.CheckOutWith(), chips(
				choice("out_mode", "single", outModeLabel(x01.OutModeSingle), r.OutMode == x01.OutModeSingle),
				choice("out_mode", "double", outModeLabel(x01.OutModeDouble), r.OutMode == x01.OutModeDouble),
				choice("out_mode", "master", outModeLabel(x01.OutModeMaster), r.OutMode == x01.OutModeMaster),
			)),
		))
	case game.ModeSegmentTraining:
		title = t.TargetTraining()
		rules = trainingForm(t, model)
	case game.ModeCricket:
		title = t.Cricket()
		r := rulesOf[cricket.Settings](s)
		rules = m.Fragment(
			ruleHelp(t, t.CricketRules(), t.CricketExample(), t.CricketNumbersHint()),
			fieldset(t.CricketVariant(), chips(m.For([]cricket.Variant{cricket.VariantStandard, cricket.VariantCutThroat}, func(v cricket.Variant) h.Label {
				return choice("variant", textValue(v), cricketVariantName(t, v), r.Variant == v)
			})), cricketHints(t.CricketVariantHint(), t.CutThroatHint())),
			fieldset(t.CricketNumbers(), chips(
				choice("from_ten", "", cricketNumbersName(t, false)+" + "+t.Bull(), !r.FromTen),
				choice("from_ten", "yes", cricketNumbersName(t, true)+" + "+t.Bull()+" (Tactics)", r.FromTen),
			)),
		)
	case game.ModeHalveIt:
		title = t.HalveIt()
		rules = ruleHelp(t, t.HalveItRules(), t.HalveItExample(), t.RoundLimitHint())
	case game.ModeFreeThrow:
		title = t.FreeThrow()
		rules = m.Fragment()
	default:
		return h.P{Class: "text-white/50", Text: t.ChooseMode()}
	}
	return h.Form{Method: h.MethodPost, Action: "/games", Class: "group/start flex flex-col gap-5"}.With(
		h.Input{Type: h.InputHidden, Name: "mode", Value: new(string(model.Mode))},
		rules,
		m.If(!model.Mode.NoWinner(), h.Div{Class: "group/format"}.With(fieldset(t.GameFormat(),
			chips(
				choice("format", "", t.SingleGame(), true),
				choice("format", "knockout", "🏆 "+t.Knockout(), false),
				choice("format", "round_robin", "🏆 "+t.RoundRobin(), false),
			),
			h.P{Class: h.Classes(hintClass, "hidden group-has-[:checked:not([value=''])]/format:block"), Text: t.TournamentHint(tournament.MinPlayers, tournament.MaxPlayers)},
		))),
		participants(t, model),
		boardChoice(t, model.Boards),
		m.If(!model.Mode.NoWinner(), legsChoice(t, s)),
		moreOptions(t, model),
		h.Div{}.With(h.Button{Type: h.ButtonSubmit, Class: h.Classes(btnPrimary, btnLarge), Text: t.StartMode(title)}),
	)
}

func ruleHelp(t Texts, paragraphs ...string) h.Details {
	return h.Details{}.With(h.Summary{Class: "cursor-pointer font-semibold text-board-cream", Text: t.Rules()}, m.For(paragraphs, func(text string) h.P { return h.P{Class: hintClass, Text: text} }))
}

func cricketHints(standard, cut string) m.Component {
	return m.Fragment(
		h.P{Class: h.Classes(hintClass, "group-has-[input[name=variant][value=cut-throat]:checked]/start:hidden"), Text: standard},
		h.P{Class: h.Classes(hintClass, "hidden group-has-[input[name=variant][value=cut-throat]:checked]/start:block"), Text: cut})
}

func settingsSummary(t Texts, s game.Settings, section string) h.Summary {
	title := t.MatchLength()
	if section == "options" {
		title = t.MoreOptions()
	}
	return h.Summary{Class: "cursor-pointer font-semibold"}.With(
		h.Text(title+" "),
		h.Span{
			Class: "ml-2 text-sm font-normal text-white/70",
			Aria:  &h.Aria{Live: "polite"},
			Ext:   htmx.Attrs{Get: "/games/summary?section=" + section, Trigger: "change from:closest details", Include: "closest details", Sync: "this:replace"},
		}.With(SettingsSummary(s, section)),
	)
}

func SettingsSummary(s game.Settings, section string) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		if section != "options" {
			return h.Text(t.LegsHint(s.Legs, s.Sets))
		}
		parts := []string{t.MaxRounds(s.RoundLimit)}
		if s.BullOff {
			parts = append(parts, t.BullOff())
		}
		if s.TurnSeconds > 0 {
			parts = append(parts, t.TurnTime(s.TurnSeconds))
		}
		return h.Text(strings.Join(parts, " · "))
	})
}

func legsChoice(t Texts, s game.Settings) h.Details {
	values := []int{1, 2, 3, 4, 5}
	return h.Details{}.With(settingsSummary(t, s, "length"), h.Div{Class: "mt-4 grid gap-5 sm:grid-cols-2"}.With(
		fieldset(t.LegsToWin(), chips(numberChoices("legs", values, s.Legs))),
		fieldset(t.SetsToWin(), chips(choice("sets", "1", t.NoSets(), s.Sets == 1), numberChoices("sets", values[1:], s.Sets))),
	))
}

// Keep the preselected board outside the collapsible options.
func boardChoice(t Texts, boards []service.BoardView) m.Component {
	if len(boards) == 0 {
		return m.Fragment()
	}
	selected := defaultBoard(boardsOfViews(boards))
	return h.Div{ID: "start-board", Ext: htmx.Attrs{Preserve: "true"}}.With(fieldset(t.Board(), chips(
		choice("board_id", "", t.NoBoard(), selected == 0),
		m.For(boards, func(b service.BoardView) h.Label {
			return choice("board_id", strconv.FormatInt(b.ID, 10), boardChoiceLabel(t, b), b.ID == selected)
		}),
	)))
}

// Show non-default settings immediately. Closed details still submit their fields.
func moreOptions(t Texts, model HomeModel) h.Details {
	s := model.Settings
	open := s.BullOff || s.TurnSeconds != 0 || s.RoundLimit != service.DefaultSettings(s.Mode).RoundLimit
	return h.Details{Open: open}.With(
		settingsSummary(t, s, "options"),
		h.Div{Class: "mt-5 flex flex-col gap-5"}.With(
			h.Div{Class: "grid gap-5 sm:grid-cols-2"}.With(
				m.If(!s.Mode.NoWinner(), fieldset(t.WhoStarts(),
					checkboxLabel("bull-off", "bull_off", "on", s.BullOff,
						h.Text(t.BullOff()+" "), h.Span{Class: "text-white/40", Text: t.BullOffOptionHint()},
					),
				)),
				h.Div{Class: "group/turn"}.With(fieldset(t.TurnLimit(),
					chips(
						choice("turn_seconds", "0", t.NoTurnLimit(), s.TurnSeconds == 0),
						m.For([]int{30, 60, 120, 300}, func(n int) h.Label {
							return choice("turn_seconds", strconv.Itoa(n), t.TurnTime(n), s.TurnSeconds == n)
						}),
					),
					h.P{Class: h.Classes(hintClass, "hidden group-has-[:checked:not([value='0'])]/turn:block"), Text: t.TurnLimitHint(game.MaxSkips)},
				)),
			),
			m.If(s.Mode != game.ModeHalveIt, fieldset(t.RoundLimit(),
				chips(numberChoices("round_limit", roundLimits, s.RoundLimit)),
				roundHint(t, s),
			)),
			m.If(s.Mode == game.ModeHalveIt, h.Input{Type: h.InputHidden, Name: "round_limit", Value: new(strconv.Itoa(s.RoundLimit))}),
		),
	)
}

func participants(t Texts, model HomeModel) m.Component {
	return m.Fragment(
		fieldset(t.Players(),
			h.Select{ID: "start-player", Ext: htmx.Attrs{Preserve: "true"}, Name: "player_id", Class: h.Classes(inputClass, "w-auto!"), Aria: &h.Aria{Label: t.Players()}}.With(
				m.For(model.Players, func(p player.Player) h.Option {
					return h.Option{Value: new(strconv.FormatInt(p.ID, 10)), Text: p.Name}
				}),
			),
			h.P{Class: hintClass, Text: t.FirstPlayerHint()},
		),
		m.If(!model.Mode.NoWinner(), h.Div{Class: "group/open"}.With(fieldset(t.Strangers(),
			checkboxLabel("open", "open", "on", false, h.Text(t.AllowStrangers())),
			h.Div{Class: "hidden group-has-[#open:checked]/open:block"}.With(
				h.Label{Class: "mt-2 flex flex-wrap items-center gap-3 px-2 text-sm text-white/70", Text: t.StrangerSeats()}.With(
					h.Input{Type: h.InputNumber, Name: "seats", Min: "2", Max: "32", Value: new("2"), Class: h.Classes(inputClass, "w-24!")},
				),
				h.Div{Class: "mt-2"}.With(checkboxLabel("board-only", "board_only", "on", false, h.Text(t.BoardOnlyOption()))),
				h.P{Class: hintClass, Text: t.StrangersHint()},
				h.P{Class: hintClass, Text: t.BoardOnlyHint()},
			),
		))),
	)
}

func roundHint(t Texts, s game.Settings) m.Component {
	tie := " " + t.RoundLimitHint()
	switch s.Mode {
	case game.ModeHalveIt:
		return h.P{Class: hintClass, Text: t.LimitShanghai() + tie}
	case game.ModeFreeThrow:
		return h.P{Class: hintClass, Text: t.LimitFree()}
	case game.ModeCricket:
		return cricketHints(t.LimitStandard()+tie, t.LimitCut()+tie)
	case game.ModeSegmentTraining:
		return m.Fragment(h.P{Class: h.Classes(hintClass, "group-has-[input[value=shanghai]]/start:hidden"), Text: t.LimitTraining() + tie}, h.P{Class: h.Classes(hintClass, "hidden group-has-[input[value=shanghai]]/start:block"), Text: t.LimitShanghai() + tie})
	default:
		return h.P{Class: hintClass, Text: t.LimitX01() + tie}
	}
}
