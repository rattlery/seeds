# murmur3

MurmurHash3 32-bit (x86) with a seed, for hash tables, sharding and bloom filters.

```
rtly add rattlery/murmur3
```

```rust
use murmur3::murmur3_32;

fn main() {
    assert!(murmur3_32(b"test", 0) == 0xba6bd213);
}
```

## What is checked

Proved by the Rattle build:

- Memory safe.
- No undefined behaviour.
- Both hold in the Rust dialect, where overflow, bad index and division by zero panic.

Tested, not proved:

- Output matches published MurmurHash3 x86 32-bit test vectors for several seeds and lengths.
- All four tail lengths (0 to 3 bytes beyond a block) are covered.
- The seed changes the hash, and the same input and seed always give the same hash.
- Changing any one byte of a sample changes the hash.

Licence: Apache-2.0.
