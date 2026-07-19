from flask import Flask, jsonify, request
from lxml import etree
import requests

app = Flask(__name__)

class NetworkResolver(etree.Resolver):
    def resolve(self, url, public_id, context):
        if url.startswith(("http://", "https://")):
            response = requests.get(url, timeout=4)
            return self.resolve_string(response.content, context, base_url=url)
        return None

@app.get("/")
def index():
    return """<!doctype html><title>Silent Entity</title><style>body{font:16px system-ui;max-width:720px;margin:4rem auto;background:#17191c;color:#eee}code{background:#292d32;padding:.3rem}</style><h1>Manifest intake</h1><p>Upload XML to <code>POST /upload</code> with <code>Content-Type: application/xml</code>.</p><p>Successful jobs return only a count. The parser identifies itself as <code>libxml2-compatible</code>.</p>"""

@app.post("/upload")
def upload():
    parser = etree.XMLParser(load_dtd=True, resolve_entities=True, no_network=False)
    parser.resolvers.add(NetworkResolver())
    try:
        root = etree.fromstring(request.data, parser)
        return jsonify(status="accepted", items=len(root))
    except (etree.XMLSyntaxError, OSError) as exc:
        return jsonify(status="rejected", detail=str(exc).splitlines()[0]), 400
