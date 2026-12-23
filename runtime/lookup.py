"""Isolated Hermes 1.0.8 DDGS worker. The parent enforces a timeout."""
import contextlib
import json
import os
import sys
import tempfile

request = json.load(sys.stdin.buffer)
with tempfile.TemporaryDirectory(ignore_cleanup_errors=True) as home, contextlib.redirect_stdout(sys.stderr):
    os.environ["HERMES_HOME"] = home
    from plugins.web.ddgs.provider import _run_ddgs_search

    hits = _run_ddgs_search(request["query"], request["limit"])
sys.stdout.buffer.write(json.dumps(hits).encode())
