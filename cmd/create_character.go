/*
Copyright © 2025 Marcus Taylor <mtaylor3121@gmail.com>
*/
package cmd

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"

	"tasha/abilities"
	"tasha/d20"

	"github.com/spf13/cobra"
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

var cmdCreate = &cobra.Command{
	Use:   "create",
	Short: "Create a new character",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		var pc PC
		pc.Name = strings.TrimSpace(args[0])
		pc.Species = Menu("Select your species", d20.GetD20Species()).(string)
		pc.Size = d20.GetSizeBySpecies(pc.Species)
		pc.Speed = d20.GetSpeedBySpecies(pc.Species)
		pc.Traits = d20.GetTraitsBySpecies(pc.Species)
		pc.Gender = Menu("Select your gender", []string{"Female", "Male"}).(string)
		pc.Background = Menu("Select your background", d20.GetD20Backgrounds()).(string)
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
		if ConfirmMenu("Export this character") {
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
	cmdRoot.AddCommand(cmdCreate)
}
