package core

import "fmt"

type Relic struct {
	Name string
	Desc string
}

func (r Relic) String() string {
	if r.Desc == "" {
		return r.Name
	}
	return fmt.Sprintf("%s — %s", r.Name, NormalizeEnergy(r.Desc))
}

func NewBurningBlood() Relic {
	return Relic{
		Name: "Burning Blood",
		Desc: "At the end of combat, heal 6 HP.",
	}
}

func NewNeowsLament() Relic {
	return Relic{
		Name: "Neow's Lament",
		Desc: "Enemies in your next 3 combats have 1 HP.",
	}
}

func HasRelic(relics []Relic, name string) bool {
	for _, r := range relics {
		if r.Name == name {
			return true
		}
	}
	return false
}

func RemoveRelic(relics []Relic, name string) []Relic {
	out := relics[:0]
	for _, r := range relics {
		if r.Name != name {
			out = append(out, r)
		}
	}
	return out
}
