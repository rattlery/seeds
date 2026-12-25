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

The Rattle build proves the code is memory safe and free of undefined behaviour in the Rust dialect.

It also proves that every hash equals the published FNV-1 or FNV-1a recurrence for every input, and that feeding the bytes in pieces gives the same result as in one go.

Licence: Apache-2.0.
