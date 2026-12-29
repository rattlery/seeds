# sha256

SHA-256 (FIPS 180-4) with a one-shot function and an incremental hasher.

```
rtly add github.com/rattlery/sha256
```

Without rtly (in deps it is just `sha256`):

```
cargo rattle add rattlery__sha256 --index https://files.rattlery.com/rattle-index/
```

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

The Rattle build proves the code is memory safe and free of undefined behaviour. This holds in the Rust dialect, where overflow, bad index and division by zero panic.

It also proves that `sha256` returns the FIPS 180-4 digest (for every input under 2^61 bytes, the lengths the standard covers), that `new`, any number of `update` calls and `finalize` give that digest of all the bytes fed, however they are cut, and that `to_hex` is the lower-case hex text. The specification in `specs/` is written from the standard.

It also proves that every function returns and never panics, for every input its contract allows, unless memory or stack runs out.

Tested, not proved:

- Output matches the FIPS 180-4 vectors for the empty message, "abc", the 448-bit and the 896-bit messages.

Licence: Apache-2.0.
