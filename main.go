/*
Copyright © 2025 Marcus Taylor <mtaylor3121@gmail.com>
*/
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"

	"charm.land/fang/v2"
	"github.com/pterm/pterm"
	"github.com/spf13/cobra"

	"tasha/abilities"
	"tasha/d20"
)

type ClassAssignment struct {
	Classes  map[string]d20.Class
	Features []string
	Armors   []string
	Tools    []string
	Weapons  []string
	Skills   []string
}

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

var (
	standardAbilities = []string{
		"Strength",
		"Dexterity",
		"Constitution",
		"Intelligence",
		"Wisdom",
		"Charisma",
	}

	version = "dev"

	root = &cobra.Command{
		Use:     "tasha",
		Short:   "Create 5.5e (2024) Dungeons & Dragons characters.",
		Version: version,
	}

	cmdCreate = &cobra.Command{
		Use:   "create",
		Short: "Create a new character",
		Run: func(cmd *cobra.Command, args []string) {
			pc := PC{
				Name: strings.TrimSpace(strings.Join(args, " ")),
			}
			pterm.Success.Println("Creating", pterm.Accent(pc.Name))

			pc.Species = Select("Select your species", d20.GetD20Species())
			pc.Size = d20.GetSizeBySpecies(pc.Species)
			pc.Speed = d20.GetSpeedBySpecies(pc.Species)
			pc.Traits = d20.GetTraitsBySpecies(pc.Species)
			pc.Gender = Select("Select your gender", []string{"Female", "Male"})
			pc.Background = Select("Select your background", d20.GetD20Backgrounds())
			pc.AbilityScores = AssignAbilityScores(pc.Background)

			assigned := AssignCharacterClass(pc.Background, pc.AbilityScores)
			pc.Class = assigned.Classes
			pc.Level = d20.GetTotalLevel(assigned.Classes)
			pc.ProficiencyBonus = d20.CalculateProficiencyBonus(pc.Level)
			pc.Features = assigned.Features
			pc.Armors = assigned.Armors
			pc.Tools = assigned.Tools
			pc.Weapons = assigned.Weapons
			pc.Skills = assigned.Skills

			pc.Feats = d20.GetFeatByBackground(pc.Background)
			pc.Feats = append(pc.Feats, AssignASI(pc.Feats, pc.Features, pc.AbilityScores, pc.Level)...)

			if ConfirmationMenu("Export this character") {
				exportCharacter(pc)
			}
		},
	}
)

func init() {
	root.AddCommand(cmdCreate)
}

// exportCharacter exports pc data to a JSON file.
func exportCharacter(pc PC) {
	fileName := fmt.Sprintf("%s.json", strings.ToLower(strings.ReplaceAll(pc.Name, " ", "_")))
	fp, err := os.Create(fileName)
	if err != nil {
		log.Fatalf("Failed to export the character: %v", err)
	}
	defer fp.Close()

	encoder := json.NewEncoder(fp)
	encoder.SetIndent("", "\t")
	if err := encoder.Encode(pc); err != nil {
		log.Fatalf("Failed to encode JSON data: %v", err)
	}
	pterm.Success.Println("Exported character", pterm.Accent(pc.Name), "to", pterm.Accent(fileName))
}

// AssignAbilityScores generates, assigns ability scores, and applies background bonuses.
func AssignAbilityScores(background string) map[string]abilities.AbilityScore {
	scoreMap := make(map[string]abilities.AbilityScore)
	generatedScores := abilities.GenerateScores()

	for _, ability := range standardAbilities {
		choice := Select(fmt.Sprintf("Assign your %s score", ability), generatedScores)
		generatedScores = removeFirst(generatedScores, choice)
		score, _ := strconv.Atoi(choice)
		abilities.UpdateAbilityScore(scoreMap, ability, score)
	}

	bonusArray := Select("Choose your background bonus array", []string{"2/1", "1/1/1"})
	bgAbilities := d20.GetAssociatedAbilitiesByBackground(background)

	if bonusArray == "2/1" {
		for bonus := 2; bonus >= 1; bonus-- {
			if len(bgAbilities) == 0 {
				break
			}
			ability := Select(fmt.Sprintf("Choose your bonus ability +%d", bonus), bgAbilities)
			bgAbilities = removeFirst(bgAbilities, ability)
			abilities.UpdateAbilityScore(scoreMap, ability, scoreMap[ability].Score+bonus)
			pterm.Success.Printf("A +%v bonus was applied to your %s.\n", pterm.Accent(bonus), pterm.Accent(ability))
		}
	} else {
		for _, ability := range bgAbilities {
			abilities.UpdateAbilityScore(scoreMap, ability, scoreMap[ability].Score+1)
			pterm.Success.Printf("A +1 bonus was applied to your %s.\n", pterm.Accent(ability))
		}
	}

	return scoreMap
}

// AssignASI assigns "Ability Score Improvement" upgrades.
func AssignASI(knownFeats []string, features []string, scores map[string]abilities.AbilityScore, level int) []string {
	var selectedFeats []string
	currentFeats := slices.Clone(knownFeats)

	for range d20.GetAllottedFeats(features) {
		featOptions := d20.GetD20Feats(level, scores, currentFeats, features)
		choices := []string{"Add Feat", "Upgrade Ability"}
		if len(featOptions) == 0 {
			choices = []string{"Upgrade Ability"}
		}

		switch Select("Choose your bonus", choices) {
		case "Add Feat":
			feat := Select("Select a feat", featOptions)
			selectedFeats = append(selectedFeats, feat)
			currentFeats = append(currentFeats, feat)
			pterm.Success.Printf("You selected the %s feat.\n", pterm.Accent(feat))
		case "Upgrade Ability":
			applyASIBonus(scores)
		}
	}

	return selectedFeats
}

