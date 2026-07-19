import os
import secrets
from html.parser import HTMLParser
from urllib.parse import urljoin

import requests
from flask import Flask, jsonify, request


app = Flask(__name__)
FLAG = os.environ.pop("RSCTF_FLAG", "").strip()
if not FLAG:
    raise RuntimeError("RSCTF_FLAG is required")

RECEIPTS = {}


class FormParser(HTMLParser):
    def __init__(self):
        super().__init__()
        self.action = None
        self.method = "get"
        self.fields = {}

    def handle_starttag(self, tag, attrs):
        values = dict(attrs)
        if tag == "form" and self.action is None:
            self.action = values.get("action", "")
            self.method = values.get("method", "get").lower()
        if tag == "input" and values.get("name"):
            self.fields[values["name"]] = values.get("value", "")


@app.get("/")
def index():
    return """<!doctype html><title>Ledger Lure</title><style>body{font:16px system-ui;max-width:720px;margin:4rem auto;background:#17191c;color:#eee}code{background:#292d32;padding:.3rem}</style><h1>Reimbursement desk</h1><p>Approvers review submitted links at <code>POST /review</code>. Approved claims receive a public receipt.</p><p>Demo claim: <code>training-104</code></p>"""


@app.post("/review")
def review():
    url = (request.get_json(silent=True) or request.form).get("url", "")
    if not url.startswith(("http://", "https://")):
        return jsonify(error="absolute URL required"), 400
    try:
        page = requests.get(url, timeout=4)
        parser = FormParser()
        parser.feed(page.text)
        if parser.action and parser.method == "post":
            target = urljoin("http://127.0.0.1:1337/", parser.action)
            requests.post(
                target,
                data=parser.fields,
                cookies={"approver": "northstar-approver"},
                timeout=4,
            )
    except requests.RequestException as exc:
        return jsonify(error=str(exc)), 502
    return jsonify(status="reviewed")


@app.post("/approve")
def approve():
    if request.cookies.get("approver") != "northstar-approver":
        return jsonify(error="approver session required"), 403
    claim = request.form.get("claim", "")
    if claim != "training-104":
        return jsonify(error="unknown claim"), 404
    receipt = secrets.token_hex(6)
    RECEIPTS[receipt] = FLAG
    return jsonify(receipt=f"/receipts/{receipt}")


@app.get("/receipts/<receipt>")
def receipt(receipt):
    return jsonify(receipt=RECEIPTS.get(receipt, "pending"))


@app.get("/receipts")
def receipts():
    return jsonify(receipts=[f"/receipts/{item}" for item in RECEIPTS])
