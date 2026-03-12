#!/usr/bin/env python3
"""Template Python adapter for EdgeAgent Gateway.

Copy this directory and implement the handler functions for your device protocol.
Communicates with the gateway core via stdin/stdout JSON-RPC 2.0.
"""

import json
import sys


def send_response(id, result):
    msg = {"jsonrpc": "2.0", "id": id, "result": result}
    print(json.dumps(msg), flush=True)


def send_error(id, code, message, data=None):
    error = {"code": code, "message": message}
    if data:
        error["data"] = data
    msg = {"jsonrpc": "2.0", "id": id, "error": error}
    print(json.dumps(msg), flush=True)


def send_notification(method, params):
    msg = {"jsonrpc": "2.0", "method": method, "params": params}
    print(json.dumps(msg), flush=True)


def handle_initialize(id, params):
    send_response(id, {
        "name": "my-adapter",
        "version": "0.1.0",
        "capabilities": ["discover", "execute"],
        "status": "ready"
    })


def handle_discover(id, params):
    send_response(id, {"devices": []})


def handle_execute(id, params):
    device_id = params.get("device_id")
    capability = params.get("capability")
    arguments = params.get("arguments", {})
    send_response(id, {"success": True, "data": {}})


def handle_read_resource(id, params):
    send_response(id, {"mime_type": "application/json", "data": {}})


def handle_health(id, params):
    send_response(id, {
        "status": "healthy",
        "devices": {},
        "uptime_seconds": 0,
        "last_error": None
    })


HANDLERS = {
    "initialize": handle_initialize,
    "discover": handle_discover,
    "execute": handle_execute,
    "read_resource": handle_read_resource,
    "health": handle_health,
}


def main():
    for line in sys.stdin:
        try:
            req = json.loads(line.strip())
        except json.JSONDecodeError:
            send_error(None, -32700, "Parse error")
            continue

        method = req.get("method")
        handler = HANDLERS.get(method)
        if handler:
            handler(req.get("id"), req.get("params", {}))
        else:
            send_error(req.get("id"), -32601, f"Method not found: {method}")


if __name__ == "__main__":
    main()
