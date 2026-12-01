use serde_json::{Value, json};
use std::io::{self, BufRead, Write};

fn reply(stdout: &mut io::StdoutLock<'_>, result: Value, error: Option<&str>) {
    let payload = json!({ "result": result, "error": error });
    let _ = writeln!(stdout, "{payload}");
    let _ = stdout.flush();
}

fn main() {
    let stdin = io::stdin();
    let mut stdout = io::stdout().lock();

    for line in stdin.lock().lines().map_while(Result::ok) {
        if line.trim().is_empty() {
            continue;
        }
        let req: Value = match serde_json::from_str(&line) {
            Ok(v) => v,
            Err(e) => {
                reply(&mut stdout, Value::Null, Some(&e.to_string()));
                continue;
            }
        };

        let method = req.get("method").and_then(Value::as_str).unwrap_or("");
        match method {
            "handshake" => reply(
                &mut stdout,
                json!({
                    "name": "example-rust",
                    "version": "0.1.0",
                    "source_names": []
                }),
                None,
            ),
            "load_item" | "on_event" => reply(&mut stdout, Value::Null, None),
            "open_stream" => reply(&mut stdout, Value::Null, Some("not implemented")),
            "handle_http" => reply(
                &mut stdout,
                json!({ "status": 404, "headers": {}, "body": [] }),
                None,
            ),
            _ => reply(
                &mut stdout,
                Value::Null,
                Some(&format!("unknown method: {method}")),
            ),
        }
    }
}
