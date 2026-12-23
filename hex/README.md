# hex

Hex encoding in lower or upper case, with strict decoding.

```
rtly add github.com/rattlery/hex
```

```rust
use hex::{decode, encode_lower};

let text = encode_lower(&[0xde, 0xad]);
assert!(text == "dead");
match decode(&text) {
    Ok(bytes) => assert!(bytes.len() == 2),
    Err(_) => {}
}
```

## What is checked

The Rattle build proves the code is memory safe and free of undefined behaviour. This holds in the Rust dialect, where overflow, bad index and division by zero panic.

Tested, not proved:

- encode then decode returns the input for every byte and short lengths
- output matches the RFC 4648 base16 test vectors
- lower and upper output differ only in letter case
- decode accepts both cases
- decode rejects odd length and non-hex bytes

Licence: Apache-2.0.
