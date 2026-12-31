package skill

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/opencharly/sdk/plugintest"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
)

// validate answers the messages of the plugin for one node, or its error as one.
func validate(t *testing.T, plugin pb.CharlyClient, node spec.ValidateInput) []string {
	t.Helper()
	diagnostics, failed := plugintest.Validate(t.Context(), t, plugin, "skill", node)
	if failed != "" {
		if !strings.HasPrefix(failed, string(node.Identity)+": invalid: ") {
			t.Errorf("the call ended with %q, want an invalid that names the node %s", failed, node.Identity)
		}
		return []string{failed}
	}
	var messages []string
	for _, d := range diagnostics {
		messages = append(messages, d.Message)
	}
	return messages
}

// expect holds the messages to one per entry of want, each with every word of its entry.
func expect(t *testing.T, got []string, want ...[]string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%d messages %q, want %d", len(got), got, len(want))
	}
	for i, words := range want {
		for _, word := range words {
			if !strings.Contains(got[i], word) {
				t.Errorf("message %q does not name %q", got[i], word)
			}
		}
	}
}

// repo is a repository with skill files.
type repo string

func (r repo) write(t *testing.T, path, text string) {
	t.Helper()
	path = filepath.Join(string(r), path)
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func (r repo) skill(t *testing.T, path, moniker string) {
	t.Helper()
	r.write(t, path, "---\nname: "+moniker+"\ndescription: d\n---\n\nText.\n")
}

func body(location, family, owner string, agent bool) spec.Opaque {
	b := spec.Opaque{"description": "d", "location": location, "family": family}
	if owner != "" {
		b["owner"] = owner
	}
	if agent {
		b["agent"] = map[string]any{}
	}
	return b
}

func TestASkillHasItsFile(t *testing.T) {
	plugin := plugintest.Start(t, "./cmd/serve", nil)
	r := repo(t.TempDir())
	r.skill(t, "good/SKILL.md", "good")
	r.write(t, "good/references/more.md", "More.\n")
	r.skill(t, "helper.md", "helper")
	r.write(t, "nameless/SKILL.md", "Text.\n")
	r.skill(t, "Bad_Name/SKILL.md", "Bad_Name")
	r.skill(t, "moved/SKILL.md", "other")
	r.skill(t, "moved.md", "other")
	r.skill(t, "SKILL.md", "rootless")
	r.skill(t, "good/guide.md", "guide")
	r.skill(t, "extra/SKILL.md", "extra")
	r.write(t, "extra/references/notes.txt", "Notes.\n")

	composed := map[string][]spec.Ref{"box": {"ns.app"}}
	// `owner:` names a candy of the node's own project, so neither of these composes it.
	foreign := map[string][]spec.Ref{"box": {"app", "other.app"}}
	const skill, agent = "skill of the candy app", "agent definition of the candy app"
	for _, c := range []struct {
		location string
		agent    bool
		always   []string // what is wrong whether or not a stack composes the owner
		composed []string // what is wrong only when one does
	}{
		{location: "good/SKILL.md"},
		{location: "helper.md", agent: true},
		{location: "missing/SKILL.md", composed: []string{skill, "no file", "missing/SKILL.md"}},
		{location: "missing.md", agent: true, composed: []string{agent, "no file", "missing.md"}},
		{location: "extra/SKILL.md", composed: []string{skill, "notes.txt"}},
		{location: "nameless/SKILL.md", always: []string{skill, "names no moniker"}},
		{location: "Bad_Name/SKILL.md", always: []string{skill, `"Bad_Name"`, "no #Name"}},
		{location: "moved/SKILL.md", always: []string{skill, `"other"`, `"moved"`}},
		{location: "moved.md", agent: true, always: []string{agent, `"other"`, `"moved"`}},
		{location: "SKILL.md", always: []string{skill, "<moniker>/SKILL.md"}},
		{location: "good/guide.md", always: []string{skill, "<moniker>/SKILL.md"}},
		{location: "good/SKILL.txt", agent: true, always: []string{agent, "<moniker>.md"}},
	} {
		for name, stack := range map[string]map[string][]spec.Ref{"composed": composed, "foreign": foreign} {
			t.Run(c.location+" "+name, func(t *testing.T) {
				want := c.always
				if want == nil && name == "composed" {
					want = c.composed
				}
				got := validate(t, plugin, spec.ValidateInput{Identity: "ns.guide", Repo_root: spec.Directory(r), Stack: stack,
					Body: body(c.location, "core", "app", c.agent)})
				if want == nil {
					expect(t, got)
				} else {
					expect(t, got, append(want, "D-SKILL-3"))
				}
			})
		}
	}
	expect(t, validate(t, plugin, spec.ValidateInput{Identity: "guide", Repo_root: spec.Directory(r),
		Body: body("moved/SKILL.md", "core", "", false)}), []string{"the skill:", `"moved"`, "D-SKILL-3"})
}

func TestSkillsDoNotShareAMoniker(t *testing.T) {
	plugin := plugintest.Start(t, "./cmd/serve", nil)
	here := repo(t.TempDir())
	here.skill(t, "same/SKILL.md", "same")
	here.skill(t, "same.md", "same")

	// name is the other node's name in the load: `second` is of the same project, `ns.second` of another one.
	ask := func(name string, agent bool, other spec.KindNode, stack map[string][]spec.Ref) []string {
		location := "same/SKILL.md"
		if agent {
			location = "same.md"
		}
		other.Identity, other.Reference = "second", map[string]spec.Ref{}
		if other.Kind == "" {
			other.Kind = "skill"
		}
		return validate(t, plugin, spec.ValidateInput{Identity: "first", Repo_root: spec.Directory(here), Stack: stack,
			Body: body(location, "core", "app", agent), Node: map[string]spec.KindNode{name: other}})
	}
	at := func(location, family, owner string, agent bool) spec.KindNode {
		return spec.KindNode{Body: body(location, family, owner, agent)}
	}
	both := map[string][]spec.Ref{"box": {"app", "lib", "ns.lib"}}
	apart := map[string][]spec.Ref{"box": {"app"}, "pod": {"lib", "ns.lib"}}

	// The other node's file is nowhere: its location is all the rule needs.
	expect(t, ask("ns.second", false, at("b/same/SKILL.md", "tool", "lib", false), both), []string{"candy app", `"same"`, "ns.second", "candy lib", "box", "D-SKILL-3"})
	expect(t, ask("second", false, at("b/same/SKILL.md", "tool", "lib", false), apart))
	expect(t, ask("second", false, at("b/same/SKILL.md", "core", "lib", false), apart), []string{`"same"`, "second", "family core", "D-SKILL-4"})
	expect(t, ask("second", false, at("b/same/SKILL.md", "core", "", false), nil), []string{"second", "D-SKILL-4"})
	expect(t, ask("second", false, at("b/same/SKILL.md", "core", "lib", false), both), []string{"D-SKILL-3"}, []string{"D-SKILL-4"})
	expect(t, ask("second", false, at("b/other/SKILL.md", "core", "lib", false), both))
	expect(t, ask("second", true, at("b/same.md", "core", "lib", true), both), []string{"agent definition", "D-SKILL-3"}, []string{"agent definition", "D-SKILL-4"})
	expect(t, ask("second", false, at("b/same.md", "core", "lib", true), both)) // an agent definition is no skill

	// Two projects of a load may each have the skill, such as one repository at two revs, until a stack composes both.
	expect(t, ask("ns.second", false, at("b/same/SKILL.md", "core", "lib", false), apart))
	expect(t, ask("ns.second", false, at("b/same/SKILL.md", "core", "lib", false), both), []string{"ns.second", "D-SKILL-3"})

	// A node of another kind is no skill, whatever its body says, and a field of a later release is no error.
	source := at("b/same/SKILL.md", "core", "lib", false)
	source.Kind = "source"
	expect(t, ask("second", false, source, both))
	later := at("b/same/SKILL.md", "core", "lib", false)
	later.Body["added_later"] = 1
	expect(t, ask("second", false, later, nil), []string{"D-SKILL-4"})

	// A value the rule needs and cannot read is an error naming both nodes.
	for field, value := range map[string]any{"location": "/srv/SKILL.md", "family": "No Name", "owner": "No Name"} {
		odd := at("b/same/SKILL.md", "core", "lib", false)
		odd.Body[field] = value
		expect(t, ask("ns.second", false, odd, both), []string{"ns.second", "first", field})
	}
}
