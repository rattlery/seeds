# varint

LEB128 varints for u64 and zigzag i64, with strict decoding.

```
rtly add github.com/rattlery/varint
```

Without rtly (in deps it is just `varint`):

```
cargo rattle add rattlery__varint --index https://files.rattlery.com/rattle-index/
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

It also proves that `encode_u64` writes the shortest LEB128 form of a number, in at most ten bytes, that `decode_u64` returns that number and its length even with bytes following, that the decoders refuse cut-off, over-long and too large input, and that `i64` values round-trip through zigzag the same way. `decode_u64` accepts only the bytes `encode_u64` writes, so every number has one accepted form. `zigzag` and `unzigzag` undo each other. The definitions behind these claims are in `specs/Varint.antt`.

It also proves that every function returns and never panics, for every input its contract allows, unless memory or stack runs out.

Tested, not proved:

- Output matches the LEB128 test vectors.
- Which of the three errors a refused input gets.

Licence: Apache-2.0.
