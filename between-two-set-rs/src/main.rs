fn handle_loop(a: &[u32], f: impl Fn(u32, u32) -> u32) -> u32 {
    if a.is_empty() {
        return 0;
    }
    let mut result = a[0];
    for item in a[1..].into_iter() {
        result = f(result, *item);
    }
    result
}

fn gcd(a: u32, b: u32) -> u32 {
    if a == 0 || b == 0 {
        return 0;
    }
    let mut _a = a;
    let mut _b = b;

    while _b != 0 {
        let t = _b;
        _b = _a % _b;
        _a = t;
    }
    _a
}

fn lcm(a: u32, b: u32) -> u32 {
    if b == 0 || a == 0 {
        return 0;
    }
    (a / gcd(a, b)) * b
}

fn lcm_set(a: &[u32]) -> u32 {
    a.iter().copied().reduce(|acc, x| lcm(acc, x)).unwrap_or(0)
}

fn gcd_set(a: &[u32]) -> u32 {
    handle_loop(a, gcd)
}

fn get_total_x(a: &[u32], b: &[u32]) -> u32 {
    let gcd = gcd_set(b);
    let lcm = lcm_set(a);

    let mut count = 0;
    let mut multiple = lcm;
    while multiple <= gcd {
        if gcd % multiple == 0 {
            count += 1;
        }
        multiple += lcm;
    }
    count
}

fn expect(a: &[u32], b: &[u32], expected: u32) {
    let actual = get_total_x(a, b);

    if actual != expected {
        println!("expected {}, but got {}", expected, actual);
        return;
    }
    println!("Looking good");
}

fn main() {
    expect(&[2, 6], &[24, 36], 2);
    expect(&[2, 4], &[16, 32, 96], 3);
    expect(&[3, 4], &[18, 24], 0);
    expect(&[1], &[100], 9);
}
