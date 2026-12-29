# crc16

CRC-16 in the CCITT-FALSE, XMODEM, ARC and MODBUS variants.

```
rtly add github.com/rattlery/crc16
```

Without rtly (in deps it is just `crc16`):

```
cargo rattle add rattlery__crc16 --index https://files.rattlery.com/rattle-index/
```

```rust
use crc16::{ccitt_false, modbus};

fn main() {
    assert!(ccitt_false(b"123456789") == 0x29B1);
    assert!(modbus(b"123456789") == 0x4B37);
}
```

## What is checked

The Rattle build proves the code is memory safe and free of undefined behaviour. This holds in the Rust dialect, where overflow, bad index and division by zero panic.

It also proves that all four variants return the CRC of bit by bit polynomial division for every input, as defined in `specs/Crc.antt`, with the polynomial and initial value of each variant. The empty input returns that initial value.

It also proves that every function returns and never panics, for every input its contract allows, unless memory or stack runs out.

Tested, not proved:

- Each variant returns its standard check value for `123456789`.
- Appending the checksum in the variant's byte order makes the checksum of the whole message zero.
- Flipping any single bit of a sample changes the CCITT-FALSE and MODBUS checksums.

Licence: Apache-2.0.
