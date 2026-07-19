import os
import threading
import time
from html import escape

from flask import Flask, jsonify, make_response, request
from selenium import webdriver
from selenium.webdriver.chrome.options import Options

app = Flask(__name__)
FLAG = os.environ.pop("RSCTF_FLAG", "").strip()
if not FLAG:
    raise RuntimeError("RSCTF_FLAG is required")

BIOS = {"guest": "New range trainee.", "admin": "Range reviewer."}
CACHE = {}
COLLECTED = []
LOCK = threading.Lock()


@app.get("/")
def index():
    return """<!doctype html><title>Static Mirage</title><style>body{font:16px system-ui;max-width:720px;margin:4rem auto;background:#17191c;color:#eee}code{background:#292d32;padding:.3rem}</style><h1>Profile cards</h1><p>Set a card with <code>POST /profile</code>, then view <code>/profile</code>.</p><p>The edge marks static responses with <code>X-Cache: HIT</code> or <code>MISS</code>.</p>"""


def current_user():
    return request.cookies.get("session", "guest")


@app.post("/profile")
def update_profile():
    BIOS[current_user()] = request.form.get("bio", "")[:500]
    return jsonify(status="saved")


@app.get("/profile")
@app.get("/profile;<path:suffix>")
def profile(suffix=None):
    raw_path = request.path
    cacheable = raw_path.endswith((".js", ".css", ".png"))
    with LOCK:
        if cacheable and raw_path in CACHE:
            body = CACHE[raw_path]
            response = make_response(body)
            response.headers["X-Cache"] = "HIT"
            return response

    user = current_user()
    body = f"<!doctype html><title>Card</title><h1>{escape(user)}</h1><div id=card>{BIOS.get(user, '')}</div>"
    if cacheable:
        with LOCK:
            CACHE[raw_path] = body
    response = make_response(body)
    response.headers["X-Cache"] = "MISS" if cacheable else "DYNAMIC"
    return response


@app.post("/review")
def review():
    path = request.form.get("path", "")
    if not path.startswith("/profile;"):
        return jsonify(error="profile path required"), 400

    options = Options()
    for arg in (
        "--headless=new",
        "--no-sandbox",
        "--disable-setuid-sandbox",
        "--disable-dev-shm-usage",
        "--disable-gpu",
        "--user-data-dir=/tmp/chrome-profile",
    ):
        options.add_argument(arg)
    driver = webdriver.Remote(
        command_executor="http://127.0.0.1:9515", options=options
    )
    try:
        driver.get("http://127.0.0.1:1337/")
        driver.add_cookie({"name": "session", "value": "admin", "path": "/"})
        driver.add_cookie(
            {
                "name": "review_proof",
                "value": FLAG,
                "path": "/",
                "httpOnly": False,
            }
        )
        driver.get("http://127.0.0.1:1337" + path)
        time.sleep(1)
    finally:
        driver.quit()
    return jsonify(status="reviewed")


@app.get("/collect")
def collect():
    COLLECTED.append(request.args.get("d", ""))
    return "ok"


@app.get("/collected")
def collected():
    return jsonify(items=COLLECTED)
