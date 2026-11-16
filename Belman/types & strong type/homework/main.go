package main

import "fmt"

var characterName string = "Geralt of Rivia"
var characterLevel uint8 = 255 // MAX LEVEL
var characterHP float32 = 100.0
var characterExperience uint32 = 4000000000 // MAX EXP
var isAlive bool = true
var characterSymbol rune = '⚔'

const (
	maxLvl = 255
	maxHP  = 100.0
)

func main() {
	if characterLevel > maxLvl {
		fmt.Printf("Level too big: %d\n", characterLevel)
	} else if characterHP > maxHP {
		fmt.Printf("HP too big: %.1f\n", characterHP)
	} else {
		fmt.Printf("Character:%-10s, Level: %5d, HP: %6.1f, Experience: %v, IsAlive: %v\n", characterName, characterLevel, characterHP, characterExperience, isAlive)
		fmt.Printf("Symbol: %c\n", characterSymbol)
	}
}
