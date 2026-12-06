# pgmcp:v1 id=python_adapter pv=1.0.0 pf=avBY4V-97IK6mPQy sf=HGdpMOxjoeOCQZLf

"""Proposed scoped offline Go database test adapter; review before admission."""

import hashlib
import json
import os
from pathlib import Path
import re
import stat
import subprocess
import sys
from urllib.parse import urlsplit

from pydantic import ValidationError
from mcp_server.execution.models import TestResponse
from mcp_server.execution.protocol import TestWireRequest

GO_VERSION = "go1.27.4"
DIGEST = re.compile(r"[0-9a-f]{64}")
NAME = re.compile(r"[A-Za-z0-9_][A-Za-z0-9_.-]*")
CACHE_NAME = re.compile(r"[A-Za-z0-9_@.-]+")
MODULE_NAME = re.compile(r"[a-z0-9][a-z0-9./_-]*")
EXPECTED_SUM = "66278bfb5a39ec46971cea7f5631a9b11131081b1be27fe9123e9c777083f8ba"
MAX_OUTPUT = 128 * 1024


class Refused(ValueError):
    """The request or local deployment is outside the reviewed boundary."""


def plain(value):
    if not isinstance(value, str) or not value or any(ord(c) < 32 for c in value):
        raise Refused("absolute_plain_path_required")
    path = Path(value)
    normalized = value.replace("\\", "/")
    if not path.is_absolute() or normalized.startswith("//"):
        raise Refused("absolute_plain_path_required")
    tail = normalized[len(path.drive):].lstrip("/")
    if any(p in {"", ".", ".."} or p.endswith((" ", ".")) or ":" in p for p in tail.split("/") if tail):
        raise Refused("ambiguous_path_component")
    for item in reversed((path, *path.parents)):
        try:
            meta = item.lstat()
        except FileNotFoundError:
            raise Refused("path_missing") from None
        if stat.S_ISLNK(meta.st_mode) or getattr(meta, "st_file_attributes", 0) & 0x400:
            raise Refused("link_or_reparse_refused")
        if item == path and stat.S_ISREG(meta.st_mode) and meta.st_nlink != 1:
            raise Refused("linked_file_refused")
    if path.resolve(strict=True) != path:
        raise Refused("noncanonical_path_refused")
    return path


def within(path, root, allow_root=False):
    if not path.is_relative_to(root) or (path == root and not allow_root):
        raise Refused("outside_approved_root")
    return path


def digest_file(path, expected):
    if not isinstance(expected, str) or not DIGEST.fullmatch(expected):
        raise Refused("invalid_digest")
    with plain(str(path)).open("rb") as stream:
        actual = hashlib.file_digest(stream, "sha256").hexdigest()
    if actual != expected:
        raise Refused("digest_mismatch")


def overlaps(a, b):
    return a.is_relative_to(b) or b.is_relative_to(a)


def parse_module(definition, module_name, expected_requires, expected_replace):
    marker = re.compile(r"// pgmcp:v1 id=go_module pv=1\.0\.0 pf=[A-Za-z0-9_-]+ sf=[A-Za-z0-9_-]+\n\n")
    definition = marker.sub("", definition, count=1)
    lines = [line.split("//", 1)[0].strip() for line in definition.splitlines()]
    seen_module = seen_go = False
    block = False
    requires = {}
    replacements = []
    for line in lines:
        if not line:
            continue
        if block:
            if line == ")":
                block = False
                continue
            item = line.split()
        elif line == "require (":
            block = True
            continue
        elif line.startswith("require "):
            item = line.split()[1:]
        elif line.startswith("module "):
            if seen_module or line != "module " + module_name:
                raise Refused("unapproved_module_definition")
            seen_module = True
            continue
        elif line.startswith("go "):
            if seen_go or line != "go 1.27.4":
                raise Refused("unapproved_module_definition")
            seen_go = True
            continue
        elif line.startswith("replace "):
            replacements.append(line)
            continue
        else:
            raise Refused("unsupported_module_directive")
        if len(item) != 2 or not MODULE_NAME.fullmatch(item[0]) or not re.fullmatch(r"v[0-9A-Za-z.+-]+", item[1]) or item[0] in requires:
            raise Refused("invalid_require_directive")
        requires[item[0]] = item[1]
    if block or not seen_module or not seen_go or requires != expected_requires or replacements != expected_replace:
        raise Refused("unapproved_module_definition")
    if requires.get("github.com/jackc/pgx/v5") != "v5.13.0" or requires.get("modernc.org/sqlite") != "v1.64.0":
        raise Refused("unapproved_dependency_versions")


