# plugin-skill

The kind `skill`: a skill, or an agent definition, that a repository gives the harnesses.

## What it provides

- `kind:skill` — where a skill's file is, and which family it belongs to. The text stands in that file,
  never in `charly.yml`. A family is a group of skills that a marketplace publishes together.

`charly box validate` also compares the entry with its file and with the other skills. It refuses:

- a location that does not end in the skill's name. The name is `name` in the file's frontmatter, and the
  location is `<name>/SKILL.md`, or `<name>.md` for an agent definition;
- two skills of one project with one name in one `family`. A project you import may have the same name in
  the same family.

A candy is a part that boxes are made of, and a skill can belong to one. When a box or a deployment
includes that candy, the command refuses these too:

- a skill whose file is missing, or whose `references/` directory, beside the file, holds anything but
  `.md` files;
- two skills with one name, when one box or deployment includes both their candies. This holds for any two
  families, and for the candies of an imported project.

## Use it

The kind is built into charly, so a repository's `charly.yml` names it directly:

```yaml
my-skill:
  skill:
    description: What the skill covers and when to load it.
    location: .agents/skills/my-skill/SKILL.md
    family: core
    owner: my-candy     # optional: the candy the skill belongs to
    trigger: [deploy]   # optional: what a reader is about to do when the skill helps

my-reviewer:            # with `agent:`, an agent definition
  skill:
    description: What the agent does and when to start it.
    location: .agents/agents/my-reviewer.md
    family: core
    agent: {}
```

`description`, `location` and `family` are required. Run `charly box validate` in the repository's root to
check the entry.

Full reference: https://opencharly.ai/reference/plugin/github-com-opencharly-plugin-skill/plugin-skill/

## OpenCharly

**The hive coding tool for you and your agents.**

- Documentation: https://opencharly.ai
- Development happens in the [opencharly/opencharly](https://github.com/opencharly/opencharly) umbrella: its README is the development setup, its `AGENTS.md` is the rulebook.
- Issues: file them in this repository, through the org issue form.
