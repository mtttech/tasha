/*
Copyright © 2025 Marcus Taylor <mtaylor3121@gmail.com>
*/
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"

	"charm.land/fang/v2"
	"github.com/manifoldco/promptui"
	"github.com/pterm/pterm"
	"github.com/spf13/cobra"

	"tasha/abilities"
	"tasha/d20"
)

type PC struct {
	Name             string                            `json:"name"`
	Species          string                            `json:"species"`
	Size             string                            `json:"size"`
	Speed            int                               `json:"speed"`
	Traits           []string                          `json:"traits"`
	Gender           string                            `json:"gender"`
	AbilityScores    map[string]abilities.AbilityScore `json:"ability_scores"`
	Background       string                            `json:"background"`
	Class            map[string]d20.Class              `json:"class"`
	Level            int                               `json:"level"`
	ProficiencyBonus int                               `json:"proficiency_bonus"`
	Armors           []string                          `json:"armors"`
	Tools            []string                          `json:"tools"`
	Weapons          []string                          `json:"weapons"`
	Features         []string                          `json:"features"`
	Skills           []string                          `json:"skills"`
	Feats            []string                          `json:"feats"`
}

var root = &cobra.Command{
	Use:   "tasha",
	Short: "Create 5.5e Dungeons & Dragons characters.",
}

var cmdCreate = &cobra.Command{
	Use:   "create",
	Short: "Create a new character",
	Run: func(cmd *cobra.Command, args []string) {
		var pc PC
		pc.Name = strings.TrimSpace(strings.Join(args, " "))
		pc.Species = Select("Select your species", d20.GetD20Species())
		pc.Size = d20.GetSizeBySpecies(pc.Species)
		pc.Speed = d20.GetSpeedBySpecies(pc.Species)
		pc.Traits = d20.GetTraitsBySpecies(pc.Species)
		pc.Gender = Select("Select your gender", []string{"Female", "Male"})
		pc.Background = Select("Select your background", d20.GetD20Backgrounds())
		pc.AbilityScores = AssignAbilityScores(pc.Background)

		// Assign your class, features, proficiencies, and skills
		assignedClass, assignedFeatures, assignedArmors, assignedTools, assignedWeapons, assignedSkills := AssignCharacterClass(pc.Background, pc.AbilityScores)

		pc.Class = assignedClass
		pc.Level = d20.GetTotalLevel(assignedClass)
		pc.ProficiencyBonus = d20.CalculateProficiencyBonus(pc.Level)
		pc.Features = assignedFeatures
		pc.Armors = assignedArmors
		pc.Tools = assignedTools
		pc.Weapons = assignedWeapons
		pc.Skills = assignedSkills
		pc.Feats = d20.GetFeatByBackground(pc.Background)

		// Confirmation to export character data to a .json file
		if ConfirmationMenu("Export this character") {
			charSheet := strings.ReplaceAll(pc.Name, " ", "_")
			charSheet = fmt.Sprintf("%s.json", strings.ToLower(charSheet))
			fp, err := os.Create(charSheet)
			if err != nil {
				log.Fatalf("Failed to create character: %v", err)
			}
			defer fp.Close()

			encoder := json.NewEncoder(fp)
			encoder.SetIndent("", "	")
			if err := encoder.Encode(pc); err != nil {
				log.Fatalf("Failed to encode JSON data: %v", err)
			}
		}
	},
}

func init() {
	root.AddCommand(cmdCreate)
}

/*
Generates, assigns ability scores, and applies bonuses by background b.
*/
func AssignAbilityScores(b string) map[string]abilities.AbilityScore {
	abilityOptions := []string{
		"Strength",
		"Dexterity",
		"Constitution",
		"Intelligence",
		"Wisdom",
		"Charisma",
	}
	abilityScoreMap := make(map[string]abilities.AbilityScore)
	generatedScores := abilities.GenerateScores()
	// Select a value for each ability
	for _, ability := range abilityOptions {
		value := Select(fmt.Sprintf("Assign your %s score", ability), generatedScores)
		generatedScores = OmitNeedleFromHaystack(generatedScores, value)
		score, _ := strconv.Atoi(value)
		abilities.UpdateAbilityScore(abilityScoreMap, ability, score)
	}
	// Apply background ability bonuses
	backgroundBonus := Select("Choose your background bonus array", []string{"2/1", "1/1/1"})
	backgroundAbilities := d20.GetAssociatedAbilitiesByBackground(b)
	if backgroundBonus == "2/1" {
		bonusValue := 2
		for i := 1; i <= 2; i++ {
			ability := Select(fmt.Sprintf("Choose your bonus ability +%d", bonusValue), backgroundAbilities)
			backgroundAbilities = OmitNeedleFromHaystack(backgroundAbilities, ability)
			newScore := abilityScoreMap[ability].Score + bonusValue
			abilities.UpdateAbilityScore(abilityScoreMap, ability, newScore)
			fmt.Printf("A +%d bonus was applied to your %s ability score.\n", bonusValue, ability)
			bonusValue -= 1
		}
	} else {
		for _, ability := range backgroundAbilities {
			new_score := abilityScoreMap[ability].Score + 1
			abilities.UpdateAbilityScore(abilityScoreMap, ability, new_score)
			fmt.Printf("A +1 bonus was applied to your %s ability score.\n", ability)
		}
	}
	return abilityScoreMap
}

