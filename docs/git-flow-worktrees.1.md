# git-flow-worktrees(1)

## NAME
git-flow-worktrees - choose a worktree and copy its path

## SYNOPSIS
`git flow worktrees`

## DESCRIPTION
Lists the repository worktrees and prompts for one selection. The selected path is copied to the clipboard and printed with its branch and expected plan directory.

Clipboard support is attempted through `wl-copy`, `pbcopy`, `xclip`, or `xsel`, in that order.

## EXIT STATUS
0 on success; non-zero if worktrees cannot be listed, selection is invalid, or no supported clipboard tool is available.

## SEE ALSO
`git-flow(1)`, `git-flow-start(1)`