def deployment(config):
    keys = {"workspace", "module", "module_name", "go", "go_sha256", "go_mod_sha256", "go_sum_sha256", "cache", "cache_manifest", "cache_manifest_sha256", "test_targets", "requires", "local_dependency"}
    if type(config) is not dict or config.keys() not in (keys, keys | {"additional_dependency"}):
        raise Refused("invalid_deployment_config")
    root = plain(config["workspace"])
    if root != Path.cwd().resolve():
        raise Refused("configured_workspace_mismatch")
    module = within(plain(config["module"]), root)
    cache = within(plain(config["cache"]), root)
    manifest = within(plain(config["cache_manifest"]), root)
    go = within(plain(config["go"]), root)
    if not module.is_dir() or not cache.is_dir() or not go.is_file() or go.name != ("go.exe" if os.name == "nt" else "go"):
        raise Refused("invalid_module_cache_or_tool")
    if overlaps(cache, module) or manifest.is_relative_to(cache) or manifest.is_relative_to(module) or go.is_relative_to(cache) or go.is_relative_to(module):
        raise Refused("overlapping_roots")
    name = config["module_name"]
    if not isinstance(name, str) or not MODULE_NAME.fullmatch(name):
        raise Refused("invalid_module_name")
    if config["go_sum_sha256"] != EXPECTED_SUM:
        raise Refused("unapproved_dependency_lock")
    requires = config["requires"]
    if type(requires) is not dict or not requires or any(not isinstance(k, str) or not isinstance(v, str) for k, v in requires.items()):
        raise Refused("invalid_require_inventory")
    selection = config["test_targets"]
    if type(selection) is not dict or not 1 <= len(selection) <= 16:
        raise Refused("literal_targets_required")
    paths = {}
    for target, service in selection.items():
        if not isinstance(target, str) or not target or any(not NAME.fullmatch(p) or p in {".", ".."} for p in target.split("/")):
            raise Refused("literal_targets_required")
        path = within(plain(str(module / target)), module)
        if not path.is_dir() or type(service) is not dict:
            raise Refused("invalid_target_service")
        if service.get("database") == "sqlite":
            if set(service) != {"database"}:
                raise Refused("invalid_target_service")
        elif service.get("database") == "postgres":
            if set(service) != {"database", "host", "port", "database_name", "username"} or service["host"] not in {"127.0.0.1", "::1"} or type(service["port"]) is not int or not 1 <= service["port"] <= 65535 or not isinstance(service["database_name"], str) or not re.fullmatch(r"mybrain_test_[a-z0-9_]+", service["database_name"]) or not isinstance(service["username"], str) or not re.fullmatch(r"[A-Za-z0-9_-]+", service["username"]):
                raise Refused("invalid_target_service")
        else:
            raise Refused("invalid_target_service")
        paths[path] = service
    digest_file(go, config["go_sha256"])
    digest_file(module / "go.mod", config["go_mod_sha256"])
    digest_file(module / "go.sum", config["go_sum_sha256"])
    replacements = [config["local_dependency"]] if config["local_dependency"] is not None else []
    if "additional_dependency" in config:
        if not replacements:
            raise Refused("additional_dependency_requires_primary")
        replacements.append(config["additional_dependency"])
    local = []
    expected_replace = []
    for replacement in replacements:
        if type(replacement) is not dict or set(replacement) != {"module_name", "directory", "manifest", "manifest_sha256"}:
            raise Refused("invalid_local_dependency")
        dep_name = replacement["module_name"]
        if not isinstance(dep_name, str) or not MODULE_NAME.fullmatch(dep_name) or any(entry[3] == dep_name for entry in local):
            raise Refused("invalid_local_dependency")
        if requires.get(dep_name) != "v0.0.0":
            raise Refused("local_dependency_require_mismatch")
        dep_dir = within(plain(replacement["directory"]), root)
        dep_manifest = within(plain(replacement["manifest"]), root)
        if not dep_dir.is_dir() or overlaps(dep_dir, module) or overlaps(dep_dir, cache) or dep_manifest.is_relative_to(dep_dir) or dep_manifest.is_relative_to(cache) or dep_manifest.is_relative_to(module) or manifest.is_relative_to(dep_dir) or go.is_relative_to(dep_dir):
            raise Refused("overlapping_roots")
        for other_dir, other_manifest, _, _ in local:
            if overlaps(dep_dir, other_dir) or dep_manifest.is_relative_to(other_dir) or other_manifest.is_relative_to(dep_dir) or dep_manifest == other_manifest:
                raise Refused("overlapping_roots")
        dep_definition = (dep_dir / "go.mod").read_text(encoding="utf-8")
        dep_lines = [line.split("//", 1)[0].strip() for line in dep_definition.splitlines()]
        if [line for line in dep_lines if line.startswith("module ")] != ["module " + dep_name]:
            raise Refused("local_dependency_module_mismatch")
        relative = os.path.relpath(dep_dir, module).replace("\\", "/")
        if " " in relative:
            raise Refused("unapproved_local_replace")
        expected_replace.append("replace " + dep_name + " => " + relative)
        digest_file(dep_manifest, replacement["manifest_sha256"])
        local.append((dep_dir, dep_manifest, replacement["manifest_sha256"], dep_name))
    parse_module((module / "go.mod").read_text(encoding="utf-8"), name, requires, expected_replace)
    digest_file(manifest, config["cache_manifest_sha256"])
    return root, module, cache, manifest, go, paths, local

