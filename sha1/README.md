# sha1

SHA-1 digest, one-shot and incremental. For checksums and legacy formats, not for new security uses.

```
rtly add github.com/rattlery/sha1
```

```rust
use sha1::{sha1, to_hex};

fn main() {
    assert!(to_hex(&sha1(b"abc")) == "a9993e364706816aba3e25717850c26c9cd0d89d");
}
```

## What is checked

The Rattle build proves the code is memory safe and free of undefined behaviour. This holds in the Rust dialect, where overflow, bad index and division by zero panic.

Tested, not proved:

- Digests match the FIPS 180 and well-known test vectors, including one million `a` bytes.
- Incremental updates match the one-shot digest at every split point and byte by byte.
- Inputs around the 55, 56, 63, 64 and 65 byte padding edges all match the incremental result.
- The digest is 20 bytes and the hex form is 40 lower-case characters.
- SHA-1 collisions are known, so use `sha256` where an attacker may choose the input.

Licence: Apache-2.0.
