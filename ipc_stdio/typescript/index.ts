import { createInterface } from "node:readline";

interface RpcRequest {
	method: string;
	params?: Record<string, unknown>;
}

const rl = createInterface({
	input: process.stdin,
	crlfDelay: Number.POSITIVE_INFINITY,
});

function reply(result: unknown, error: string | null = null): void {
	process.stdout.write(`${JSON.stringify({ result, error })}\n`);
}

rl.on("line", (line: string) => {
	if (!line.trim()) return;
	let req: RpcRequest;
	try {
		req = JSON.parse(line) as RpcRequest;
	} catch (err) {
		reply(null, String(err));
		return;
	}

	switch (req.method) {
		case "handshake":
			reply({
				name: "example-ts",
				version: "0.1.0",
				source_names: [],
			});
			break;
		case "load_item":
			reply(null);
			break;
		case "open_stream":
			reply(null, "not implemented");
			break;
		case "on_event":
			reply(null);
			break;
		case "handle_http":
			reply({ status: 404, headers: {}, body: [] });
			break;
		default:
			reply(null, `unknown method: ${req.method}`);
	}
});