/*
Assign character's ability score improvement bonuses.
*/
func assign_asi_bonus(s map[string]abilities.AbilityScore) map[string]abilities.AbilityScore {
	abilityOptions := []string{
		"Strength",
		"Dexterity",
		"Constitution",
		"Intelligence",
		"Wisdom",
		"Charisma",
	}
	bonusValue, _ := strconv.Atoi(Select("Choose your bonus", []string{"2", "1"}))
	if bonusValue == 2 { // Adds +2 to one specified score.
		ability := Select(fmt.Sprintf("Which ability do you want to upgrade by +%d", bonusValue), abilityOptions)
		newScore := s[ability].Score + bonusValue
		abilities.UpdateAbilityScore(s, ability, newScore)
		fmt.Printf("A +%d bonus was applied to your %s ability score.\n", bonusValue, ability)
	} else { // Adds +1 to two specified scores.
		for i := 1; i <= 2; i++ {
			ability := Select(fmt.Sprintf("Which ability do you want to upgrade by +%d", bonusValue), abilityOptions)
			abilityOptions = OmitNeedleFromHaystack(abilityOptions, ability)
			new_score := s[ability].Score + 1
			abilities.UpdateAbilityScore(s, ability, new_score)
			fmt.Printf("A +1 bonus was applied to your %s ability score.\n", ability)
		}
	}
	return s
}

/*
Assign upgrades based upon the instances of "Ability Score Improvement" in class features f.
*/
func AssignASIBonus(f []string, s map[string]abilities.AbilityScore) map[string]abilities.AbilityScore {
	for i := 1; i < d20.GetAllottedFeats(f); i++ {
		selection := Select("Choose your bonus", []string{"Add Feat", "Upgrade Ability"})
		switch selection {
		case "Add Feat":
			fmt.Println("Add additional feat.")
		case "Upgrade Ability":
			fmt.Println("Upgrade ability score.")
			s = assign_asi_bonus(s)
		}
	}
	return s
}

/*
Assign PC's class using the specified background b and ability scores s.

Returns the following character details:

	character class(es)
	class features
	armor proficiencies
	tool proficiencies
	weapon proficiencies
	skills
*/
func AssignCharacterClass(b string, s map[string]abilities.AbilityScore) (map[string]d20.Class, []string, []string, []string, []string, []string) {
	var assignedClass string
	assignedArmors := []string{}
	assignedClasses := make(map[string]d20.Class)
	assignedFeatures := []string{}
	assignedSkills := []string{}
	assignedWeapons := []string{}
	assignedTools := []string{}
	isMulticlassed := false
	maxLevel := 20
	multiClassOptions := []string{}
	singleClassOptions := d20.GetD20Classes()
	// Populate multiClassOptions, if applicable
	if len(multiClassOptions) == 0 {
		multiClassOptions = d20.GetValidMulticlassOptions(s)
	}
	// Select your class(es)
	for {
		if !isMulticlassed {
			assignedClass = Select("Select your class", singleClassOptions)
			singleClassOptions = OmitNeedleFromHaystack(singleClassOptions, assignedClass)
		} else {
			assignedClass = Select("Select your additional class", multiClassOptions)
			multiClassOptions = OmitNeedleFromHaystack(multiClassOptions, assignedClass)
		}
		// Set the class level
		assignedLevel := SelectMenu("What level are you", d20.GetLevelSlices(maxLevel)).(int)
		// Decrement level for the chosen class from max level
		maxLevel -= assignedLevel
		// Apply subclass, if applicable
		assignedSubclass := ""
		if assignedLevel >= 3 {
			assignedSubclass = Select("What is your subclass", d20.GetSubclassesByClass(assignedClass))
		}
		assignedClasses[assignedClass] = d20.Class{
			Level:    assignedLevel,
			Subclass: assignedSubclass,
		}
		// Assign armor profiencies
		assignedArmors = append(assignedArmors, d20.GetArmorsByClass(assignedClass)...)
		// Assign your class features
		assignedFeatures = append(assignedFeatures, d20.GetFeaturesByClass(assignedClass, assignedLevel)...)
		// Assign weapon profiencies
		assignedWeapons = append(assignedWeapons, d20.GetWeaponsByClass(assignedClass)...)
		// Assign your class skills, tool proficiencies
		if !isMulticlassed {
			assignedSkills = AssignClassSkills(assignedClass, d20.GetSkillsByBackground(b), true)
			assignedTools = append(assignedTools, AssignToolProficiencies(assignedClass, d20.GetToolsByClass(assignedClass), true)...)
		} else {
			assignedSkills = AssignClassSkills(assignedClass, assignedSkills, false)
			assignedTools = append(assignedTools, AssignToolProficiencies(assignedClass, d20.GetToolsByClass(assignedClass), false)...)
		}
		// Clean up selected classes for multiclassing
		for _, selected_class := range slices.Collect(maps.Keys(assignedClasses)) {
			multiClassOptions = OmitNeedleFromHaystack(multiClassOptions, selected_class)
		}
		// Add secondary class, if applicable
		if len(multiClassOptions) > 0 && maxLevel > 0 && ConfirmationMenu(("Add another class")) {
			if !isMulticlassed {
				isMulticlassed = true
			}
			continue
		}
		break
	}
	return assignedClasses, assignedFeatures, assignedArmors, assignedTools, assignedWeapons, assignedSkills
}