// applyASIBonus applies ability score upgrades for Ability Score Improvement.
func applyASIBonus(scores map[string]abilities.AbilityScore) {
	options := slices.Clone(standardAbilities)
	bonus, _ := strconv.Atoi(Select("Choose your bonus", []string{"2", "1"}))

	if bonus == 2 {
		ability := Select("Which ability do you want to upgrade by +2", options)
		abilities.UpdateAbilityScore(scores, ability, scores[ability].Score+2)
		pterm.Success.Printf("A +2 bonus was applied to your %s.\n", pterm.Accent(ability))
		return
	}

	for range 2 {
		ability := Select("Which ability do you want to upgrade by +1", options)
		options = removeFirst(options, ability)
		abilities.UpdateAbilityScore(scores, ability, scores[ability].Score+1)
		pterm.Success.Printf("A +1 bonus was applied to your %s.\n", pterm.Accent(ability))
	}
}

// AssignCharacterClass assigns the PC's class(es), features, proficiencies, and skills.
func AssignCharacterClass(background string, scores map[string]abilities.AbilityScore) ClassAssignment {
	result := ClassAssignment{
		Classes: make(map[string]d20.Class),
		Skills:  d20.GetSkillsByBackground(background),
	}

	multiClassOptions := d20.GetValidMulticlassOptions(scores)
	isMulticlassed := false
	remainingLevels := 20

	for {
		var chosenClass string
		if !isMulticlassed {
			chosenClass = Select("Select your class", d20.GetD20Classes())
		} else {
			chosenClass = Select("Select another class", multiClassOptions)
		}
		multiClassOptions = removeFirst(multiClassOptions, chosenClass)

		level, _ := strconv.Atoi(Select("What level are you", d20.GetLevelSlices(remainingLevels)))
		remainingLevels -= level

		var subclass string
		if level >= 3 {
			if subclasses := d20.GetSubclassesByClass(chosenClass); len(subclasses) > 0 {
				subclass = Select("What is your subclass", subclasses)
			}
		}

		result.Classes[chosenClass] = d20.Class{
			Level:    level,
			Subclass: subclass,
		}

		isPrimary := !isMulticlassed
		result.Armors = append(result.Armors, d20.GetArmorsByClass(chosenClass)...)
		result.Features = append(result.Features, d20.GetFeaturesByClass(chosenClass, level)...)
		result.Weapons = append(result.Weapons, d20.GetWeaponsByClass(chosenClass)...)
		result.Skills = AssignClassSkills(chosenClass, result.Skills, isPrimary)
		result.Tools = append(result.Tools, AssignToolProficiencies(chosenClass, d20.GetToolsByClass(chosenClass), isPrimary)...)

		if len(multiClassOptions) > 0 && remainingLevels > 0 && ConfirmationMenu("Add another class") {
			isMulticlassed = true
			continue
		}
		break
	}

	result.Armors = uniqueSorted(result.Armors)
	result.Weapons = uniqueSorted(result.Weapons)
	result.Tools = uniqueSorted(result.Tools)
	return result
}

// AssignClassSkills assigns class skills while excluding already known skills.
func AssignClassSkills(class string, knownSkills []string, isPrimary bool) []string {
	assigned := slices.Clone(knownSkills)
	available := slices.DeleteFunc(d20.GetSkillsByClass(class), func(skill string) bool {
		return slices.Contains(knownSkills, skill)
	})

	for range d20.GetSkillPointsByClass(class, isPrimary) {
		if len(available) == 0 {
			break
		}
		skill := Select("Choose a class skill", available)
		assigned = append(assigned, skill)
		available = removeFirst(available, skill)
	}

	slices.Sort(assigned)
	return assigned
}

// AssignToolProficiencies handles class-specific tool/instrument selections.
func AssignToolProficiencies(class string, tools []string, isPrimary bool) []string {
	switch class {
	case "Bard":
		picks := 1
		if isPrimary {
			picks = 3
		}
		available := slices.Clone(tools)
		var chosen []string
		for range picks {
			if len(available) == 0 {
				break
			}
			prof := Select("Choose a bonus Musical Instrument", available)
			chosen = append(chosen, prof)
			if picks == 3 {
				available = removeFirst(available, prof)
			}
		}
		tools = chosen

	case "Monk":
		if isPrimary && len(tools) > 0 {
			prof := Select("Choose a bonus Artisan Tool or Musical Instrument", tools)
			tools = []string{prof}
		}
	}

	slices.Sort(tools)
	return tools
}

// ConfirmationMenu displays a Yes/No prompt and returns true if "Yes" is chosen.
func ConfirmationMenu(prompt string) bool {
	return Select(prompt, []string{"Yes", "No"}) == "Yes"
}

// Select displays an interactive selection menu with the first option as default.
func Select(prompt string, options []string) string {
	if len(options) == 0 {
		return ""
	}

	result, err := pterm.NewSelect(prompt, options).
		WithDefault(options[0]).Show()
	if err != nil {
		pterm.Error.Println(err)
		os.Exit(1)
	}

	return result
}

// removeFirst removes the first instance of target.
func removeFirst[T comparable](slice []T, target T) []T {
	if idx := slices.Index(slice, target); idx != -1 {
		return slices.Delete(slices.Clone(slice), idx, idx+1)
	}
	return slice
}

// uniqueSorted sorts items and removes duplicates.
func uniqueSorted(items []string) []string {
	cloned := slices.Clone(items)
	slices.Sort(cloned)
	return slices.Compact(cloned)
}

func main() {
	if err := fang.Execute(context.Background(), root, fang.WithVersion(version)); err != nil {
		os.Exit(1)
	}
}
