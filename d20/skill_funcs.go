/*
Copyright © 2025 Marcus Taylor <mtaylor3121@gmail.com>
*/
package d20

import "slices"

/*
Returns skills by class c.
*/
func GetSkillsByClass(c string) []string {
	classSkills := []string{}
	for skill := range d20Skills {
		if slices.Contains(d20Skills[skill].Classes, c) {
			classSkills = append(classSkills, skill)
		}
	}

	slices.Sort(classSkills)
	return classSkills
}
