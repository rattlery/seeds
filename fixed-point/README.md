# fixed-point

Q16.16 fixed-point numbers with checked arithmetic that reports overflow.

```
rtly add github.com/rattlery/fixed-point
```

```rust
use fixed_point::Fixed;

fn main() {
    let a = Fixed::from_ratio(3, 2);
    let b = Fixed::from_int(4);
    match (a, b) {
        (Some(x), Some(y)) => match x.checked_mul(&y) {
            Some(p) => assert!(p.floor() == 6),
            None => {}
        },
        _ => {}
    }
}
```

## What is checked

The Rattle build proves the code is memory safe and free of undefined behaviour. This holds in the Rust dialect, where overflow, bad index and division by zero panic.

Tested, not proved:

- `checked_add`, `checked_sub`, `checked_mul` and `checked_div` return `None` exactly when the wider-integer result does not fit.
- Results match a 128-bit integer reference on a grid of values and edges.
- Multiplying by one and adding zero change nothing, and addition and subtraction undo each other when they fit.
- `floor`, `ceil` and `round` agree with the exact rational value, also for negatives.
- Division by zero returns `None`.

Licence: Apache-2.0.
