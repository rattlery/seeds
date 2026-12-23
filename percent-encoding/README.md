# percent-encoding

Percent-encode and strictly decode bytes for URL components and form data.

```
rtly add github.com/rattlery/percent-encoding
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

Tested, not proved:

- `decode` of `encode_component` returns the input for every byte value and for sampled lengths.
- Only unreserved characters (letters, digits, `-`, `.`, `_`, `~`) are left as they are, and escapes use upper-case hex.
- `decode` accepts upper- and lower-case hex and rejects truncated escapes and non-hex digits.
- The form variants turn space into `+` and back, and keep a real `+` as `%2B`.

Licence: Apache-2.0.
