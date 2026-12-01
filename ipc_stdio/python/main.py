import json
import sys
from typing import Any


def reply(result: Any, error: str | None = None) -> None:
    sys.stdout.write(json.dumps({"result": result, "error": error}) + "\n")
    sys.stdout.flush()


def handle_request(req: dict[str, Any]) -> None:
    method = req.get("method", "")

    if method == "handshake":
        reply({"name": "example-python", "version": "0.1.0", "source_names": []})
    elif method == "load_item":
        reply(None)
    elif method == "open_stream":
        reply(None, "not implemented")
    elif method == "on_event":
        reply(None)
    elif method == "handle_http":
        reply({"status": 404, "headers": {}, "body": []})
    else:
        reply(None, f"unknown method: {method}")


def main() -> None:
    for line in sys.stdin:
        if not line.strip():
            continue
        try:
            req = json.loads(line)
        except json.JSONDecodeError as exc:
            reply(None, str(exc))
            continue
        handle_request(req)


if __name__ == "__main__":
    main()
