use std::io;
use std::collections::HashMap;

fn main() {
    let mut ids = HashMap::new();

    for num in io::stdin().lines() {
        *ids.entry(num.unwrap()).or_insert(0) += 1
    }


    let mut sorted_ids = ids.iter().collect::<Vec<_>>();
    sorted_ids.sort_by(|a, b| b.1.cmp(a.1));

    let product: u32 = sorted_ids
        .into_iter()
        .rev()
        .take(3)
        .map(|ab| ab.0.parse::<u32>().unwrap())
        .product();


    println!("{:?}", product);
}
