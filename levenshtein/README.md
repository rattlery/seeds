# levenshtein

Levenshtein edit distance for strings, bytes and any slice of comparable items.

```
rtly add github.com/rattlery/levenshtein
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

It also proves that `distance`, `distance_bytes` and `within` answer by the recursive definition of edit distance for every pair of inputs, counted in characters for text and in bytes for slices of bytes. That definition is `specs/Levenshtein.antt`. For `distance` and `distance_bytes` it proves symmetry, zero exactly for equal inputs, and the bounds of length difference and longer length. These claims hold whenever the call returns. That every call returns is not proved.

Tested, not proved:

- `distance_slices` on arbitrary comparable items.
- The triangle inequality, across a set of sample words.

Licence: Apache-2.0.
