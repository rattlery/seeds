# rattleindex

Writes a static package index for cargo rattle from our published libraries.

## Zip rule 1

A zip is made from the signed archive alone, so anyone can rebuild it and get the same hash.

1. The archive is the unpacked tar that the log entry names by its SHA-256.
2. The name is `namePrefix` from `names.go`, then the last part of the full name. A crate is the name with each dash as an underscore.
3. `BUILD.bazel` is left out.
4. `Rattle.json` is added. It is one line of compact JSON with a final newline: `name`, `version`, and `crates` with one crate, whose `path` is `.` and whose `deps` is `["std"]`.
5. `NOTICE` is added, with the words in `translate.go`. It names the full name, version and SHA-256 and links this page.
6. Every entry is `NAME-VERSION/` followed by its path. There are no folder entries. Entries are in byte order of their path.
7. Entries are stored, not compressed. Times, attributes, extra fields and comments are zero or empty. The creator and reader versions are 20. There is no data descriptor.

A change to any of this is a new rule number and applies only to versions not yet listed.

## Lines

Zips are served as `archives/OWNER/NAME-VERSION.zip`. A line's `repository` is the package's folder and its description ends in the full name.

## Checks

Run the index validator's `lint` on the folder and its `archive` on each listed line. Its `check` judges pull requests on a shared index, with a limit on new names, so it does not apply here.
