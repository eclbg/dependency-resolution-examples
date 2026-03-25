use regex::Regex;

pub fn hello() -> String {
    let re = Regex::new(r"world").unwrap();
    let msg = re.replace("hello world", "from lib-a (regex >= 1.7)");
    msg.to_string()
}
