# utf8

UTF-8 validation with error position, char counting, and lossless decode and encode.

```
rtly add github.com/rattlery/utf8
```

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

The Rattle build proves the code is memory safe and free of undefined behaviour. This holds in the Rust dialect, where overflow, bad index and division by zero panic.

It also proves what every public function returns: exactly the well-formed text of RFC 3629 is accepted (no overlong form, no surrogate, nothing above U+10FFFF), errors name the first bad sequence, decoding undoes encoding for every char, and counting and boundary checks follow the same definition.

Licence: Apache-2.0.
