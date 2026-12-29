# rattleindex

Writes a static package index for cargo rattle from our published libraries.

## Zip rule 1

A zip is made from the signed archive alone, so anyone can rebuild it and get the same hash.

1. The archive is the unpacked tar that the log entry names by its SHA-256.
2. The name is `namePrefix` from `names.go`, then the last part of the full name. The crate is that last part with each dash as an underscore, since the sources name it.
3. `BUILD.bazel` is left out.
4. `Rattle.json` is added. It is one line of compact JSON with a final newline: `name`, `version`, and `crates` with one crate, whose `path` is `.` and whose `deps` is `["std"]`.
5. `NOTICE` is added, with the words in `translate.go`. It names the full name, version and SHA-256, links the package's page on rattlery.dev and says how the entries are written.
6. Every entry is `NAME-VERSION/` followed by its path. There are no folder entries. Entries are in byte order of their path.
7. Entries are stored, not compressed. Times, attributes, extra fields and comments are zero or empty. The creator and reader versions are 20. There is no data descriptor.

A change to any of this is a new rule number and applies only to versions not yet listed.

## Lines

Zips are served as `archives/OWNER/NAME-VERSION.zip`. A line's `repository` is the package's folder and its description ends in the full name.

`from` is `github.com/rattlery/seeds/NAME` and `folder` is `NAME`. `commit` is the one that the hub's log entry of the version names as published from. `repository_id` is that of rattlery/seeds.

A version is listed once. A yank or unyank on the hub adds a `yank` line with the hub's reason, or an `unyank` line. When no listed version is good, the newest good one is added.

A listed line never changes, so run over a copy of the served folder, with the served `-base`. A run stops before it writes when the folder lacks a line that is served there. Give `-first` for the very first run, while nothing is served.

A package that can't be translated is named and skipped. The others are written and the exit code is 1.

## Page

`index.html` lists the packages for people who open the served address. It is built from the same entries as `search.json`. Its style is inline, with no script and no outside file. A browser shows it only if the files host's `Content-Security-Policy` allows an inline style.

Each entry of `search.json` has a `from`, the package's address. `cargo rattle add <address>` finds a package of a served index through it.

## Checks

Run the index validator's `lint` on the folder and its `archive` on each listed line. Its `check` judges pull requests on a shared index, with a limit on new names, so it does not apply here.
