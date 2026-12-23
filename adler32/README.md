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

The Rattle build proves the code is memory safe and free of undefined behaviour. This holds in the Rust dialect, where overflow, bad index and division by zero panic.

Tested, not proved:

- Output matches known Adler-32 vectors, including the empty input.
- Incremental updates match the one-shot checksum at every split point.
- The checksum matches a plain sum-and-modulo reference on long inputs.
- The checksum differs when any single byte of a sample changes.

Licence: Apache-2.0.
