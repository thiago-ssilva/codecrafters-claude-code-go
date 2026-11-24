from http.server import BaseHTTPRequestHandler, HTTPServer
import json


class Handler(BaseHTTPRequestHandler):
    def do_POST(self):
        length = int(self.headers.get("Content-Length", 0))
        body = self.rfile.read(length)

        print(self.path, body.decode(), flush=True)

        if self.path != "/configuration":
            self.send_error(404)
            return

        response = json.dumps({
            "extensionToLanguage": {
                ".py": "python",
                ".go": "go"
            }
        }).encode()

        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(response)))
        self.end_headers()
        self.wfile.write(response)


HTTPServer(("127.0.0.1", 8765), Handler).serve_forever()
