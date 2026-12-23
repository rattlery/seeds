# binary-heap

Min-heap priority queue with push, pop, peek and sorted drain.

```
rtly add github.com/rattlery/binary-heap
```

```rust
use binary_heap::MinHeap;

fn main() {
    let mut h: MinHeap<u32> = MinHeap::new();
    h.push(5);
    h.push(1);
    h.push(3);
    assert!(h.pop() == Some(1));
    assert!(h.peek() == Some(&3));
}
```

## What is checked

The Rattle build proves the code is memory safe and free of undefined behaviour. This holds in the Rust dialect, where overflow, bad index and division by zero panic.

Tested, not proved:

- `pop` returns items in non-decreasing order for sampled and duplicate-heavy input.
- Every item pushed is popped exactly once, matching a sorted `Vec` model.
- `peek` always shows the item `pop` would return, and interleaved pushes and pops stay consistent with the model.
- An empty heap returns `None`, and `into_sorted_vec` is ascending.

Licence: Apache-2.0.
