# semver

Semantic Versioning 2.0.0: strict parse, ordering, bumps and simple requirement matching.

```
rtly add github.com/rattlery/semver
```

Without rtly (in deps it is just `semver`):

```
cargo rattle add rattlery__semver --index https://files.rattlery.com/rattle-index/
```

```rust
use semver::{compare, parse, parse_req};

let v = parse("1.4.2-rc.1").unwrap_or_else(|_| panic!());
let req = parse_req("^1.2.0");
let next = v.bump_minor();
let order = compare(&v, &v);
```

## What is checked

The Rattle build proves the code is memory safe and free of undefined behaviour. This holds in the Rust dialect, where overflow, bad index and division by zero panic.

It also proves that `compare` gives the precedence of SemVer 2.0.0 section 11 for valid versions, ignoring build metadata, that this precedence is a total order and that only equal numbers and pre-release parts tie.

It also proves that every function returns and never panics, for every input, unless memory or stack runs out.

Tested, not proved:

- Strict `parse` accepts exactly the SemVer 2.0.0 grammar, with major, minor and patch up to 2^64 - 1.
- `parse` reads back what `to_string` writes.
- Bumps reset lower parts.
- Caret, tilde and exact requirement matching.

Licence: Apache-2.0.
