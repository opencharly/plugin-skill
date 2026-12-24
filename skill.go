package skill

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/opencharly/sdk"
	"github.com/opencharly/sdk/candywalk"
	"github.com/opencharly/spec/spec"
)

// skill is what the rules read of a `skill` node: a skill, or an agent definition when its body has
// `agent:`. Another node's body may come from another release of this plugin, so no other field of it is
// looked at (D-ROLE-8).
type skill struct {
	name     spec.Ref        // in the load
	Location spec.RelPath    `json:"location"`
	Family   spec.Name       `json:"family"`
	Owner    spec.Name       `json:"owner"`
	Agent    json.RawMessage `json:"agent"`
}

func newSkill(name spec.Ref, body spec.Opaque) (skill, error) {
	s := skill{name: name}
	if err := decode(body, &s); err != nil {
		return s, err
	}
	for _, f := range []struct{ field, definition, value string }{
		{"location", "#RelPath", string(s.Location)}, {"family", "#Name", string(s.Family)}, {"owner", "#Name", string(s.Owner)},
	} {
		if _, written := body[f.field]; f.field == "owner" && !written {
			continue
		}
		if err := sdk.ValidateGenerated(f.definition, f.value); err != nil {
			return s, fmt.Errorf("%s: %w", f.field, err)
		}
	}
	return s, nil
}

func (s skill) agent() bool { return s.Agent != nil }

// String names what the node is, and its owner, in a message.
func (s skill) String() string {
	noun := "skill"
	if s.agent() {
		noun = "agent definition"
	}
	if s.Owner == "" {
		return noun
	}
	return noun + " of the candy " + string(s.Owner)
}

// ownerRef is the owner candy's name in the load: `owner:` names a candy of the project that defines the
// node (D-REF-6), so both stand under the same namespaces.
func (s skill) ownerRef() spec.Ref {
	if s.Owner == "" {
		return ""
	}
	return s.project() + spec.Ref(s.Owner)
}

// project is the part of the node's name that stands for the project which defines it: its namespaces, each
// with its dot. It is empty for the project of the call.
func (s skill) project() spec.Ref {
	return s.name[:strings.LastIndex(string(s.name), ".")+1]
}

// moniker is the name a harness knows the node by, which its location ends in: `<moniker>/SKILL.md`, or
// `<moniker>.md` for an agent definition. It is empty for a location of another form.
func (s skill) moniker() string {
	dir, file := path.Split(string(s.Location))
	if s.agent() {
		name, ok := strings.CutSuffix(file, ".md")
		if !ok {
			return ""
		}
		return name
	}
	if file != "SKILL.md" || dir == "" {
		return ""
	}
	return path.Base(dir)
}

// checkFile holds the node against its location and its file below root. A file that is not there, and
// one beside it that is no reference, are errors only of a skill that a stack composes.
func (s skill) checkFile(root spec.Directory, composed bool) error {
	name := s.moniker()
	if name == "" {
		form := "<moniker>/SKILL.md"
		if s.agent() {
			form = "<moniker>.md"
		}
		return fmt.Errorf("its location %s does not end in %s", s.Location, form)
	}
	// Read as an agent definition, a file is read without the references beside it.
	file, err := candywalk.ReadNodeBody(string(root), string(s.Location), s.agent() || !composed)
	switch {
	case err != nil:
		return err
	case file == nil && composed:
		return fmt.Errorf("there is no file at its location %s", s.Location)
	case file == nil:
		return nil
	}
	if err := sdk.ValidateGenerated("#Name", file.Moniker); err != nil {
		return fmt.Errorf("the frontmatter of %s has the name %q, which is no #Name", s.Location, file.Moniker)
	}
	if file.Moniker != name {
		return fmt.Errorf("the frontmatter of %s has the name %q, and the location ends in %q", s.Location, file.Moniker, name)
	}
	return nil
}

// rules checks a node against its file and against the other skill nodes of the load: D-VAL-27
// where a stack composes its owner, and D-VAL-29 within its family and its project. A shared moniker is
// reported at each of the nodes that have it. No file of another node is opened: its location says its moniker.
func rules(_ context.Context, node spec.ValidateInput) ([]string, error) {
	self, err := newSkill(node.Identity, node.Body)
	if err != nil {
		return nil, err
	}
	stacks := composing(node.Stack, self.ownerRef())
	var broken []string
	if err := self.checkFile(node.Repo_root, len(stacks) > 0); err != nil {
		broken = append(broken, fmt.Sprintf("the %s: %v (D-VAL-27)", self, err))
	}
	name := self.moniker()
	for _, at := range slices.Sorted(maps.Keys(node.Node)) {
		if node.Node[at].Kind != "skill" {
			continue
		}
		other, err := newSkill(spec.Ref(at), node.Node[at].Body)
		if err != nil {
			return nil, fmt.Errorf("the skill %s, which %s is compared with, cannot be read: %w", at, self.name, err)
		}
		if name == "" || other.moniker() != name || other.agent() != self.agent() {
			continue
		}
		if both := intersection(stacks, composing(node.Stack, other.ownerRef())); len(both) > 0 {
			broken = append(broken, fmt.Sprintf("the %s has the moniker %q, as %s has, the %s, and %s composes both (D-VAL-27)",
				self, name, other.name, other, strings.Join(both, ", ")))
		}
		if other.Family == self.Family && other.project() == self.project() {
			broken = append(broken, fmt.Sprintf("the %s has the moniker %q, as %s has, and both are in the family %s (D-VAL-29)", self, name, other.name, self.Family))
		}
	}
	return broken, nil
}

// composing answers the stacks that compose a candy, sorted.
func composing(stack map[string][]spec.Ref, candy spec.Ref) []string {
	var names []string
	for _, name := range slices.Sorted(maps.Keys(stack)) {
		if candy != "" && slices.Contains(stack[name], candy) {
			names = append(names, name)
		}
	}
	return names
}

func intersection(a, b []string) []string {
	return slices.DeleteFunc(slices.Clone(a), func(name string) bool { return !slices.Contains(b, name) })
}

// decode reads a body into its kind's Go type.
func decode(body spec.Opaque, into any) error {
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, into)
}
