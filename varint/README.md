# varint

LEB128 varints for u64 and zigzag i64, with strict decoding.

```
rtly add github.com/rattlery/varint
```

```rust
use varint::{decode_u64, encode_u64};

fn main() {
    let mut out: Vec<u8> = Vec::new();
    encode_u64(300, &mut out);
    assert!(out == vec![0xAC, 0x02]);
    match decode_u64(&out) {
        Ok((value, used)) => assert!(value == 300 && used == 2),
        Err(_) => {}
    }
}
```

## What is checked

The Rattle build proves the code is memory safe and free of undefined behaviour. This holds in the Rust dialect, where overflow, bad index and division by zero panic.

Tested, not proved:

- `decode_u64` returns what `encode_u64` wrote, with the byte count, for edge values and a sweep of every bit width.
- The same holds for zigzag `i64` values.
- Output matches the LEB128 test vectors and is never longer than ten bytes.
- Decoding rejects truncated input, overlong encodings and values above `u64::MAX`.
- Decoding stops at the first complete varint and ignores what follows.

Licence: Apache-2.0.
