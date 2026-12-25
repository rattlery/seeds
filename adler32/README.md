# adler32

Adler-32 checksum, one-shot and incremental.

```
rtly add github.com/rattlery/adler32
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

Proved: every checksum is the Adler-32 of RFC 1950, the two sums modulo 65521, for every input. Feeding the bytes to `Adler32` in pieces gives the same result as `checksum` in one go. The code is memory safe.

Tested, not proved: the known vectors, and that a changed byte in a sample changes the checksum.

Licence: Apache-2.0.