def verify_cache(cache, manifest):
    data = json.loads(manifest.read_text(encoding="utf-8"))
    if type(data) is not dict or set(data) != {"version", "files"} or data["version"] != 1 or type(data["files"]) is not dict or not data["files"] or len(data["files"]) > 50000:
        raise Refused("invalid_cache_manifest")
    expected = data["files"]
    for relative, digest in expected.items():
        if not isinstance(relative, str) or not relative or any(not CACHE_NAME.fullmatch(p) or p in {".", ".."} or p.endswith(".") for p in relative.split("/")):
            raise Refused("invalid_cache_manifest_path")
        item = within(plain(str(cache.joinpath(*relative.split("/")))), cache)
        if not item.is_file():
            raise Refused("invalid_cache_manifest_file")
        digest_file(item, digest)
    found = set()
    for current, dirs, files in os.walk(cache, followlinks=False):
        for name in dirs + files:
            item = within(plain(str(Path(current) / name)), cache)
            if item.is_file():
                found.add(item.relative_to(cache).as_posix())
            elif not item.is_dir():
                raise Refused("invalid_cache_entry")
    if found != set(expected):
        raise Refused("cache_manifest_inventory_mismatch")


def decode_request(value):
    try:
        parsed = TestWireRequest.model_validate_json(json.dumps(value).encode("utf-8"), strict=True)
    except (ValidationError, TypeError, ValueError) as exc:
        details = []
        if isinstance(exc, ValidationError):
            for issue in exc.errors(include_url=False, include_context=False, include_input=False):
                kind = issue["type"]
                code = "missing_field" if kind == "missing" else "unknown_field" if kind == "extra_forbidden" else "wrong_type" if kind.endswith("_type") else "invalid_value"
                location = [part for part in issue["loc"] if isinstance(part, str) or (type(part) is int and part >= 0)]
                details.append({"location": location, "code": code})
        return None, {"reason": "invalid_request", "details": details or [{"location": [], "code": "invalid_value"}]}
    return parsed.model_dump(mode="json"), None


def request(value, root, module, allowed, cache, manifest, local):
    if value["operation"] != "tests" or value["args"]:
        raise Refused("closed_request_no_native_arguments")
    scratch = within(plain(value["execution_context"]["scratch_directory"]), root)
    roots = [module, cache] + [entry[0] for entry in local or []]
    if not scratch.is_dir() or any(overlaps(scratch, item) for item in roots) or manifest.is_relative_to(scratch) or any(entry[1].is_relative_to(scratch) for entry in local or []):
        raise Refused("separate_execution_scratch_required")
    raw = value["targets"]
    if len(raw) != 1:
        raise Refused("one_explicit_target_required")
    target = within(plain(raw[0]), module)
    if target not in allowed:
        raise Refused("outside_approved_targets")
    return scratch, target, allowed[target]

