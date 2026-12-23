# utf8

UTF-8 validation with error position, char counting, and lossless decode and encode.

Install:

`rtly add github.com/rattlery/utf8`

```rust
use utf8::{decode, encode, validate};

fn main() {
    let bytes = "h\u{e9}llo".as_bytes();
    match validate(bytes) {
        Ok(()) => {
            if let Ok(chars) = decode(bytes) {
                let again = encode(&chars);
                assert!(again == bytes.to_vec());
            }
        }
        Err(e) => {
            let _ = (e.valid_up_to, e.error_len);
        }
    }
}
```

## What is checked

The Rattle build proves the code is memory safe and free of undefined behaviour in the Rust dialect.

Tested, not proved:

- Overlong forms, surrogates and values above U+10FFFF are rejected.
- Error position and length follow the maximal-prefix rule.
- Truncated input is reported with an error length of 0.
- Decoding then encoding returns the original bytes.
- Every char encodes to the standard UTF-8 bytes.
- Char counts match known vectors.

## Licence

Apache-2.0.
