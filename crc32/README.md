# crc32

CRC-32 (IEEE 802.3, as in zlib and gzip) and CRC-32C (Castagnoli) with an incremental update API.

Install: `rtly add github.com/rattlery/crc32`

```rust
use crc32::{crc32, crc32c, Crc32, Variant};

let a = crc32(b"123456789");
let b = crc32c(b"123456789");

let mut crc = Crc32::new(Variant::Ieee);
crc.update(b"1234");
crc.update(b"56789");
let same = crc.value();
```

## What is checked

The Rattle build proves the code is memory safe and free of undefined behaviour in the Rust dialect.

Tested, not proved:

- CRC-32 of "123456789" is 0xCBF43926 and CRC-32C is 0xE3069283.
- CRC-32C matches the iSCSI vectors for 32 zero bytes, 32 0xFF bytes and 32 ascending bytes.
- Incremental update equals one-shot at every split point and for every length up to 40 bytes.
- Resuming from a finished value equals one-shot.
- The empty input gives zero.

Licence: Apache-2.0
