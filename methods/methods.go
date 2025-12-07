package main

import "fmt"

type Player struct {
	Name   string
	AtBats int
	Hits   int
}

func (p Player) BattingAverage() float64 {
	if p.AtBats == 0 {
		return 0
	}
	return float64(p.Hits) / float64(p.AtBats)
}

func main() {
	players := []Player{
		{"Alice", 20, 5},
		{"Bob", 30, 12},
		{"Charlie", 25, 10},
	}

	for _, player := range players {
		fmt.Printf("Игрок: %s, Средний показатель бита: %.2f\n", player.Name, player.BattingAverage())
	}
}
