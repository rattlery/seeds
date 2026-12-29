# luhn

Luhn check digits: validate a number and compute or append its check digit.

```
rtly add github.com/rattlery/luhn
```

Without rtly (in deps it is just `luhn`):

```
cargo rattle add rattlery__luhn --index https://files.rattlery.com/rattle-index/
```

```rust
use luhn::{append, is_valid};

fn main() {
    assert!(is_valid("79927398713"));
    assert!(append("7992739871") == Some(String::from("79927398713")));
}
```

## What is checked

The Rattle build proves the code is memory safe and free of undefined behaviour. This holds in the Rust dialect, where overflow, bad index and division by zero panic.

It also proves that `is_valid` is true exactly when there are at least two characters, all digits, whose Luhn sum is divisible by ten. `check_digit` and `append` return `None` exactly when the payload is empty or holds a non-digit. Otherwise the digit `check_digit` returns makes the number valid, no other digit does, and `append` adds that digit. The definitions are in `specs/Luhn.antt`.

It also proves that every function returns and never panics, for every input, unless memory or stack runs out.

Tested, not proved:

- Every single-digit change to a valid number is rejected.
- Swapping two adjacent different digits is rejected, except `09` and `90`.
- Known test numbers validate.

Licence: Apache-2.0.
