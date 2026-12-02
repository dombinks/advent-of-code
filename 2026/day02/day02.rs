use std::io;
use std::collections::HashMap;
use std::convert::TryFrom;

fn main() -> Result<(), Box<dyn std::error::Error>> {
    let colors = HashMap::from([
        ('r', 1),
        ('o', 2),
        ('y', 3),
        ('g', 4),
        ('b', 5),
        ('v', 6),
    ]);

    let mut program = String::new();
    let _ = io::stdin().read_line(&mut program);
    program = program.trim_end().to_string();

    // Part 2
    let mut counts: HashMap<char, i32> = HashMap::new();
    for c in colors.keys() {
        counts.insert(*c, i32::try_from(program.chars().filter(|k| *k == *c).count())?);
    }

    program = String::new();
    for c in ['r', 'v', 'b', 'g', 'y', 'o'] {
        for _ in 0..*counts.get(&c).unwrap() {
            program.push(c);
        }
    }
    /////////


    let mut dist: i32 = 0;
    let mut last: char = 'r';

    for curr in program.chars() {
        let mut step: i32 = colors[&curr] - colors[&last];

        if step <= 0 {
            step += 6;
        }

        dist += step;
        last = curr;
    }


    println!("{:?}", dist);
    Ok(())
}
