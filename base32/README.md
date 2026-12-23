# base32

RFC 4648 base32, padded and unpadded, with strict decoding.

```
rtly add github.com/rattlery/base32
```

```rust
use base32::{decode, encode};

fn main() {
    let text = encode(b"foobar");
    assert!(text == "MZXW6YTBOI======");
    match decode(&text) {
        Ok(bytes) => assert!(bytes.len() == 6),
        Err(_) => {}
    }
}
```

## What is checked

The Rattle build proves the code is memory safe and free of undefined behaviour. This holds in the Rust dialect, where overflow, bad index and division by zero panic.

Tested, not proved:

- `decode` returns what `encode` wrote, padded and unpadded, for every length up to 40.
- Output matches the RFC 4648 base32 test vectors.
- Output length is `8 * ceil(n / 5)` padded and `ceil(8n / 5)` unpadded.
- Decoding rejects bad bytes, lowercase, impossible lengths, wrong or misplaced padding and non-zero trailing bits.

Licence: Apache-2.0.
