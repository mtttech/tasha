/*
Copyright © 2025 Marcus Taylor <mtaylor3121@gmail.com>
*/
package d20

import (
	"slices"

	"tasha/abilities"
)

const asiFeatName = "Ability Score Improvement"

type AbilityScoreRequirements struct {
	Ability string
	Score   int
}

// GetAbilityScoreRequirementsByFeat returns a map of prerequisite ability scores for feat.
func GetAbilityScoreRequirementsByFeat(feat string) map[string]int {
	reqList := d20Feats[feat].Ability
	requirements := make(map[string]int, len(reqList))
	for _, req := range reqList {
		requirements[req.Ability] = req.Score
	}
	return requirements
}

// GetAllottedFeats returns the number of feat/ASI slots granted by classFeatures.
func GetAllottedFeats(classFeatures []string) int {
	count := 0
	for _, feature := range classFeatures {
		if feature == asiFeatName {
			count++
		}
	}
	return count
}

// GetD20Feats returns a sorted slice of feats available at level for the given
// abilityScores, knownFeats, and classFeatures.
func GetD20Feats(
	level int,
	abilityScores map[string]abilities.AbilityScore,
	knownFeats []string,
	classFeatures []string,
) []string {
	var eligible []string

	for featName, featData := range d20Feats {
		if level < featData.Level {
			continue
		}
		if featName != asiFeatName && slices.Contains(knownFeats, featName) {
			continue
		}
		if !hasRequiredFeature(featData.Features, classFeatures) {
			continue
		}
		if !meetsAbilityRequirements(featData.Ability, abilityScores) {
			continue
		}
		eligible = append(eligible, featName)
	}

	slices.Sort(eligible)
	return eligible
}

// hasRequiredFeature returns true if no prerequisites are listed or at least one
// prerequisite feature is present in classFeatures.
func hasRequiredFeature(requiredFeatures, classFeatures []string) bool {
	if len(requiredFeatures) == 0 {
		return true
	}
	for _, feature := range requiredFeatures {
		if slices.Contains(classFeatures, feature) {
			return true
		}
	}
	return false
}

// meetsAbilityRequirements returns true if no ability prerequisites exist or the
// character meets at least one listed ability score threshold (5.5e "OR" prerequisite rule).
func meetsAbilityRequirements(
	requirements []AbilityScoreRequirements,
	scores map[string]abilities.AbilityScore,
) bool {
	if len(requirements) == 0 {
		return true
	}
	for _, req := range requirements {
		if scores[req.Ability].Score >= req.Score {
			return true
		}
	}
	return false
}
