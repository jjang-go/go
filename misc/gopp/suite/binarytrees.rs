use std::time::Instant;

struct Node {
    left: Option<Box<Node>>,
    right: Option<Box<Node>>,
}

fn make_tree(depth: i32) -> Box<Node> {
    if depth <= 0 {
        Box::new(Node { left: None, right: None })
    } else {
        Box::new(Node {
            left: Some(make_tree(depth - 1)),
            right: Some(make_tree(depth - 1)),
        })
    }
}

fn check_tree(n: &Node) -> i64 {
    match (&n.left, &n.right) {
        (Some(l), Some(r)) => 1 + check_tree(l) + check_tree(r),
        _ => 1,
    }
}

fn main() {
    let mut max_depth: i32 = std::env::args().nth(1).and_then(|s| s.parse().ok()).unwrap_or(14);
    const MIN_DEPTH: i32 = 4;
    if max_depth < MIN_DEPTH + 2 {
        max_depth = MIN_DEPTH + 2;
    }
    let start = Instant::now();
    let mut total = check_tree(&make_tree(max_depth + 1));
    let long_lived = make_tree(max_depth);
    let mut depth = MIN_DEPTH;
    while depth <= max_depth {
        let iters = 1 << (max_depth - depth + MIN_DEPTH);
        for _ in 0..iters {
            total += check_tree(&make_tree(depth));
        }
        depth += 2;
    }
    total += check_tree(&long_lived);
    println!("{} {}", start.elapsed().as_nanos(), total);
}