def module_inventory(module):
    entries = {}
    for current, dirs, files in os.walk(module, followlinks=False):
        for name in dirs + files:
            item = within(plain(str(Path(current) / name)), module)
            if item.is_dir():
                if not NAME.fullmatch(name):
                    raise Refused("literal_package_name_required")
            elif item.is_file():
                if item.suffix != ".go" and item not in {module / "go.mod", module / "go.sum"}:
                    raise Refused("only_go_module_sources_admitted")
                with item.open("rb") as stream:
                    entries[item.relative_to(module).as_posix()] = hashlib.file_digest(stream, "sha256").hexdigest()
            else:
                raise Refused("invalid_module_entry")
    if len(entries) < 3 or len(entries) > 5000:
        raise Refused("invalid_module_inventory")
    return entries


def credentials(service):
    dsn = os.environ.get("MYBRAIN_TEST_PG_DSN", "")
    parsed = urlsplit(dsn)
    if parsed.scheme not in {"postgres", "postgresql"} or parsed.hostname != service["host"] or parsed.port != service["port"] or parsed.path != "/" + service["database_name"] or parsed.username != service["username"] or not parsed.password or not re.fullmatch(r"[A-Za-z0-9_-]+", parsed.password):
        raise Refused("synthetic_local_postgres_dsn_required")
    if parsed.query not in {"", "sslmode=disable"} or parsed.fragment:
        raise Refused("unsupported_postgres_dsn_options")
    return dsn, parsed.password


def classify_events(data, expected, returncode):
    runs, passed, failed, evidence, package_pass, package_fail = set(), set(), set(), set(), set(), set()
    for line in data.splitlines():
        event = json.loads(line)
        if type(event) is not dict:
            raise Refused("invalid_go_test_event")
        package, test, action = event.get("Package"), event.get("Test"), event.get("Action")
        if test and action in {"run", "pass", "fail", "skip"}:
            if package not in expected or not isinstance(test, str):
                raise Refused("unexpected_go_test_package")
            key = (package, test)
            if action == "run": runs.add(key)
            elif action == "pass": passed.add(key)
            elif action == "fail": failed.add(key)
        if test and event.get("OutputType") == "error" and isinstance(event.get("Output"), str) and event["Output"].strip() and "panic:" not in event["Output"]:
            evidence.add((package, test))
        if not test and action == "pass": package_pass.add(package)
        if not test and action == "fail": package_fail.add(package)
    leaves = {key for key in runs if not any(other[0] == key[0] and other[1].startswith(key[1] + "/") for other in runs)}
    if returncode == 0:
        if package_pass != expected or {p for p, _ in passed & leaves} != expected:
            return "unavailable", "no_completed_tests_for_every_package"
        return "passed", "go_tests_native_exit_0"
    if any(package in expected and package in package_fail for package, _ in failed & leaves & evidence):
        return "failed", "named_test_failure"
    return "unavailable", "go_build_or_test_not_executed"


