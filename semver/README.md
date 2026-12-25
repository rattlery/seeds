# semver

Semantic Versioning 2.0.0: strict parse, ordering, bumps and simple requirement matching.

```
rtly add github.com/rattlery/semver
```

```rust
use semver::{compare, parse, parse_req};

let v = parse("1.4.2-rc.1").unwrap_or_else(|_| panic!());
let req = parse_req("^1.2.0");
let next = v.bump_minor();
let order = compare(&v, &v);
```

## What is checked

The Rattle build proves the code is memory safe and free of undefined behaviour in the Rust dialect.

It also proves that `compare` gives the precedence of SemVer 2.0.0 section 11 for valid versions, ignoring build metadata, that this precedence is a total order and that only equal numbers and pre-release parts tie.

Tested, not proved:

- Strict parse accepts exactly the SemVer 2.0.0 grammar.
- To_string round trips parse.
- Bumps reset lower parts and never overflow.
- Caret, tilde and exact requirement matching.

Licence: Apache-2.0.
