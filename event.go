package main

// - Get a Card (random or chooss)
// - Get a Relic (random or chooss)
// - Add HP_LIMIT
// - Upgrade Card (random or chooss)
// - Remove cards (choose)
// - Get Money
type Buff struct {
}

// - Loss HP
// - Get a curse Card
type Debuff struct {
}

// SPECIAL BUFF: Loss the origin relic and Get a boss relic
type SpecialBuff struct {
}

type Event struct {
	buff   Buff
	debuff Debuff
}
type StartEvent struct {
	// whether meet boss last time
	// if yes, give 4 option, else 2 option
	success bool
	options []Event
}
