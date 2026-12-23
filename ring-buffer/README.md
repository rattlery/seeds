# ring-buffer

A fixed-capacity ring buffer. Pushing into a full buffer evicts the oldest item.

Install: `rtly add github.com/rattlery/ring-buffer`

```rust
use ring_buffer::RingBuffer;

fn main() {
    let mut rb: RingBuffer<u32> = RingBuffer::new(2);
    rb.push(1);
    rb.push(2);
    let evicted = rb.push(3);
    assert!(evicted == Some(1));
    assert!(rb.get(0) == Some(&2));
    assert!(rb.len() == 2);
}
```

## What is checked

The Rattle build proves the code is memory safe and free of undefined behaviour in the Rust dialect.

Tested, not proved:

- `push` evicts the oldest item when the buffer is full.
- `get` and `iter` are oldest-first.
- `pop_front` returns items in insertion order.
- Capacity zero evicts every pushed item.
- `clear` empties the buffer and keeps the capacity.
- Behaviour matches a plain `Vec` model for small capacities.

Licence: Apache-2.0.
