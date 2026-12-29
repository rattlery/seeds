# utf8

UTF-8 validation with error position, char counting, and lossless decode and encode.

```
rtly add github.com/rattlery/utf8
```

Without rtly (in deps it is just `utf8`):

```
cargo rattle add rattlery__utf8 --index https://files.rattlery.com/rattle-index/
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

It also proves what every public function returns: exactly the well-formed text of RFC 3629 is accepted (no overlong form, no surrogate, nothing above U+10FFFF), an error gives the position of the first bad sequence and its length, or length 0 when the text ends inside a character, decoding undoes encoding for every char, and encoding what `decode` returned gives back the same bytes. Counting follows the same definition, and `is_char_boundary` is true at the end of the input and at every byte outside 0x80 to 0xBF, which includes every place between two characters of well-formed text.

It also proves that every function returns and never panics, for every input its contract allows, unless memory or stack runs out.

Licence: Apache-2.0.
