# pgmcp:v1 id=python_adapter pv=1.0.0 pf=avBY4V-97IK6mPQy sf=HGdpMOxjoeOCQZLf

"""Proposed exact Policy composition go.mod content check; review before admission."""

import hashlib
import json
from pathlib import Path
import sys

from mcp_server.execution.models import ContentCheckResponse
from mcp_server.execution.protocol import ContentTextCheckWireRequest
from pydantic import ValidationError

EXPECTED_SHA256 = 'be86c854671d48d6d2a0f4cd4370f2469a5b416affecd152c3d48f484a7aea05'
CONTRACTS_SHA256 = "c974d16de308feb575e6ef61d004bd91ba4790247f0a2c8c18b388884076e530"
BOOTSTRAP_SHA256 = '687c00cce9c2333e0df4dcfdfbd68d2a13dc38c084a03a90f13b72f924997555'
MAX_REQUEST = 128 * 1024


def result(value, code):
    ContentCheckResponse.model_validate_json(json.dumps(value).encode(), strict=True)
    return value, code


def check(value):
    try:
        request = ContentTextCheckWireRequest.model_validate_json(json.dumps(value).encode(), strict=True)
    except (ValidationError, TypeError, ValueError):
        return result({"reason": "invalid_request", "details": [{"location": [], "code": "invalid_value"}]}, 2)
    target = Path.cwd() / "src" / "policy" / "app" / "go.mod"
    if request.operation not in {"bootstrap", "module", "module_contracts"} or request.args or Path(request.target_path) != target:
        return result({"decision": {"status": "unavailable", "reason": "unsupported_input", "message": "only_the_exact_policy_composition_module_is_admitted"}, "external_tools": []}, 3)
    for item in (target.parent, *target.parent.parents):
        if item.exists() and (item.is_symlink() or getattr(item.lstat(), "st_file_attributes", 0) & 0x400):
            return result({"decision": {"status": "unavailable", "reason": "unsupported_input", "message": "linked_target_parent_refused"}, "external_tools": []}, 3)
    if hashlib.sha256(request.content.encode("utf-8")).hexdigest() != ({"bootstrap": BOOTSTRAP_SHA256, "module": EXPECTED_SHA256, "module_contracts": CONTRACTS_SHA256}[request.operation]):
        return result({"decision": {"status": "failed", "message": "composition_module_bytes_differ"}, "external_tools": [], "evidence": {"format": "text", "data": "The complete module content differs from the reviewed bytes."}}, 1)
    return result({"decision": {"status": "passed"}, "external_tools": []}, 0)


def main():
    try:
        data = sys.stdin.buffer.read(MAX_REQUEST + 1)
        if len(data) > MAX_REQUEST:
            raise ValueError("request_too_large")
        value = json.loads(data)
    except (OSError, UnicodeError, ValueError):
        value = None
    response, code = check(value)
    sys.stdout.buffer.write(json.dumps(response).encode() + b"\n")
    return code


if __name__ == "__main__":
    raise SystemExit(main())
