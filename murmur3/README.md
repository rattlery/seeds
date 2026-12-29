# murmur3

MurmurHash3 32-bit (x86) with a seed, for hash tables, sharding and bloom filters.

```
rtly add github.com/rattlery/murmur3
```

Without rtly (in deps it is just `murmur3`):

```
cargo rattle add rattlery__murmur3 --index https://files.rattlery.com/rattle-index/
```

```rust
use murmur3::murmur3_32;

fn main() {
    assert!(murmur3_32(b"test", 0) == 0xba6bd213);
}
```

## What is checked

The Rattle build proves the code is memory safe and free of undefined behaviour. This holds in the Rust dialect, where overflow, bad index and division by zero panic.

It also proves that, for every input and seed, `murmur3_32` returns MurmurHash3 x86 32-bit as published: the four-byte little-endian blocks, the tail, the length (modulo 2^32) and the final mix. It proves too that `tail_len` and `body_len` return how many bytes are left over and how many are in whole blocks.

It also proves that every function returns and never panics, for every input, unless memory or stack runs out.

Tested, not proved:

- Output matches published MurmurHash3 x86 32-bit test vectors for several seeds and lengths.
- Two different seeds give different hashes for a sample input.
- Changing any one byte of a sample changes the hash.

Licence: Apache-2.0.
