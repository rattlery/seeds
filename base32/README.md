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

The build also proves that `encode` and `encode_nopad` write exactly the RFC 4648 text, at its stated length, and that `decode` and `decode_nopad` return the encoded bytes and accept nothing the matching encoder could not have written. The definitions behind these claims are in `specs/Base32.antt`.

Tested, not proved:

- output matches the RFC 4648 base32 test vectors
- which error a refused text gets

Licence: Apache-2.0.
