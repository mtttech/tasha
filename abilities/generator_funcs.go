/*
Copyright © 2025 Marcus Taylor <mtaylor3121@gmail.com>
*/
package abilities

import (
	"cmp"
	"math/rand/v2"
	"slices"
	"strconv"
)

type AbilityScore struct {
	Score    int `json:"score"`
	Modifier int `json:"modifier"`
}

// roll4d6DropLowest rolls four d6s, drops the lowest die, and returns the sum of the highest three.
func roll4d6DropLowest() int {
	rolls := [4]int{
		rand.IntN(6) + 1,
		rand.IntN(6) + 1,
		rand.IntN(6) + 1,
		rand.IntN(6) + 1,
	}
	slices.Sort(rolls[:])
	return rolls[1] + rolls[2] + rolls[3]
}

// rollAbilitySet generates six 4d6-drop-lowest scores.
func rollAbilitySet() []int {
	scores := make([]int, 6)
	for i := range scores {
		scores[i] = roll4d6DropLowest()
	}
	return scores
}

// CalculateModifier returns the D&D ability modifier for score, rounding down for scores below 10.
func CalculateModifier(score int) int {
	if score < 10 {
		return (score - 11) / 2
	}
	return (score - 10) / 2
}

// GenerateScores generates six random ability scores sorted from highest to lowest,
// rerolling until the lowest score is at least 8 and the highest score is at least 15.
func GenerateScores() []string {
	var scores []int
	for {
		scores = rollAbilitySet()
		if slices.Min(scores) >= 8 && slices.Max(scores) >= 15 {
			break
		}
	}

	slices.SortFunc(scores, func(a, b int) int {
		return cmp.Compare(b, a)
	})

	formatted := make([]string, len(scores))
	for i, score := range scores {
		formatted[i] = strconv.Itoa(score)
	}
	return formatted
}

// UpdateAbilityScore sets key in scores to value along with its calculated modifier.
func UpdateAbilityScore(scores map[string]AbilityScore, key string, value int) {
	scores[key] = AbilityScore{
		Score:    value,
		Modifier: CalculateModifier(value),
	}
}
