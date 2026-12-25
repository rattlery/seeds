# luhn

Luhn check digits: validate a number and compute or append its check digit.

```
rtly add github.com/rattlery/luhn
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

It also proves, for every input, that `is_valid` is true exactly when there are at least two characters, all digits, whose Luhn sum is divisible by ten. The digit `check_digit` returns makes the number valid, no other digit does, and `append` adds that digit, so what it returns is valid. The definitions are in `specs/Luhn.antt`.

Tested, not proved:

- Every single-digit change to a valid number is rejected.
- Swapping two adjacent different digits is rejected, except `09` and `90`.
- Known test numbers validate, and empty input, a lone digit and non-digits are rejected.

Licence: Apache-2.0.
