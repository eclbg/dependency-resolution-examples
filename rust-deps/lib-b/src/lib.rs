use regex::Regex;

pub fn hello() -> String {
    let re = Regex::new(r"world").unwrap();
    let msg = re.replace("hello world", "from lib-b (regex >= 1.10)");
    msg.to_string()
}
