# GIT-FLOW-AGENTS(1)

## NAME

git-flow-agents - Materialize and maintain agent documentation

## SYNOPSIS

**git-flow** **agents** **docs**

**git-flow** **agents** **clarify** *name*

## DESCRIPTION

The **agents** commands install the embedded agent documentation and maintain planning records under `docs/plans`.

## COMMANDS

**docs**
: Create missing conventions, planning, skill, and worktree directories and files. Then interactively create `AGENTS.md` from one of the embedded profiles. Existing files are preserved.

**clarify** *name*
: Create the next numbered clarification file under `docs/plans/<current-branch>/`. The plan directory must already exist, normally because the branch was started with **--docs**.

## EXAMPLES

```bash
git flow agents docs
git flow feature start account-settings --docs
git flow agents clarify scope-change
```

## SEE ALSO

**git-flow**(1), **git-flow-start**(1)
