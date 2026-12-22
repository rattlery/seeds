# seeds

The starter packages for Rattlery, written in Rattle and published with rtly. Public under Apache-2.0, so write every file as public.

## Where things are

| Path | What |
| --- | --- |
| Package folders | One package each: src/, proofs/, BUILD.bazel, package.json, its own README. |
| docs/packages.md | The package list. |
| signatures/ | One owner signature per published version, made offline. |
| tools/mkpkg | Packs one package into a canonical archive and signs what CI built. Go. Builds against the core version pinned in its go.mod. |
| .github/workflows | gate, the publish workflow, build checks, yank and the BCR resolve check. |
| .config/ | Lint configs, copied from the org's shared set. |

MODULE.bazel and .bazelrc stay at the root because Bazel reads them there.

## Commands

- `make gate` runs every check. The pre-push hook runs it.
- The `seeds` workflow publishes the packages. Run it from Actions.

## Hard rules

- Commit subjects are Conventional Commits. Never skip a hook.
- No local paths, no private repo names and no private terms in any file.
- The owner key never enters CI, a secret or this repo. Only its signatures are committed.
- Every package carries proofs. A package whose proofs fail is not published.
- Code carries almost no comments.
