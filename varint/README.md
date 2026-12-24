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

The Rattle build proves that `encode_u64` and `encode_i64` write the LEB128 form of the number, at the stated length of at most 10 bytes, and that decoding it gives the number back. `decode_u64` and `decode_i64` agree with that definition on every input, so cut-off input, a needless trailing zero byte and values over 64 bits are refused.

Which error a refused input gets is tested, not proved.

Licence: Apache-2.0.
