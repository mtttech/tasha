/*
Copyright © 2025 Marcus Taylor <mtaylor3121@gmail.com>
*/
package d20

import (
	"encoding/json"
	"log"
	"os"
)

var (
	d20Backgrounds  = load_backgrounds()
	d20Classes      = load_classes()
	d20Feats        = load_feats()
	d20Multiclasses = load_multiclasses()
	d20Skills       = load_skills()
	d20Species      = load_species()
)

type Background struct {
	Name    string   `json:"name"`
	Ability []string `json:"ability"`
	Feats   []string `json:"feats"`
	Skills  []string `json:"skills"`
	Tools   []string `json:"tools"`
}

type Class struct {
	Subclass string
	Level    int
}

type Classes struct {
	Name         string           `json:"name"`
	Armors       []string         `json:"armors"`
	Features     map[int][]string `json:"features"`
	HitDie       int              `json:"hit_die"`
	SavingThrows []string         `json:"saving_throws"`
	Subclasses   []string         `json:"subclasses"`
	Tools        []string         `json:"tools"`
	Weapons      []string         `json:"weapons"`
}

type Feat struct {
	Name     string                     `json:"name"`
	Ability  []AbilityScoreRequirements `json:"ability"`
	Armors   []string                   `json:"armors"`
	Category string                     `json:"category"`
	Features []string                   `json:"features"`
	Level    int                        `json:"level"`
	Tools    []string                   `json:"tools"`
	Weapons  []string                   `json:"weapons"`
}

type Multiclass struct {
	Name    string   `json:"name"`
	Ability []string `json:"ability"`
	Armors  []string `json:"armors"`
	Tools   []string `json:"tools"`
	Weapons []string `json:"weapons"`
}

type Skills struct {
	Name    string   `json:"name"`
	Ability string   `json:"ability"`
	Classes []string `json:"classes"`
}

type Species struct {
	Name   string   `json:"name"`
	Size   string   `json:"size"`
	Speed  int      `json:"speed"`
	Traits []string `json:"traits"`
}

/*
Returns a map of d20 backgrounds.
*/
func load_backgrounds() map[string]Background {
	byteValue, err := os.ReadFile("json/backgrounds.json")
	if err != nil {
		log.Fatalf("Error reading file: %v", err)
	}

	var backgrounds []Background
	err = json.Unmarshal(byteValue, &backgrounds)
	if err != nil {
		log.Fatalf("Error parsing JSON: %v", err)
	}

	b := make(map[string]Background)
	for _, background := range backgrounds {
		b[background.Name] = Background{background.Name, background.Ability, background.Feats, background.Skills, background.Tools}
	}

	return b
}

/*
Returns a map of d20 classes.
*/
func load_classes() map[string]Classes {
	byteValue, err := os.ReadFile("json/classes.json")
	if err != nil {
		log.Fatalf("Error reading file: %v", err)
	}

	var classes []Classes
	err = json.Unmarshal(byteValue, &classes)
	if err != nil {
		log.Fatalf("Error parsing JSON: %v", err)
	}

	c := make(map[string]Classes)
	for _, class := range classes {
		c[class.Name] = Classes{class.Name, class.Armors, class.Features, class.HitDie, class.SavingThrows, class.Subclasses, class.Tools, class.Weapons}
	}

	return c
}

/*
Returns a map of d20 feats.
*/
func load_feats() map[string]Feat {
	byteValue, err := os.ReadFile("json/feats.json")
	if err != nil {
		log.Fatalf("Error reading file: %v", err)
	}

	var feats []Feat
	err = json.Unmarshal(byteValue, &feats)
	if err != nil {
		log.Fatalf("Error parsing JSON: %v", err)
	}

	f := make(map[string]Feat)
	for _, feat := range feats {
		f[feat.Name] = Feat{feat.Name, feat.Ability, feat.Armors, feat.Category, feat.Features, feat.Level, feat.Tools, feat.Weapons}
	}

	return f
}

/*
Returns a map of d20 multiclassed classes.
*/
func load_multiclasses() map[string]Multiclass {
	byteValue, err := os.ReadFile("json/multiclasses.json")
	if err != nil {
		log.Fatalf("Error reading file: %v", err)
	}

	var multiclasses []Multiclass
	err = json.Unmarshal(byteValue, &multiclasses)
	if err != nil {
		log.Fatalf("Error parsing JSON: %v", err)
	}

	m := make(map[string]Multiclass)
	for _, class := range multiclasses {
		m[class.Name] = Multiclass{class.Name, class.Ability, class.Armors, class.Tools, class.Weapons}
	}

	return m
}

/*
Returns a map of d20 skills.
*/
func load_skills() map[string]Skills {
	byteValue, err := os.ReadFile("json/skills.json")
	if err != nil {
		log.Fatalf("Error reading file: %v", err)
	}

	var skills []Skills
	err = json.Unmarshal(byteValue, &skills)
	if err != nil {
		log.Fatalf("Error parsing JSON: %v", err)
	}

	s := make(map[string]Skills)
	for _, skill := range skills {
		s[skill.Name] = Skills{skill.Name, skill.Ability, skill.Classes}
	}

	return s
}

/*
Returns a map of d20 species.
*/
func load_species() map[string]Species {
	byteValue, err := os.ReadFile("json/species.json")
	if err != nil {
		log.Fatalf("Error reading file: %v", err)
	}

	var species []Species
	err = json.Unmarshal(byteValue, &species)
	if err != nil {
		log.Fatalf("Error parsing JSON: %v", err)
	}

	s := make(map[string]Species)
	for _, specie := range species {
		s[specie.Name] = Species{specie.Name, specie.Size, specie.Speed, specie.Traits}
	}

	return s
}
