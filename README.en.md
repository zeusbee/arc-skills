# arc-skills

[简体中文](README.md) · English

Three independent Codex skills for three different decisions: `clean-code` helps you decide whether to merge a change, `code-refactoring` helps you change an implementation without changing its behavior, and `ddd` turns business rules into a design or a runnable project.

## Choose a skill

| Task | Entry point | What you get |
| --- | --- | --- |
| Review a diff, a PR, or legacy code with little test coverage | [clean-code](clean-code/SKILL.md) | A read-only review by default. The merge recommendation separates demonstrated blockers from suggestions and open questions. |
| Split a long function, move a responsibility, or simplify a branch | [code-refactoring](code-refactoring/SKILL.md) | A baseline for outputs, errors, and side effects, followed by small, verified changes. Asking for a plan does not authorize edits. |
| Migrate an existing system to DDD, turn a PRD into a design, or start a project | [ddd](ddd/SKILL.md) | An [incremental migration path](ddd/references/migrate.md), a [design that maps requirements to acceptance tests](ddd/references/prd-design.md), or a [runnable four-layer Go project](ddd/references/initialize.md). |

## Use with Codex

```sh
git clone https://github.com/zeusbee/arc-skills.git
cd arc-skills
```

To try a skill without installing it, open this directory in Codex and reference its `SKILL.md` in your prompt. To reuse one in another project, copy the **entire skill directory** into that project's `.agents/skills/`, keeping resources such as `references/` and `assets/` together. Do not overwrite an existing skill with the same name. Once Codex loads the skill in the target project, invoke it as `$clean-code`, `$code-refactoring`, or `$ddd`. The skill guides and supporting notes are written in Chinese.

Example prompts:

- **Review:** “Use `clean-code/SKILL.md` to review the diff below. Start with a merge recommendation. If you find a regression, give an input that distinguishes the old behavior from the new.”
- **Refactor:** “Use `code-refactoring/SKILL.md` to split the batch function below. Preserve notification order, the point at which processing stops on failure, and the count of successful notifications.”
- **Design:** “Use `ddd/SKILL.md` to turn the ticket-claim PRD below into a technical design. Explain what happens when two agents claim the same ticket and flag any rules the PRD leaves open. Do not write code yet.”

## Run the offline examples

Run the commands below from the repository root. Each exercise is independent and does not need an external service.

**Review and refactoring.** Use Python 3 or the Go toolchain for the corresponding exercise:

```sh
python3 clean-code/references/examples/python/pick_list_seam.py -v
go test -count=1 -v code-refactoring/references/examples/restock_test.go
```

Python should report `Ran 3 tests` and `OK`: the tests can catch a missing label even when the item count is correct. Go should report `PASS`: the same assertions check notification order and failure behavior in the original implementation and two refactoring stages. See the [review examples for Go, Python, Java, TypeScript, C++, and SQL](clean-code/references/examples/README.md) for more.

**Start a DDD project.** Requires Python 3.8+ and Go 1.20+. The `helpdesk-demo` directory must not already exist; the initializer refuses to overwrite it.

```sh
python3 ddd/scripts/init_go.py ./helpdesk-demo --module example.com/team/helpdesk &&
  (cd helpdesk-demo && go test ./... && go run ./cmd/desk)
```

After the tests pass, the CLI prints `case-42 claimed by agent-7`. The claim passes through the user interface, application, domain, and infrastructure layers. The repository stores tickets only in process memory; there is no database, authentication, or cross-replica transaction. This is a runnable modeling example, not a production ticket service.
