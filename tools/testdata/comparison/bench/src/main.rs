use std::{hint::black_box, time::Instant};
fn main() {
    let input = include_str!("../sample.mjml");
    for _ in 0..4 {
        let start = Instant::now();
        let mut n = 0;
        for _ in 0..1000 {
            let root = mrml::parse(black_box(input)).unwrap().element;
            n += black_box(root.render(&Default::default()).unwrap()).len();
        }
        println!("mrml {} us {}", start.elapsed().as_micros(), n);
    }
}
