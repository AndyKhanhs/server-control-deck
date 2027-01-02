"""Run from backend/ after make build, with TEST_DATABASE_URL set to a ready DB."""
import hashlib
import json
import os
import subprocess
import tempfile
import time
from pathlib import Path
from urllib.error import HTTPError
from urllib.request import Request, urlopen

import yaml
from jsonschema import Draft202012Validator
from openapi_spec_validator import validate


def document(path):
    spec = yaml.safe_load(Path(path).read_text())
    validate(spec)
    return spec


def check_payload(spec, schema, value):
    # Local refs resolve against the full contract.
    validator = Draft202012Validator(spec)
    validator.evolve(schema=schema).validate(value)


def agent_examples(agent):
    apply = agent["paths"]["/services/{name}/config"]["put"]
    for status in ("200", "409", "500"):
        media = apply["responses"][status]["content"]["application/json"]
        for example in media["examples"].values():
            payload = example["value"]
            check_payload(agent, media["schema"], payload)
            if status == "200":
                assert hashlib.sha256(payload["content"].encode()).hexdigest() == payload["checksum"]


def probe(spec, address, path, status):
    req = Request("http://" + address + path, headers={"X-Request-ID": "p03-smoke"})
    try:
        reply = urlopen(req, timeout=4)
    except HTTPError as error:
        reply = error
    expected = spec["paths"][path]["get"]["responses"][str(status)]
    with reply:
        assert reply.status == status, (path, reply.status)
        assert reply.headers["X-Request-ID"] == "p03-smoke"
        media_type = reply.headers.get_content_type()
        body = reply.read().decode()
        value = json.loads(body) if media_type == "application/json" else body
        check_payload(spec, expected["content"][media_type]["schema"], value)
        if status == 503:
            assert value["request_id"] == reply.headers["X-Request-ID"]
        if path == "/metrics":
            assert "db_pool_connections" in body


def smoke(spec, url, ready_status):
    with tempfile.NamedTemporaryFile(mode="w+") as log:
        env = dict(os.environ, DATABASE_URL=url, INTERNAL_ADDR="127.0.0.1:0")
        process = subprocess.Popen([".tools/api"], env=env, stdout=log)
        try:
            # Read independently of the child's append position.
            with open(log.name) as reader:
                deadline = time.monotonic() + 10
                while time.monotonic() < deadline:
                    assert process.poll() is None, "API exited before listening"
                    line = reader.readline()
                    if line and json.loads(line)["msg"] == "listening":
                        address = json.loads(line)["address"]
                        break
                    time.sleep(0.05)
                else:
                    raise RuntimeError("API startup timed out")
            probe(spec, address, "/healthz", 200)
            probe(spec, address, "/readyz", ready_status)
            probe(spec, address, "/metrics", 200)
        finally:
            process.terminate()
            process.wait(timeout=12)
        assert process.returncode == 0


if __name__ == "__main__":
    backend = document("api/openapi.yaml")
    agent_examples(document("spec/agent.openapi.yaml"))
    smoke(backend, os.environ["TEST_DATABASE_URL"], 200)
    smoke(backend, "postgres://unused@127.0.0.1:1/unavailable?sslmode=disable", 503)
    print("Contracts validated; Agent examples and live 200/503 responses passed.")
