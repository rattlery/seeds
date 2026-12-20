# levenshtein

Levenshtein edit distance for strings, bytes and any slice of comparable items.

```
rtly add rattlery/levenshtein
```

```rust
use levenshtein::distance;

fn main() {
    assert!(distance("kitten", "sitting") == 3);
    assert!(distance("", "abc") == 3);
}
```

## What is checked

Proved by the Rattle build:

- Memory safe.
- No undefined behaviour.
- Both hold in the Rust dialect, where overflow, bad index and division by zero panic.

Tested, not proved:

- Known distances such as `kitten` to `sitting` are exact.
- The distance to the same input is zero, and it is symmetric.
- The triangle inequality holds across a set of sample words.
- The distance is at least the length difference and at most the longer length.
- Distance is counted in characters, not bytes, and `within` agrees with `distance`.

Licence: Apache-2.0.
