# binary-heap

Min-heap priority queue with push, pop, peek and sorted drain.

```
rtly add github.com/rattlery/binary-heap
```

Without rtly (in deps it is just `binary_heap`):

```
cargo rattle add rattlery__binary-heap --index https://files.rattlery.com/rattle-index/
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

It also proves, for every item type and whatever its comparison answers:

- `push` adds exactly the given item, and every other item stays.
- `pop` returns the item that `peek` shows and takes out exactly that one. Both return `None` exactly when the heap is empty.
- `into_sorted_vec` returns every item of the heap exactly once.
- `len` and `is_empty` count the items.

It also proves that every function but `left_child` returns and never panics, for every input its contract allows, unless memory or stack runs out. This assumes that the item's `cmp` returns and never panics.

In the Rust dialect `Ord` carries no laws a proof can use, so what depends on the order is tested, not proved:

- `pop` and `peek` give a smallest item, also with duplicates and interleaved pushes.
- `into_sorted_vec` is ascending.

Licence: Apache-2.0.
