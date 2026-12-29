# seeds

The starter packages for Rattlery, written in Rattle and published with rtly. Public under Apache-2.0, so write every file as public.

## Where things are

| Path | What |
| --- | --- |
| Package folders | One package each: src/, proofs/, BUILD.bazel, package.json, its own README. src/lib.rt has no dialect and re-exports src/all.rt, which holds the code. .github/plain-callers/ calls each one from a plain app. |
| docs/packages.md | The package list. |
| tools/mkpkg/rattleindex | Writes the static cargo rattle index of our libraries from their published archives. `go -C tools/mkpkg run ./rattleindex -out <copy of the served folder>` only appends to what is there. |
| signatures/ | One owner signature per published version, made offline. |
| tools/mkpkg | Packs one package into a canonical archive and signs what CI built. Go. Builds against the core version pinned in its go.mod. |
| .github/workflows | gate, the publish workflow, build checks, yank and the BCR resolve check. |
| .config/ | Lint configs, copied from the org's shared set. |

MODULE.bazel stays at the root because Bazel reads it there.

## Commands

- `make gate` runs every check. The pre-push hook runs it.
- The `seeds` workflow publishes the packages. Run it from Actions.

## Publish a new version

The owner key has to sign it:

1. Run the `seeds` workflow on main. It builds and proves every unpublished version and uploads each as an artefact, and keeps a copy that the publishing run takes.
2. Where the owner key is, with rtly 0.13.0 or newer: `gh run download <run-id> -p '*.*.*' --dir out` into an empty `out`, then `go -C tools/mkpkg run . -sign ../../out`.
3. Merge the new files in `signatures/`, put a signed `vX.Y.Z` tag on that commit of main and run the workflow on the tag. It publishes the same bytes. On any other ref it refuses every signed version.

If a package changes after it was signed, delete its signature and start again. If the hub answers `BAD_SIGNATURE`, also delete its `seed-archive-` cache (`gh cache list`, `gh cache delete`).

## Hard rules

- Commit subjects are Conventional Commits. Never skip a hook.
- No local paths, no private repo names and no private terms in any file.
- The owner key never enters CI, a secret or this repo. Only its signatures are committed.
- Every package carries proofs. A package whose proofs fail is not published.
- Code carries almost no comments.