/*
Assign PC class skills by class c, exluding possessed skills s.
*/
func AssignClassSkills(c string, s []string, p bool) []string {
	assignedSkills := s
	classSkillList := d20.GetSkillsByClass(c)
	// Remove skills that are already known to the player.
	for _, omitted_skill := range s {
		if slices.Contains(classSkillList, omitted_skill) {
			classSkillList = OmitNeedleFromHaystack(classSkillList, omitted_skill)
			fmt.Printf("The skill %s was omitted.", omitted_skill)
		}
	}
	// Select class skills from a list of applicable skills.
	for i := 1; i <= d20.GetSkillPointsByClass(c, p); i++ {
		skill := Select("Choose a class skill", classSkillList)
		assignedSkills = append(assignedSkills, skill)
		classSkillList = OmitNeedleFromHaystack(classSkillList, skill)
	}
	slices.Sort(assignedSkills)
	return assignedSkills
}

/*
Assign tool proficiencies by class c assigning tool proficiencies t.
*/
func AssignToolProficiencies(c string, t []string, p bool) []string {
	switch c {
	case "Bard":
		var num_of_bonuses int
		if p {
			num_of_bonuses = 3
		} else {
			num_of_bonuses = 1
		}
		tt := []string{}
		for i := 1; i <= num_of_bonuses; i++ {
			proficiency := Select("Choose a bonus Musical Instrument", t)
			tt = append(tt, proficiency)
			if num_of_bonuses == 3 {
				t = OmitNeedleFromHaystack(t, proficiency)
			}
		}
		t = tt
	case "Monk":
		if p {
			proficiency := SelectMenu("Choose a bonus Artisan Tool or Musical Instrument", t)
			t = []string{proficiency.(string)}
		}
	}
	slices.Sort(t)
	return t
}

/*
Confirmation select menu wrapper displaying message s.
*/
func ConfirmationMenu(s string) bool {
	prompt := promptui.Select{
		Label: s,
		Items: []string{"Yes", "No"},
	}
	_, selection, _ := prompt.Run()
	switch selection {
	case "Yes":
		return true
	default:
		return false
	}
}

/*
Select select menu wrapper displaying message s, accepts slices of strings or intergers for options o.
*/
func SelectMenu[T comparable](s string, o []T) any {
	prompt := promptui.Select{
		Label: s,
		Items: o,
	}
	_, selection, _ := prompt.Run()
	result, err := strconv.Atoi(selection)
	if err == nil {
		return result
	} else {
		return selection
	}
}

/*
Select select menu wrapper displaying message s, accepts slices of strings or intergers for options o.
*/
func Select(s string, o []string) string {
	rslt, _ := pterm.NewSelect(s, o).WithDefault(o[0]).Show()
	return rslt
}

/*
Returns the given haystack h minus the first instance of needle n.
*/
func OmitNeedleFromHaystack[T comparable](h []T, n T) []T {
	needleFound := false
	updatedHaystack := []T{}
	for _, obj := range h {
		if !needleFound && n == obj {
			needleFound = true
		} else {
			updatedHaystack = append(updatedHaystack, obj)
		}
	}
	return updatedHaystack
}

func main() {
	if err := fang.Execute(context.Background(), root); err != nil {
		os.Exit(1)
	}
}
