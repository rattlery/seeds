# base64

RFC 4648 base64 and base64url, padded and unpadded, with strict decoding.

```
rtly add github.com/rattlery/base64
```

Without rtly (in deps it is just `base64`):

```
cargo rattle add rattlery__base64 --index https://files.rattlery.com/rattle-index/
```

```rust
use base64::{decode, encode};

let text = encode(b"foobar");
assert!(text == "Zm9vYmFy");
match decode(&text) {
    Ok(bytes) => assert!(bytes.len() == 6),
    Err(_) => {}
}

// Also: encode_nopad, encode_url, encode_url_nopad and the matching decode_* functions.
```

## What is checked

The Rattle build proves the code is memory safe and free of undefined behaviour. This holds in the Rust dialect, where overflow, bad index and division by zero panic.

It also proves that the four encoders write exactly the RFC 4648 text, at its stated length, and that each decoder returns the encoded bytes and accepts nothing the matching encoder could not have written. The definitions behind these claims are in `specs/Base64.antt`.

It also proves that every function returns and never panics, for every input its contract allows, unless memory or stack runs out.

Tested, not proved:

- Output matches the RFC 4648 test vectors.
- Which error a refused text gets.

Licence: Apache-2.0.
