# ipv4

Strict IPv4 address and CIDR parsing, formatting and containment checks.

```
rtly add github.com/rattlery/ipv4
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

Tested, not proved:

- `format` of `parse` returns the input, and `to_u32` and `from_u32` are inverses over a sweep of addresses.
- Parsing rejects values above 255, leading zeros, empty parts, too few or too many parts and stray characters.
- `parse_cidr` accepts prefixes 0 to 32 and rejects 33 and malformed input.
- `cidr_contains` agrees with a bit-by-bit reference for every prefix length and handles /0 and /32.

Licence: Apache-2.0.
