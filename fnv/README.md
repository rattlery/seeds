# fnv

FNV-1 and FNV-1a hashes in 32 and 64 bits, with incremental hashing for FNV-1a.

```
rtly add github.com/rattlery/fnv
```

Without rtly (in deps it is just `fnv`):

```
cargo rattle add rattlery__fnv --index https://files.rattlery.com/rattle-index/
```

```rust
use fnv::{fnv1a_32, Fnv1a64};

fn main() {
    assert!(fnv1a_32(b"foobar") == 0xbf9cf968);
    let mut h = Fnv1a64::new();
    h.update(b"foo");
    h.update(b"bar");
    assert!(h.finish() == 0x85944171f73967e8);
}
```

## What is checked

The Rattle build proves the code is memory safe and free of undefined behaviour. This holds in the Rust dialect, where overflow, bad index and division by zero panic.

It also proves that `fnv1_32`, `fnv1_64`, `fnv1a_32` and `fnv1a_64` return the published FNV recurrence (written in `specs/Fnv.antt`) for every input, and that feeding the bytes to `update` of `Fnv1a32` or `Fnv1a64` in pieces gives the same result as one go. For each of those four functions, the hash of two joined parts is the hash of the first part carried on over the second.

It also proves that every function returns and never panics, for every input, unless memory or stack runs out.

Tested, not proved:

- Output matches the published FNV test vectors for the empty input, `a` and `foobar`.
- FNV-1 and FNV-1a differ on multi-byte input, and changing any byte of a sample changes the hash.

Licence: Apache-2.0.
