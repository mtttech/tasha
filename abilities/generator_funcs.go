/*
Copyright © 2025 Marcus Taylor <mtaylor3121@gmail.com>
*/
package abilities

import (
	"math/rand"
	"slices"
	"strconv"
)

type AbilityScore struct {
	Score    int
	Modifier int
}

/*
Drops the lowest value, then adds the remaining three values.
*/
func add_three() int {
	isSmallestIntFound := false
	rollFourResults := roll_four()
	smallestInt := slices.Min(rollFourResults)
	totalValue := 0
	for _, n := range rollFourResults {
		if n == smallestInt && !isSmallestIntFound {
			isSmallestIntFound = true
			continue
		}
		totalValue += n
	}
	return totalValue
}

/*
Returns four numbers between 1 and 6.
*/
func roll_four() []int {
	var rolledValues []int
	for i := 1; i < 5; i++ {
		rolledValues = append(rolledValues, rand.Intn(6)+1)
	}
	return rolledValues
}

/*
Returns six results of add_three().
*/
func roll_six() []int {
	var rolledValues []int
	for i := 1; i < 7; i++ {
		rolledValues = append(rolledValues, add_three())
	}
	return rolledValues
}

/*
Calculates the modifier of s.

Formula: (score - 10) / 2
*/
func CalculateModifier(s int) int {
	return (s - 10) / 2
}

/*
Generates six random ability scores.

Will automatically reroll the results if one or both of the following is true:

 1. If the smallest attribute < 8
 2. If the largest attribute < 15
*/
func GenerateScores() []string {
	var generatedScores []int
	for {
		generatedScores = roll_six()
		if slices.Min(generatedScores) >= 8 && slices.Max(generatedScores) >= 15 {
			break
		}
	}
	slices.Sort(generatedScores)
	slices.Reverse(generatedScores)
	// Convert results for select menu
	var finalScores []string
	for _, score := range generatedScores {
		finalScores = append(finalScores, strconv.Itoa(score))
	}
	return finalScores
}

/*
Updates the ability scores map m by key k with the value v.
*/
func UpdateAbilityScore(m map[string]AbilityScore, k string, v int) {
	m[k] = AbilityScore{
		Score:    v,
		Modifier: CalculateModifier(v),
	}
}