def capture(command, module, env):
    process = subprocess.Popen(command, cwd=module, env=env, stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
    data = bytearray()
    exceeded = False
    try:
        while True:
            chunk = process.stdout.read(65536)
            if not chunk:
                break
            remaining = MAX_OUTPUT - len(data)
            if len(chunk) > remaining:
                exceeded = True
            if remaining > 0:
                data.extend(chunk[:remaining])
        code = process.wait()
        return code, bytes(data), exceeded
    except BaseException:
        process.kill()
        process.wait()
        raise


def response(status, message, version=None, reason=None, evidence=None):
    decision = {"status": status, "message": message}
    if reason:
        decision["reason"] = reason
    result = {"decision": decision, "external_tools": [{"tool_id": "go", "version": version}]}
    if evidence:
        result["evidence"] = {"format": "text", "data": evidence}
    TestResponse.model_validate_json(json.dumps(result).encode("utf-8"), strict=True)
    return result, {"passed": 0, "failed": 1, "unavailable": 3}[status]


def invalid(value):
    TestResponse.model_validate_json(json.dumps(value).encode("utf-8"), strict=True)
    return value, 2


def run(value, config):
    value, error = decode_request(value)
    if error:
        return invalid(error)
    try:
        root, module, cache, manifest, go, allowed, local = deployment(config)
        scratch, target, service = request(value, root, module, allowed, cache, manifest, local)
        verify_cache(cache, manifest)
        for dep_dir, dep_manifest, _, _ in local or []:
            verify_cache(dep_dir, dep_manifest)
        initial_module = module_inventory(module)
        dsn, password = credentials(service) if service["database"] == "postgres" else ("", "")
        env = {key: os.environ[key] for key in ("SystemRoot", "WINDIR", "SystemDrive") if key in os.environ}
        for key in ("GOCACHE", "GOPATH", "GOTMPDIR"):
            directory = scratch / key.lower()
            directory.mkdir()
            env[key] = str(directory)
        env.update({"GOMODCACHE": str(cache), "GOTOOLCHAIN": "local", "GOENV": "off", "GOWORK": "off", "GOPROXY": "off", "GOSUMDB": "off", "GOTELEMETRY": "off", "CGO_ENABLED": "0", "TMP": str(scratch), "TEMP": str(scratch), "TMPDIR": str(scratch), "HOME": str(scratch), "USERPROFILE": str(scratch)})
        if dsn:
            env["MYBRAIN_TEST_PG_DSN"] = dsn
        else:
            env["MYBRAIN_TEST_SQLITE_DIR"] = str(scratch)
        try:
            probe_code, probe, probe_limit = capture([go, "version"], module, env)
            if probe_code or probe_limit or not probe.startswith(("go version " + GO_VERSION + " ").encode()):
                outcome = ("unavailable", "required_go_version_mismatch", None, "dependency_unavailable", None)
            else:
                package = target.relative_to(module).as_posix()
                returncode, output, exceeded = capture([go, "test", "-json", "-count=1", "-vet=off", "-mod=readonly", "-buildvcs=false", "./" + package], module, env)
                if exceeded:
                    outcome = ("unavailable", "native_output_limit", "1.27.4", "invalid_result", None)
                else:
                    original = output.decode("utf-8")
                    status, message = classify_events(original, {config["module_name"] + "/" + package}, returncode)
                    safe = original
                    if dsn:
                        safe = safe.replace(dsn, "<redacted-dsn>").replace(password, "<redacted-password>")
                    for path, label in ((scratch, "<scratch>"), (root, "<workspace>")):
                        safe = safe.replace(str(path).replace("\\", "\\\\"), label).replace(str(path), label).replace(path.as_posix(), label)
                    outcome = (status, message, "1.27.4", "invalid_result" if status == "unavailable" else None, safe if status in {"passed", "failed"} else None)
        finally:
            digest_file(module / "go.mod", config["go_mod_sha256"])
            digest_file(module / "go.sum", config["go_sum_sha256"])
            digest_file(manifest, config["cache_manifest_sha256"])
            verify_cache(cache, manifest)
            if module_inventory(module) != initial_module:
                raise Refused("module_changed_during_test")
            for dep_dir, dep_manifest, dep_hash, _ in local or []:
                digest_file(dep_manifest, dep_hash)
                verify_cache(dep_dir, dep_manifest)
        return response(outcome[0], outcome[1], outcome[2], outcome[3], outcome[4])
    except Refused as exc:
        return response("unavailable", str(exc), reason="unsupported_input")
    except (OSError, UnicodeError, ValueError, TypeError, subprocess.SubprocessError):
        return response("unavailable", "native_execution_error", reason="execution_error")


def main():
    try:
        raw = sys.stdin.buffer.read(MAX_OUTPUT + 1)
        if len(raw) > MAX_OUTPUT:
            result, code = invalid({"reason": "invalid_request", "details": [{"location": [], "code": "invalid_value"}]})
        else:
            try:
                value = json.loads(raw)
            except (UnicodeError, ValueError):
                result, code = invalid({"reason": "invalid_request", "details": [{"location": [], "code": "invalid_value"}]})
            else:
                value, error = decode_request(value)
                if error:
                    result, code = invalid(error)
                else:
                    try:
                        config = json.loads(Path(__file__).with_name("config.json").read_text(encoding="utf-8"))
                    except (OSError, UnicodeError, ValueError):
                        result, code = response("unavailable", "deployment_unreadable", reason="invalid_configuration")
                    else:
                        result, code = run(value, config)
    except (OSError, UnicodeError, ValueError):
        result, code = response("unavailable", "native_execution_error", reason="execution_error")
    sys.stdout.buffer.write(json.dumps(result, ensure_ascii=False).encode("utf-8") + b"\n")
    return code


if __name__ == "__main__":
    raise SystemExit(main())
