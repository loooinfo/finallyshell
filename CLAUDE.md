# Finallyshell

An SSH client in Go laid out like FinalShell, with vertical session tabs.
UI: MyGo 1.0 native UI (`github.com/egoist/mygo/ui`); terminal: MyGo's
terminal plugin (libghostty-vt). Views run once and follow the state through
the helpers of `internal/app/state.go`. See docs/en/development.md for that
("How the views follow the state") and the package layout.

## Personal fork releases

The default `custom` branch of `loooinfo/finallyshell` carries personal
features and fixes; `main` tracks upstream. Before each personal release:

- Fetch the latest upstream `main` and stable release. Check the related
  PRs and actual upstream code, including equivalent implementations made
  through other commits. A closed PR is not proof of a merge.
- Update both READMEs to list only additions and fixes still absent from
  upstream. Once upstream includes a feature, remove it from the fork's
  differences. If only part was merged, describe only the remaining delta.
- Group each feature’s capabilities and compatibility fixes under that
  feature, with its corresponding PR. Do not repeat them in umbrella entries.
- Record the comparison commit and review date. Distinguish upstream
  `main` from its latest stable release and from the release's source base.
- Write new release notes around the remaining fork changes. Do not repeat
  merged contributions as fork-only features. Preserve historical notes
  as records of the versions and upstream bases they described.
- Use Chinese in the default `README.md`, with English in `README.en.md`.
  Keep `README.zh-CN.md` as a compatibility link to the Chinese homepage.
- Publish each new personal release as a regular GitHub release with
  `--latest`, and verify `/releases/latest` points to its tag. GitHub
  prereleases cannot carry the Latest label.
- Keep public copy objective and bilingual. Identify the repository and
  maintainer; avoid conversation terms such as "we", "our", "this round"
  or instructions addressed to the user and assistant.
- Use the highest published upstream base version (including previews)
  plus `0.0.1`. Keep that base for personal revisions and increase only
  the `-custom.YYYYMMDD.N` suffix. Keep automatic updates disabled.
  See docs/en/development.md, Releasing.

## Repository rules

Use English for branch names, commit messages, PR titles and PR bodies.
Code comments and user-facing strings in `locales/` follow their own
language as usual.

### Branches: Conventional Branch

`<type>/<short-description>`, lowercase, words joined by hyphens:

- `feature/` new features, `bugfix/` fixes, `hotfix/` urgent fixes,
  `release/` release preparation, `chore/` everything else (docs, deps,
  CI, refactors, tests).
- Examples: `feature/sftp-rename`, `bugfix/ctrl-c-forwarding`,
  `chore/test-split-dividers`.
- Never commit to `main` directly; open a PR.

### Commits: Conventional Commits 1.0

`<type>(<optional scope>): <description>`, imperative, lowercase start, no
trailing period, at most about 72 characters. Types: `feat`, `fix`,
`docs`, `style`, `refactor`, `perf`, `test`, `build`, `ci`, `chore`,
`revert`. Breaking changes use `!` after the type or a `BREAKING CHANGE:`
footer. Scopes are package or area names: `app`, `sshx`, `remotefs`,
`monitor`, `config`, `widgets`, `locales`, `terminal`, `settings`.

### Issues first

Work is issue-driven; the `issue-workflow` skill
(`.claude/skills/issue-workflow/`) has the whole loop. The rules:

- Before code, research the problem's possible solutions and write the
  chosen one, with the options and acceptance criteria, into a GitHub
  issue. Ask the owner only about product decisions, with a
  recommendation.
- Every PR has an issue. No issue yet, even for a small follow-up: open
  one first.
- One issue, one branch, one PR.

### Pull requests

- The title is a Conventional Commit line, as it becomes the squash commit.
- The body follows `.github/pull_request_template.md`: what changed and why,
  and how it was tested.
- The body links its issue: `Closes #N` when the PR resolves it, so the
  merge closes the issue; `Refs #N` when it resolves only part of it, or
  follows up a closed one.
- PRs are squash-merged into `main`, never merge commits or rebase merges.
  The squash commit is the PR title plus ` (#PR)`, and its message keeps
  the `Closes #N` line.

## Working on the code

- `go test -race ./...` must pass. UI code is tested with `ui.NewTester`
  (headless; `tt.Image()` gives a frame for screenshots, `SHOT_DIR=dir`
  makes the tests save theirs).
- `TestSSH` in `internal/app` runs against a real server when
  `FINALLYSHELL_TEST_SSH=user:password@host:port` is set.
- New UI text goes in `locales/en.json` and `locales/zh-Hans.json`, then
  `go tool mygo generate`; commit the regenerated `locales/catalog_gen.go`.
- Run `go vet ./...` and `go tool mygo vet` before committing.
- Views read app state through `a.live`, handlers change it through `a.on`
  (or call `a.changed()`), and goroutines only through `App.post`.
- Docs: behavior goes in `features.md`, files and settings keys in
  `configuration.md`, building and the code in `development.md`, each in
  `docs/en/` and `docs/zh-CN/`: change both languages together, keeping
  the same headings in the same order. `README.md` (Chinese) and
  `README.en.md` (English)
  show the headline features and must say the same thing; when a scene
  they show changes, run `go run ./tools/screenshots` and commit
  `docs/screenshots/`.
