# levenshtein

Levenshtein edit distance for strings, bytes and any slice of comparable items.

```
rtly add github.com/rattlery/levenshtein
```

Without rtly (in deps it is just `levenshtein`):

```
cargo rattle add rattlery__levenshtein --index https://files.rattlery.com/rattle-index/
```

```rust
use levenshtein::distance;

fn main() {
    assert!(distance("kitten", "sitting") == 3);
    assert!(distance("", "abc") == 3);
}
```

## What is checked

The Rattle build proves the code is memory safe and free of undefined behaviour. This holds in the Rust dialect, where overflow, bad index and division by zero panic.

It also proves that `distance`, `distance_bytes` and `within` answer by the recursive definition of edit distance for every pair of inputs, counted in characters for text and in bytes for slices of bytes. That definition is `specs/Levenshtein.antt`. For `distance` and `distance_bytes` it proves symmetry, zero exactly for equal inputs, and the bounds of length difference and longer length.

It also proves that every function returns and never panics, for every input, unless memory or stack runs out. For `distance_slices` this assumes that the item's `eq` returns and never panics.

Tested, not proved:

- `distance_slices` on arbitrary comparable items.
- The triangle inequality, across a set of sample words.

Licence: Apache-2.0.
