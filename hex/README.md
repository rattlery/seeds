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

The build also proves that `decode` returns exactly the bytes given to `encode_lower` or `encode_upper`, that the text is twice as long as the input, and that `decode` refuses odd lengths and non-hex characters. The definitions behind these claims are in `specs/Hex.antt`.

Tested, not proved:

- output matches the RFC 4648 base16 test vectors
- lower and upper output differ only in letter case
- which of the two errors `decode` returns

Licence: Apache-2.0.
