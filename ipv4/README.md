# ipv4

Strict IPv4 address and CIDR parsing, formatting and containment checks.

```
rtly add github.com/rattlery/ipv4
```

Without rtly (in deps it is just `ipv4`):

```
cargo rattle add rattlery__ipv4 --index https://files.rattlery.com/rattle-index/
```

```rust
use ipv4::{cidr_contains, parse, parse_cidr};

fn main() {
    match (parse_cidr("10.0.0.0/8"), parse("10.1.2.3")) {
        (Ok((net, prefix)), Ok(addr)) => assert!(cidr_contains(net, prefix, addr) == Some(true)),
        _ => {}
    }
}
```

## What is checked

The Rattle build proves the code is memory safe and free of undefined behaviour. This holds in the Rust dialect, where overflow, bad index and division by zero panic.

It also proves that `parse` accepts an address exactly when it is the dotted decimal text `format` writes (four numbers up to 255, no leading zeros) and returns that address. `to_u32` and `from_u32` convert between octets and the 32-bit number, and `to_u32` of `from_u32(v)` is `v` for every `v`. For a prefix up to 32, `cidr_contains` is `Some(true)` when both addresses share that many leading bits and `Some(false)` when they do not. Above 32 it is `None`.

It also proves that every function returns and never panics, for every input, unless memory or stack runs out.

Tested, not proved:

- Which error `parse` reports for a refused input.
- `parse_cidr` accepts prefixes 0 to 32 and rejects 33 and malformed input.

Licence: Apache-2.0.
