# hex

Hex encoding in lower or upper case, with strict decoding.

```
rtly add github.com/rattlery/hex
```

Without rtly (in deps it is just `hex`):

```
cargo rattle add rattlery__hex --index https://files.rattlery.com/rattle-index/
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

It also proves that `encode_lower` and `encode_upper` write every byte as two hex digits, high digit first, and that `decode` returns exactly the bytes they were given. `decode` accepts exactly the texts of even length that hold only hex digits, in lower, upper or mixed case. The definitions behind these claims are in `specs/Hex.antt`.

It also proves that every function returns and never panics, for every input its contract allows, unless memory or stack runs out.

Tested, not proved:

- Output matches the RFC 4648 base16 test vectors.
- Lower and upper output differ only in letter case.
- Which of the two errors `decode` returns.

Licence: Apache-2.0.
