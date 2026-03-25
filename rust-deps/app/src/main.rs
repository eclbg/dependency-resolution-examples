fn main() {
    println!("{}", lib_a::hello());
    println!("{}", lib_b::hello());
    println!("\nRun 'cargo tree -i regex' to see which version of regex was selected!");
}
