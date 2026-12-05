# pgmcp:v1 id=pytest_unit_test pv=1.0.0 pf=PbcHYV4rwlUcaINu sf=HGdpMOxjoeOCQZLf

"Synthetic database adapter scope and lock regressions."

# Standard library
import hashlib
import json
import runpy
from pathlib import Path


def test_outside_target(tmp_path: Path) -> None:
    "Reject a selected target outside the approved module."
    import pytest
    adapter = runpy.run_path(str(Path(__file__).with_name("adapter.py")), run_name="adapter_test")
    module = tmp_path / "module"
    module.mkdir()
    allowed = module / "approved"
    allowed.mkdir()
    outside = tmp_path / "outside"
    outside.mkdir()
    scratch = tmp_path / "scratch"
    scratch.mkdir()
    request = {"operation": "tests", "args": [], "execution_context": {"scratch_directory": str(scratch)}, "targets": [str(outside)]}
    with pytest.raises(adapter["Refused"], match="outside_approved_root"):
        adapter["request"](request, tmp_path, module, {allowed: {"database": "sqlite"}}, tmp_path / "cache", tmp_path / "manifest", None)


def test_missing_lock(tmp_path: Path) -> None:
    "A missing lock is refused rather than accepted."
    import pytest
    adapter = runpy.run_path(str(Path(__file__).with_name("adapter.py")), run_name="adapter_test")
    with pytest.raises(adapter["Refused"], match="path_missing"):
        adapter["digest_file"](tmp_path / "go.sum", "0" * 64)


def test_cache_manifest_rejects_changes(tmp_path: Path) -> None:
    "Accept a valid cache inventory and refuse changed bytes."
    import pytest
    adapter = runpy.run_path(str(Path(__file__).with_name("adapter.py")), run_name="adapter_test")
    cache = tmp_path / "cache"
    entry = cache / "sample@v1" / ".sample"
    entry.parent.mkdir(parents=True)
    entry.write_bytes(b"synthetic")
    manifest = tmp_path / "manifest.json"
    manifest.write_text(json.dumps({"version": 1, "files": {"sample@v1/.sample": hashlib.sha256(b"synthetic").hexdigest()}}), encoding="utf-8")
    adapter["verify_cache"](cache, manifest)
    entry.write_bytes(b"changed")
    with pytest.raises(adapter["Refused"], match="digest_mismatch"):
        adapter["verify_cache"](cache, manifest)


def test_go_events_distinguish_pass_skip_and_failure():
    a = runpy.run_path(str(Path(__file__).with_name("adapter.py")), run_name="adapter_test")
    classify = a["classify_events"]
    pkg = "example.invalid/app/authority"
    def events(*items):
        return "\n".join(json.dumps(item) for item in items)
    run = {"Action": "run", "Package": pkg, "Test": "TestDecision"}
    passed = {"Action": "pass", "Package": pkg, "Test": "TestDecision"}
    skipped = {"Action": "skip", "Package": pkg, "Test": "TestDecision"}
    package_pass = {"Action": "pass", "Package": pkg}
    fail = {"Action": "fail", "Package": pkg, "Test": "TestDecision"}
    output = {"Action": "output", "Package": pkg, "Test": "TestDecision", "OutputType": "error", "Output": "wrong decision"}
    assert classify(events(run, passed, package_pass), {pkg}, 0)[0] == "passed"
    assert classify(events(run, skipped, package_pass), {pkg}, 0)[0] == "unavailable"
    assert classify(events(package_pass), {pkg}, 0)[0] == "unavailable"
    assert classify(events({"Action": "fail", "Package": pkg}), {pkg}, 1)[0] == "unavailable"
    assert classify(events(run, output, fail, {"Action": "fail", "Package": pkg}), {pkg}, 1)[0] == "failed"
    assert classify(events(run, fail), {pkg}, 1)[0] == "unavailable"
    assert classify(events(run, passed, package_pass), {pkg, pkg + "/missing"}, 0)[0] == "unavailable"


def test_wire_models_validate_invalid_request_and_responses():
    from mcp_server.execution.models import TestResponse
    a = runpy.run_path(str(Path(__file__).with_name("adapter.py")), run_name="adapter_test")
    parsed, error = a["decode_request"]({"operation": "tests", "targets": 3})
    assert parsed is None and error["reason"] == "invalid_request" and error["details"]
    invalid, code = a["invalid"](error)
    assert code == 2
    TestResponse.model_validate_json(json.dumps(invalid), strict=True)
    for status, reason, evidence in [("passed", None, "events"), ("failed", None, "assertion"), ("unavailable", "invalid_result", None)]:
        value, code = a["response"](status, "synthetic", "1.27.4", reason, evidence)
        TestResponse.model_validate_json(json.dumps(value), strict=True)
        assert code == {"passed": 0, "failed": 1, "unavailable": 3}[status]


