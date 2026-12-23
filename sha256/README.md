# sha256

SHA-256 (FIPS 180-4) with a one-shot function and an incremental hasher.

Install: `rtly add github.com/rattlery/sha256`

```rust
use sha256::{sha256, to_hex, Sha256};

let digest = sha256(b"abc");
let hex = to_hex(&digest);

let mut hasher = Sha256::new();
hasher.update(b"a");
hasher.update(b"bc");
let same = hasher.finalize();
```

## What is checked

The Rattle build proves the code is memory safe and free of undefined behaviour in the Rust dialect.

Tested, not proved:

- Output matches the FIPS 180-4 vectors for the empty message, "abc", the 448-bit and the 896-bit messages.
- Incremental hashing equals one-shot hashing for every length up to 130 bytes and every split point.
- Padding is correct around the 55, 56, 63, 64 and 65 byte boundaries.
- Hex output is lowercase and 64 characters long.

Licence: Apache-2.0
