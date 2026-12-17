/*
Copyright © 2025 Marcus Taylor <mtaylor3121@gmail.com>
*/
package d20

import (
	"maps"
	"slices"

	"tasha/abilities"
)

type AbilityScoreRequirements struct {
	Ability string
	Score   int
}

/*
Returns true if the class feature f is found in the slice of class features k.
*/
func has_feature(f string, k []string) bool {
	for _, feature := range d20Feats[f].Features {
		if slices.Contains(k, feature) {
			return true
		}
	}
	return false
}

/*
Returns a map of ability requirements by feat f.
*/
func GetAbilityScoreRequirementsByFeat(f string) map[string]int {
	requirements := make(map[string]int)
	required_abilities := d20Feats[f].Ability
	if len(required_abilities) > 0 {
		for _, values := range required_abilities {
			requirements[values.Ability] = values.Score
		}
	}
	return requirements
}

/*
Calculates the number of allotted feats by specified class features f.
*/
func GetAllottedFeats(f []string) int {
	numberOfFeats := 0
	for _, feature := range f {
		if feature == "Ability Score Improvement" {
			numberOfFeats += 1
		}
	}
	return numberOfFeats
}

/*
Returns a slice of feats by level l, checking ability scores s, feats f and class features c requirements.
*/
func GetD20Feats(l int, s map[string]abilities.AbilityScore, f []string, c []string) []string {
	feats := []string{}
	for _, feat := range slices.Collect(maps.Keys(d20Feats)) {
		/*
			 Ignore if:
			 	The feat is NOT 'Ability Score Improvement'
			 		AND
				The character already know this feat
		*/
		if feat != "Ability Score Improvement" && slices.Contains(f, feat) {
			continue
		}
		// Check ability score requirements
		score := GetAbilityScoreRequirementsByFeat(feat)
		if len(score) != 0 {
			switch feat {
			// Strength or Dexterity requirement fails
			case "Athlete", "Charger", "Dual Wielder", "Grappler", "Polearm Master", "Sentinel":
				if s["Dexterity"].Score < score["Dexterity"] && s["Strength"].Score < score["Strength"] {
					continue
				}
			// Wisdom or Charisma requirement fails
			case "Inspiring Leader":
				if s["Charisma"].Score < score["Charisma"] && s["Wisdom"].Score < score["Wisdom"] {
					continue
				}
			// Intelligence or Wisdom requirement fails
			case "Observant":
				if s["Intelligence"].Score < score["Intelligence"] && s["Wisdom"].Score < score["Wisdom"] {
					continue
				}
			// Intelligence, Wisdom, or Charisma requirement fails
			case "Ritual Caster":
				if s["Charisma"].Score < score["Charisma"] && s["Intelligence"].Score < score["Intelligence"] && s["Wisdom"].Score < score["Wisdom"] {
					continue
				}
			// Dexterity or Constitution requirement fails
			case "Speedy":
				if s["Constitution"].Score < score["Constitution"] && s["Dexterity"].Score < score["Dexterity"] {
					continue
				}
			// Miscellaneous ability requirement that fails
			default:
				for _, ability := range slices.Collect(maps.Keys(score)) {
					if s[ability].Score < score[ability] {
						continue
					}
				}
			}
		}
		// Check features requirements
		if !has_feature(feat, c) {
			continue
		}
		// Check character level requirements
		if l < d20Feats[feat].Level {
			continue
		}
		feats = append(feats, feat)
	}
	slices.Sort(feats)
	return feats
}