def test_module_provenance_requires_and_exact_replace():
    import pytest
    a = runpy.run_path(str(Path(__file__).with_name("adapter.py")), run_name="adapter_test")
    requires = {"github.com/jackc/pgx/v5": "v5.13.0", "modernc.org/sqlite": "v1.64.0", "example.invalid/kernel": "v0.0.0"}
    definition = "// pgmcp:v1 id=go_module pv=1.0.0 pf=abc sf=def\n\nmodule example.invalid/app\n\ngo 1.27.4\n\nrequire (\n" + "".join("    " + key + " " + value + "\n" for key, value in requires.items()) + ")\nreplace example.invalid/kernel => ../kernel\n"
    a["parse_module"](definition, "example.invalid/app", requires, ["replace example.invalid/kernel => ../kernel"])
    with pytest.raises(a["Refused"]):
        a["parse_module"](definition.replace("modernc.org/sqlite v1.64.0", "// modernc.org/sqlite v1.64.0"), "example.invalid/app", requires, ["replace example.invalid/kernel => ../kernel"])
    with pytest.raises(a["Refused"]):
        a["parse_module"](definition.replace("../kernel", "../other"), "example.invalid/app", requires, ["replace example.invalid/kernel => ../kernel"])


def test_sqlite_dispatch_does_not_inherit_postgres_and_rechecks_after_error(tmp_path, monkeypatch):
    a = runpy.run_path(str(Path(__file__).with_name("adapter.py")), run_name="adapter_test")
    fn = a["run"]; scope = fn.__globals__
    module = tmp_path / "module"; module.mkdir()
    target = module / "endpoint"; target.mkdir()
    cache = tmp_path / "cache"; cache.mkdir()
    scratch = tmp_path / "scratch"; scratch.mkdir()
    manifest = tmp_path / "manifest"; manifest.touch()
    calls = []
    monkeypatch.setitem(scope, "deployment", lambda config: (tmp_path, module, cache, manifest, tmp_path / "go", {target: {"database": "sqlite"}}, None))
    monkeypatch.setitem(scope, "verify_cache", lambda *args: calls.append("cache"))
    monkeypatch.setitem(scope, "digest_file", lambda *args: calls.append("digest"))
    monkeypatch.setitem(scope, "module_inventory", lambda *args: {"file": "hash"})
    def capture(command, working, environment):
        assert "MYBRAIN_TEST_PG_DSN" not in environment
        assert environment["MYBRAIN_TEST_SQLITE_DIR"] == str(scratch)
        raise OSError("synthetic dispatch failure")
    monkeypatch.setitem(scope, "capture", capture)
    monkeypatch.setenv("MYBRAIN_TEST_PG_DSN", "synthetic-not-for-sqlite")
    request = {"operation": "tests", "targets": [str(target)], "args": [], "execution_context": {"scratch_directory": str(scratch)}}
    result, code = fn(request, {"go_mod_sha256": "0" * 64, "go_sum_sha256": "0" * 64, "cache_manifest_sha256": "0" * 64})
    assert code == 3 and result["decision"]["reason"] == "execution_error"
    assert calls.count("cache") == 2 and calls.count("digest") == 3


def test_exact_composition_module_content_and_scope():
    from mcp_server.execution.models import ContentCheckResponse
    a = runpy.run_path(str(Path(__file__).with_name("module_check.py")), run_name="check_test")
    readme = Path(__file__).with_name("README.md").read_text(encoding="utf-8")
    content = readme.split("```go\n", 1)[1].split("```", 1)[0]
    request = {"operation": "module", "target_path": str(Path.cwd() / "src/policy/app/go.mod"), "content": content, "args": [], "execution_context": {"scratch_directory": str(Path.cwd())}}
    passed, code = a["check"](request)
    assert code == 0 and passed["decision"]["status"] == "passed"
    ContentCheckResponse.model_validate_json(json.dumps(passed), strict=True)
    bootstrap = content.split("\n\n", 1)[0] + "\n\nmodule github.com/mikeyvk/mybrain/policy/app\n\ngo 1.27.4\n"
    request["operation"] = "bootstrap"
    request["content"] = bootstrap
    assert a["check"](request)[1] == 0
    request["operation"] = "module"
    assert a["check"](request)[1] == 1
    request["content"] = content + "// altered\n"
    failed, code = a["check"](request)
    assert code == 1 and failed["decision"]["status"] == "failed"
    ContentCheckResponse.model_validate_json(json.dumps(failed), strict=True)
    request["target_path"] = str(Path.cwd() / "src/policy/go/go.mod")
    unavailable, code = a["check"](request)
    assert code == 3 and unavailable["decision"]["reason"] == "unsupported_input"
    invalid, code = a["check"]({"operation": "module"})
    assert code == 2 and invalid["reason"] == "invalid_request"
