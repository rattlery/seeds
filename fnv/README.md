# fnv

FNV-1 and FNV-1a hashes in 32 and 64 bits, one-shot and incremental.

```
rtly add github.com/rattlery/fnv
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

Tested, not proved:

- Output matches the published FNV test vectors for the empty input, `a` and `foobar`.
- The empty input hashes to the offset basis.
- Incremental hashing matches the one-shot hash at every split point.
- FNV-1 and FNV-1a differ on multi-byte input, and changing any byte of a sample changes the hash.

Licence: Apache-2.0.
