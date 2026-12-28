---
name: git-flow
description: Enforce NuPhorm's Git Flow workflow for development changes and manage feature, bugfix, release, hotfix, and other configured branches. Use before implementing changes, and when inspecting, starting, publishing, updating, finishing, or resolving a Git Flow operation.
---

# Git Flow

NuPhorm uses Git Flow. Keep development changes out of `develop` and the
production branch except for small, self-contained edits (see "Choose a branch
and checkout" below). An implementation request authorizes creating a local
topic branch when it is safe; it does not authorize publishing or finishing it.

`master` is the user's default production branch name, but projects may use
`main`. Neither name is preferred or morally superior; follow the project's
configured production branch and do not rename it to match a preference.

## Choose a branch and checkout

Match the setup to the work before writing anything:

- Make small, self-contained edits directly on `develop` when the working tree
  is clean and repository rules allow it. Skip the topic branch and worktree
  when neither would help.
- Start a topic branch in a separate worktree when `develop` already contains
  changes unrelated to the task, or when the work can proceed in parallel with
  what is checked out. Keep the session in the main checkout on `develop` and
  target the worktree explicitly.
- Start a topic branch in the main checkout for substantial, mostly sequential
  work, especially when it needs extensive builds or testing. Switch branches
  only when doing so will not disturb existing work; otherwise use a separate
  worktree.

## Inspect first

1. Read the repository's instructions and check `git status`, the current
   branch, worktrees, and relevant local and remote branches. Preserve existing
   changes; never stash, discard, reset, or clean them without permission.
2. Check whether `git flow` is installed and which implementation is present
   with `git flow version`. Consult `git flow <command> --help` for the
   installed version before using flags; git-flow-next, AVH, and other
   implementations differ.
3. Inspect Git Flow configuration with the implementation's own commands
   before choosing branch types, parents, merge strategies, or remotes. For
   git-flow-next use `git flow config list` and `git flow config status`;
   otherwise consult the command's help. Never run `git config`: reading or
   changing Git configuration is not allowed, and attempting either is
   forbidden. Shared and local configuration may differ. If configuration
   conflicts with the NuPhorm workflow below, stop and ask; do not change it
   to make an operation work.
4. If Git Flow is missing or uninitialized, explain the situation. Do not
   install it or run `git flow init` unless the user requests or approves it.
   Initialization can create branches or alter configuration; discuss the
   intended model, branch names, and configuration scope first.

## Work with branches

- Use `feature/` for features and `fix/` for bugfixes, starting from `develop`.
  Prefer `fix/` over `bugfix/`; if the configured prefix differs, stop and ask
  before changing configuration or using a different prefix. Use `hotfix/`
  for production hotfixes, starting from the configured production branch.
  Releases use `release/`, start from `develop`, and target the configured
  production branch.
- Reuse the current topic branch when it is appropriate for the requested work.
  Otherwise, before implementing, use the installed implementation's supported
  `git flow <type> start <name>` to create an appropriately named local branch.
  Check existing branches and worktrees first, then confirm and report the
  resulting branch. If existing changes or worktrees make switching unsafe, or
  the right branch is unclear, stop and ask rather than moving or discarding work.
- When a separate worktree is the right choice, prefer the installed Git Flow
  implementation's `--worktree` option, if supported. Place the worktree under
  the repository root's `.worktrees/` directory, using an explicit path option
  if available. Before creating it, ensure `.worktrees/` is ignored by Git:
  use an existing `.gitignore` rule or add a local rule to the repository's
  common Git directory `info/exclude` (resolve it with
  `git rev-parse --git-common-dir`). Verify with `git check-ignore`. Do not
  modify a shared `.gitignore` solely for a local worktree without
  authorization. If the implementation cannot create a worktree at the
  required path, consult its help and ask before choosing another approach.
- Keep the session anchored in the main checkout on `develop`; do not move the
  session into a topic worktree. Make and verify changes in the topic worktree
  using explicit paths or command working directories, not on `develop`. Do
  not switch an existing checkout to `develop` if that would disturb another
  branch or uncommitted work.
- Use `publish`, `update`, and other operations only when requested or
  necessary for the authorized task. Check the command's help and the
  repository's remote and branch-tracking state first. Do not rebase or
  rewrite a published branch without authorization.
- Finishing can merge into multiple branches, create tags, delete local or
  remote branches, update worktrees, and push depending on type, version, and
  configuration. Inspect the applicable help and configuration, explain the
  expected effects, and obtain explicit approval before finishing. Follow
  branch protection and PR requirements rather than merging around them.
- Do not push, publish, tag, delete branches, force operations, or modify a
  shared remote without explicit authorization. A request to start a branch
  alone does not authorize finishing or publishing it.
- Write commit messages following the conventional-commits skill.

## Conflicts and recovery

Stop on conflicts or unexpected state. Inspect `git status` and the tool's
instructions; explain the affected branches and files. Resolve only when the
correct resolution is clear and within the user's request; otherwise ask.
Use the installed operation's documented continue or abort command as
appropriate, and do not abort or discard existing work without authorization.

After an operation, verify the branch, working tree, and relevant refs. Report
what changed, including any merges, tags, pushes, retained branches, or
remaining conflicts.
