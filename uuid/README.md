# uuid

UUID text form: parse, lower-case format, version and variant, v4 and v7 from caller-supplied random bytes.

```
rtly add github.com/rattlery/uuid
```

Without rtly (in deps it is just `uuid`):

```
cargo rattle add rattlery__uuid --index https://files.rattlery.com/rattle-index/
```

```rust
use uuid::Uuid;

let id = Uuid::v4(random_bytes);
let text = id.to_string();
let back = Uuid::parse(&text);
let version = id.version();
```

## What is checked

The Rattle build proves the code is memory safe and free of undefined behaviour. This holds in the Rust dialect, where overflow, bad index and division by zero panic.

It also proves that `parse` accepts exactly the 8-4-4-4-12 hex form in either case and reads back every value `to_string` prints in lower case. `version`, `variant`, `v4`, `v7` and `timestamp_ms` follow the bit layout of RFC 9562. `timestamp_ms` gives back the time passed to `v7` when it is under 2^48 milliseconds. Of a larger one, `v7` keeps the low 48 bits.

It also proves that every function returns and never panics, for every input its contract allows, unless memory or stack runs out.

Tested, not proved:

- Which error `parse` reports for a refused input.

Licence: Apache-2.0.
