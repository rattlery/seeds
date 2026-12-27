# Planted bugs

Do the contracts in these packages refuse a wrong program? We planted 60 bugs by hand, 12 in each of `hex`, `base64` and `semver` 0.3.2 and `varint` and `luhn` 0.1.3, and ran the proof on each.

## Result

We planted 60 bugs by hand in five of our own proved packages: 56 broke a promise in a public function's contract and the proof check refused all 56, while the other four could change only which error comes back, and two of those passed.

[results.csv](results.csv) lists every bug with an input that breaks it. The patches are in [patches](patches).

Of the four error changes, two in `base64` were refused because a private helper has a contract of its own.

## What this does not show

- It is not a detection rate. We wrote the bugs ourselves and aimed each at a contract.
- No harmless rewrites were run, so we do not know how often a correct change is refused.
- The breaking inputs were checked in a small Python model of each function, not by running the Rattle code.
- A refusal means the proof no longer fits the code. It does not always point to the bug.
- A proof only guards what a contract says. All 12 `semver` bugs are in `compare` and its helpers. `parse`, among others, has no contract. Some contracts are loose: `hex::high_nibble` only promises a result of at most 15.

## Repeat it

You need x86-64 Linux with AVX2, Bazel (Bazelisk works) and gcc. In a clone of this repo, run:

```sh
planted-bugs/run.sh .
```

The script downloads the Rattle toolchain and checks its hash. It first proves each unchanged package, then each bug. It writes `results.csv` and the logs to `~/.cache/planted-bugs`, or to a folder you give as the second argument. Run it again to resume. To use your own Rattle workspace with `build/rattle` in it, set `RATTLE`.

To apply one patch by hand:

```sh
git apply planted-bugs/patches/hex/01-digit-le.patch
```
