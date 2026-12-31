# DESIGN.md — plugin-skill: the kind `skill`

The umbrella `DESIGN.md` holds the laws and the rules general to every word. This file holds the design of
the kind `skill`, which this repository serves. Its rules have ids of their own, `D-SKILL-<n>`.

**D-SKILL-1 The kind `skill` is a skill, or an agent definition when `agent:` is set, that a repository gives
the harnesses.** `description`, `location` and `family` are required; `owner:` names the candy the skill
belongs to, and `trigger:` what a reader is about to do when the skill helps. A skill's fields are authored,
never derived from the name of the node.

**D-SKILL-2 `location` names the node's file by its path in the repository, and its text never stands in the
node.** Its moniker is the `name` in that file's frontmatter, which must be a `#Name`; `location` ends in it:
`<moniker>/SKILL.md`, or `<moniker>.md` for an agent definition. A location that does not end so, and a
frontmatter name that is not the location's, are refused.

**D-SKILL-3 A skill whose `owner:` candy a stack composes has its file under the repository root, and every
file under the `references/` directory beside it is a `<stem>.md` file.** A missing file, or a file there that
is no reference, is a validation error naming the node and its owner. No two skills a stack composes share a
moniker, nor two of its agent definitions; the error names both nodes and their owners. An agent definition is
read without the references beside it.

**D-SKILL-4 Within one project, no two skills of a `family` share a moniker, nor two of its agent
definitions.** The error names both nodes.

**D-SKILL-5 A skill comes with its owner.** A skill's file is content of the stack that composes the candy its
`owner:` names. A stack that composes that candy gets the skill for each harness service it composes: the
skill's file and its `references/` files compile to `file:` actions that write `<moniker>/SKILL.md` and
`references/` beside it below that service's `skill_dir`, and an agent definition's file to one that writes
`<moniker>.md` below its `agent_dir`.

## Shapes

`schema/skill.cue` holds `#Skill`, the contract's `#SkillFields` with `agent:` making it an agent definition.
