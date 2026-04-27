package main

import (
	"fmt"
	"strings"

	"github.com/qtbytes/slay_the_spire/core"
)

// - Get a Card (random or chooss)
// - Get a Relic (random or chooss)
// - Add HP_LIMIT
// - Upgrade Card (random or chooss)
// - Remove cards (choose)
// - Get Money
type Buff interface {
	apply(r *core.Role)
	String() string
}

// - Loss HP
// - Get a curse Card
type Debuff interface {
	apply(r *core.Role)
	String() string
}

// SPECIAL BUFF: Loss the origin relic and Get a boss relic
// type SpecialBuff struct {
// }

type Event struct {
	Buff   Buff
	Debuff Debuff
}

func (e Event) Apply(r *core.Role) {
	fmt.Println("Trying to apply event", e)
	if e.Buff != nil {
		e.Buff.apply(r)
	}
	if e.Debuff != nil {
		e.Debuff.apply(r)
	}
}

func (e Event) String() string {
	var desc []string
	if e.Buff != nil {
		desc = append(desc, e.Buff.String())
	}
	if e.Debuff != nil {
		desc = append(desc, e.Debuff.String())
	}
	return strings.Join(desc, ", ")
}

// you can add MAX_HP by role_id or amount
type AddMaxHP struct {
	id     uint
	amount uint
}

// Max HP +8/6/7/7 (Ironclad/Silent/Defect/Watcher)
func (a AddMaxHP) GetAmount() uint {
	if a.id != 0 {
		if !(1 <= a.id && a.id <= 4) && a.amount != 0 {
			panic("error on add MAX_HP ")
		}
		switch a.id {
		case 1:
			a.amount = 8
		case 2:
			a.amount = 6
		default:
			a.amount = 7
		}
	}
	return a.amount
}

func (a AddMaxHP) String() string {
	return fmt.Sprintf("Max HP +%v.", a.GetAmount())
}

func (a AddMaxHP) apply(r *core.Role) {
	amount := a.GetAmount()
	r.MAX_HP += amount
	r.HP = min(r.HP+amount, r.MAX_HP)
	fmt.Println(r)
}

type AppendRelic struct {
	relic core.Relic
}

func (a AppendRelic) apply(r *core.Role) {
	r.Relics = append(r.Relics, a.relic)
}

type NeowsBlessing struct{}

func (n NeowsBlessing) String() string {
	return "Gain Neow's Lament. Enemies in your next 3 combats have 1 HP."
}

func (n NeowsBlessing) apply(r *core.Role) {
	r.Relics = append(r.Relics, core.NewNeowsLament())
}
type Heal struct {
	amount  uint
	percent uint
}

func (h Heal) value(r *core.Role) uint {
	if r == nil {
		return h.amount
	}
	if h.percent > 0 {
		return max(uint(1), r.MAX_HP*h.percent/100)
	}
	return h.amount
}

func (h Heal) String() string {
	if h.percent > 0 {
		return fmt.Sprintf("Heal %d%% Max HP.", h.percent)
	}
	return fmt.Sprintf("Heal %d HP.", h.amount)
}

func (h Heal) apply(r *core.Role) {
	if r == nil {
		return
	}
	amount := h.value(r)
	r.HP = min(r.HP+amount, r.MAX_HP)
	fmt.Println(r)
}

type GainGold struct {
	amount int
}

func (g GainGold) String() string {
	return fmt.Sprintf("Gain %d gold.", g.amount)
}

func (g GainGold) apply(r *core.Role) {}

type AddCurse struct {
	name string
}

func (a AddCurse) String() string {
	return fmt.Sprintf("Become Cursed: %s.", a.name)
}

func (a AddCurse) apply(r *core.Role) {
	if r == nil || a.name == "" {
		return
	}
	card := core.NewCard(core.CardData{
		Name:       a.name,
		Type:       core.TypeCurse,
		Cost:       CostUnplayable,
		CostPlus:   CostUnplayable,
		Unplayable: true,
	}, core.ResolveCardEffect(a.name))
	r.AddCard(card)
}

type Act1EventChoice struct {
	Label       string
	Description string
	Buff        Buff
	Debuff      Debuff
}

func (c Act1EventChoice) String() string {
	parts := make([]string, 0, 2)
	if c.Description != "" {
		parts = append(parts, c.Description)
	}
	if c.Buff != nil {
		parts = append(parts, c.Buff.String())
	}
	if c.Debuff != nil {
		parts = append(parts, c.Debuff.String())
	}
	return strings.Join(parts, " ")
}

type Act1EventDef struct {
	Name    string
	Choices []Act1EventChoice
}

func NewBigFishEvent() Act1EventDef {
	return Act1EventDef{
		Name: "Big Fish",
		Choices: []Act1EventChoice{
			{
				Label:       "Banana",
				Description: "Heal 1/3 of your Max HP.",
				Buff:        Heal{percent: 33},
			},
			{
				Label:       "Donut",
				Description: "Gain 5 Max HP.",
				Buff:        AddMaxHP{amount: 5},
			},
			{
				Label:       "Box",
				Description: "Become Cursed: Regret. Obtain a random relic.",
				Debuff:      AddCurse{name: "Regret"},
			},
		},
	}
}

func NewGoldenShrineEvent() Act1EventDef {
	return Act1EventDef{
		Name: "Golden Shrine",
		Choices: []Act1EventChoice{
			{
				Label:       "Pray",
				Description: "Gain 100 gold.",
				Buff:        GainGold{amount: 100},
			},
			{
				Label:       "Desecrate",
				Description: "Gain 275 gold. Become Cursed: Regret.",
				Buff:        GainGold{amount: 275},
				Debuff:      AddCurse{name: "Regret"},
			},
			{
				Label:       "Leave",
				Description: "Nothing happens.",
			},
		},
	}
}

func NewSsssserpentEvent() Act1EventDef {
	return Act1EventDef{
		Name: "The Ssssserpent",
		Choices: []Act1EventChoice{
			{
				Label:       "Agree",
				Description: "Gain 175 gold. Become Cursed: Doubt.",
				Buff:        GainGold{amount: 175},
				Debuff:      AddCurse{name: "Doubt"},
			},
			{
				Label:       "Disagree",
				Description: "Nothing happens.",
			},
		},
	}
}

func NewPurifierEvent() Act1EventDef {
	return Act1EventDef{
		Name: "Purifier",
		Choices: []Act1EventChoice{
			{
				Label:       "Pray",
				Description: "Remove a card from your deck.",
			},
			{
				Label:       "Leave",
				Description: "Nothing happens.",
			},
		},
	}
}

func NewTransmogrifierEvent() Act1EventDef {
	return Act1EventDef{
		Name: "Transmogrifier",
		Choices: []Act1EventChoice{
			{
				Label:       "Pray",
				Description: "Transform a card in your deck.",
			},
			{
				Label:       "Leave",
				Description: "Nothing happens.",
			},
		},
	}
}

func NewUpgradeShrineEvent() Act1EventDef {
	return Act1EventDef{
		Name: "Upgrade Shrine",
		Choices: []Act1EventChoice{
			{
				Label:       "Pray",
				Description: "Upgrade a card in your deck.",
			},
			{
				Label:       "Leave",
				Description: "Nothing happens.",
			},
		},
	}
}

func EasyAct1Events() []Act1EventDef {
	return []Act1EventDef{
		NewBigFishEvent(),
		NewGoldenShrineEvent(),
		NewSsssserpentEvent(),
		NewPurifierEvent(),
		NewTransmogrifierEvent(),
		NewUpgradeShrineEvent(),
	}
}
