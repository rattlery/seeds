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

Proved: `is_valid` is true exactly when the number has at least two characters, all digits, and its Luhn sum is divisible by ten. The digit from `check_digit` makes the payload valid and no other digit does, and `append` writes that digit after the payload. The code is memory safe.

Tested, not proved: known test numbers, and that changed or swapped digits in samples are rejected.

Licence: Apache-2.0.
