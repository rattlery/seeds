# crc16

CRC-16 in the CCITT-FALSE, XMODEM, ARC and MODBUS variants.

```
rtly add github.com/rattlery/crc16
```

```rust
use crc16::{ccitt_false, modbus};

fn main() {
    assert!(ccitt_false(b"123456789") == 0x29B1);
    assert!(modbus(b"123456789") == 0x4B37);
}
```

## What is checked

Proved: for every input, `ccitt_false` and `xmodem` equal bit by bit polynomial division by 0x1021, most significant bit first, and `arc` and `modbus` equal the same division by 0xA001, least significant bit first, each from its own start value. The code is memory safe.

Tested, not proved: the standard check values, and that appended checksums and flipped bits behave as expected on samples.

Licence: Apache-2.0.
