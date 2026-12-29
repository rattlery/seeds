# percent-encoding

Percent-encode and strictly decode bytes for URL components and form data.

```
rtly add github.com/rattlery/percent-encoding
```

Without rtly (in deps it is just `percent_encoding`):

```
cargo rattle add rattlery__percent-encoding --index https://files.rattlery.com/rattle-index/
```

```rust
use percent_encoding::{decode, encode_component};

fn main() {
    let text = encode_component(b"a b/c");
    assert!(text == "a%20b%2Fc");
    match decode(&text) {
        Ok(bytes) => assert!(bytes == b"a b/c".to_vec()),
        Err(_) => {}
    }
}
```

## What is checked

The Rattle build proves the code is memory safe and free of undefined behaviour. This holds in the Rust dialect, where overflow, bad index and division by zero panic.

It also proves that `decode` returns the bytes given to `encode_component`, and `decode_form` those given to `encode_form`, for every input, and that the encoded text holds only unreserved characters and `%`, plus `+` in the form variant. `decode_string` refuses a text only if `decode` refuses it or its bytes are not UTF-8. The exact encoded and decoded forms are written out in `specs/PercentEncoding.antt`, and the code is proved to match them.

It also proves that every function returns and never panics, for every input its contract allows, unless memory or stack runs out.

Tested, not proved:

- Output matches the test vectors in `src/all.rt`.
- Which error a refused text gets.

Licence: Apache-2.0.
