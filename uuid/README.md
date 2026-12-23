# uuid

UUID text form: parse, lower-case format, version and variant, v4 and v7 from caller-supplied random bytes.

```
rtly add github.com/rattlery/uuid
```

```rust
use uuid::Uuid;

let id = Uuid::v4(random_bytes);
let text = id.to_string();
let back = Uuid::parse(&text);
let version = id.version();
```

## What is checked

The Rattle build proves the code is memory safe and free of undefined behaviour in the Rust dialect.

Tested, not proved:

- Parse and to_string round trip.
- Parse is case-insensitive and format is lower case.
- Version and variant bits are read correctly.
- V4 and v7 bit layout follows RFC 9562.
- V7 timestamp is stored in the low 48 bits.

Licence: Apache-2.0.
