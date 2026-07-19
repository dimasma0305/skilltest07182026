import json
import os

from flask import Flask, jsonify, request
from graphql import GraphQLField, GraphQLList, GraphQLObjectType, GraphQLSchema, GraphQLString, graphql_sync

app = Flask(__name__)
FLAG = os.environ.pop("RSCTF_FLAG", "").strip()
if not FLAG:
    raise RuntimeError("RSCTF_FLAG must be set to a nonempty value")
PARCELS = {
    "P-100": {"id": "P-100", "label": "Training manuals", "note": "Public classroom delivery"},
    "P-204": {"id": "P-204", "label": "Lab switches", "note": "Public equipment delivery"},
    "vault": {"id": "vault", "label": "Restricted", "note": FLAG},
}

Parcel = GraphQLObjectType("Parcel", lambda: {
    "id": GraphQLField(GraphQLString),
    "label": GraphQLField(GraphQLString),
    "note": GraphQLField(GraphQLString),
})

def resolve_search(_obj, _info, term=""):
    return [p for key, p in PARCELS.items() if key != "vault" and term.lower() in p["label"].lower()]

Query = GraphQLObjectType("Query", lambda: {
    "search": GraphQLField(GraphQLList(Parcel), args={"term": GraphQLString}, resolve=resolve_search),
    "parcel": GraphQLField(Parcel, args={"id": GraphQLString}, resolve=lambda _o, _i, id: PARCELS.get(id)),
})
schema = GraphQLSchema(Query)

@app.get("/")
def index():
    return """<!doctype html><title>Schema Stitch</title><style>body{font:16px system-ui;max-width:760px;margin:4rem auto;background:#17191c;color:#eee}code,textarea{background:#292d32;color:#ffd166;padding:.4rem}textarea{width:100%;height:6rem}</style><h1>Parcel search</h1><p>The console sends <code>{&quot;term&quot;:&quot;manual&quot;}</code> to <code>POST /api/search</code>.</p><p>Diagnostic header: <code>X-Compiled-Operation: enabled</code></p><textarea readonly>query ParcelSearch { search(term: &quot;manual&quot;) { id label } }</textarea>"""

@app.post("/api/search")
def search():
    term = str((request.get_json(silent=True) or {}).get("term", ""))
    operation = f'query ParcelSearch {{ search(term: "{term}") {{ id label }} }}'
    result = graphql_sync(schema, operation)
    response = jsonify(result.formatted)
    response.headers["X-Compiled-Operation"] = operation
    return response
