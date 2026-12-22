package skill

import (
	"testing"

	"github.com/opencharly/sdk/plugintest"
)

func TestTheSchemaTakesASkillOrAnAgentDefinitionAndNothingElse(t *testing.T) {
	plugintest.Schema(t, map[string]map[string]bool{
		"#Skill": {
			`{"description":"d","location":"s/SKILL.md","family":"core","owner":"charly","trigger":["deploy"]}`: true,
			`{"description":"d","location":"a.md","family":"core","agent":{}}`:                                  true,
			`{"description":"d","family":"core"}`:                                                               false,
			`{"description":"d","location":"../SKILL.md","family":"core"}`:                                      false,
			`{"description":"d","location":"s/SKILL.md","family":"core","category":"no-such"}`:                  false,
			`{"description":"d","location":"s/SKILL.md","family":"core","name":"s"}`:                            false,
			`{"description":"d","location":"s/SKILL.md","family":"core","content":"text"}`:                      false,
		},
	})
}
