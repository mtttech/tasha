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
	d20Backgrounds  = loadData("json/backgrounds.json", func(b Background) string { return b.Name })
	d20Classes      = loadData("json/classes.json", func(c Classes) string { return c.Name })
	d20Feats        = loadData("json/feats.json", func(f Feat) string { return f.Name })
	d20Multiclasses = loadData("json/multiclasses.json", func(m Multiclass) string { return m.Name })
	d20Skills       = loadData("json/skills.json", func(s Skills) string { return s.Name })
	d20Species      = loadData("json/species.json", func(s Species) string { return s.Name })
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
loadData streams a JSON array from path and indexes items into a pre-sized map using keyFn.
*/
func loadData[T any](path string, keyFn func(T) string) map[string]T {
	fp, err := os.Open(path)
	if err != nil {
		log.Fatalf("Error opening %s: %v", path, err)
	}
	defer fp.Close()

	var items []T
	if err := json.NewDecoder(fp).Decode(&items); err != nil {
		log.Fatalf("Error parsing %s: %v", path, err)
	}

	result := make(map[string]T, len(items))
	for _, item := range items {
		result[keyFn(item)] = item
	}

	return result
}
