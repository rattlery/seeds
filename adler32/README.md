# adler32

Adler-32 checksum, one-shot and incremental.

```
rtly add github.com/rattlery/adler32
```

Without rtly (in deps it is just `adler32`):

```
cargo rattle add rattlery__adler32 --index https://files.rattlery.com/rattle-index/
```

```rust
use adler32::{checksum, Adler32};

fn main() {
    assert!(checksum(b"Wikipedia") == 0x11E60398);
    let mut a = Adler32::new();
    a.update(b"Wiki");
    a.update(b"pedia");
    assert!(a.finish() == 0x11E60398);
}
```

## What is checked

The Rattle build proves the code is memory safe and free of undefined behaviour. This holds in the Rust dialect, where overflow, bad index and division by zero panic.

It also proves that every checksum is the Adler-32 of RFC 1950, the two sums modulo 65521, for every input, and that feeding the bytes to `Adler32` in pieces gives the same result as `checksum` in one go.

It also proves that every function returns and never panics, for every input, unless memory or stack runs out.

Tested, not proved:

- Output matches the known vectors.
- A changed byte in a sample changes the checksum.

Licence: Apache-2.0.
