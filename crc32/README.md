# crc32

CRC-32 (IEEE 802.3, as in zlib and gzip) and CRC-32C (Castagnoli) with an incremental update API.

```
rtly add github.com/rattlery/crc32
```

Without rtly (in deps it is just `crc32`):

```
cargo rattle add rattlery__crc32 --index https://files.rattlery.com/rattle-index/
```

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

The Rattle build proves the code is memory safe and free of undefined behaviour. This holds in the Rust dialect, where overflow, bad index and division by zero panic.

It also proves that every checksum, whole, continued or fed through `Crc32`, is the value of bit by bit polynomial division with the reflected IEEE or Castagnoli polynomial, for every input, including the table lookups. Feeding the bytes in pieces gives the same result as one go. The empty input gives zero.

It also proves that every function returns and never panics, for every input, unless memory or stack runs out.

Tested, not proved:

- CRC-32 of "123456789" is 0xCBF43926 and CRC-32C is 0xE3069283.
- CRC-32C matches the iSCSI vectors for 32 zero bytes, 32 0xFF bytes and 32 ascending bytes.

Licence: Apache-2.0.
