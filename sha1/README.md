# sha1

SHA-1 digest, one-shot and incremental. For checksums and legacy formats, not for new security uses.

```
rtly add github.com/rattlery/sha1
```

Without rtly (in deps it is just `sha1`):

```
cargo rattle add rattlery__sha1 --index https://files.rattlery.com/rattle-index/
```

```rust
use sha1::{sha1, to_hex};

fn main() {
    assert!(to_hex(&sha1(b"abc")) == "a9993e364706816aba3e25717850c26c9cd0d89d");
}
```

## What is checked

The Rattle build proves the code is memory safe and free of undefined behaviour. This holds in the Rust dialect, where overflow, bad index and division by zero panic.

It also proves that `sha1` returns the FIPS 180-4 digest (for every input under 2^61 bytes, the lengths the standard covers), that `new`, any number of `update` calls and `finalize` give that digest of all the bytes fed, however they are cut, and that `to_hex` is the lower-case hex text. The specification in `specs/` is written from the standard.

It also proves that every function returns and never panics, for every input its contract allows, unless memory or stack runs out.

Tested, not proved:

- Digests match the FIPS 180 and well-known test vectors, including one million `a` bytes.

SHA-1 collisions are known, so use `sha256` where an attacker may choose the input.

Licence: Apache-2.0.
