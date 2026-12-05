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

GO_VERSION = "go1.27.4"
DIGEST = re.compile(r"[0-9a-f]{64}")
NAME = re.compile(r"[A-Za-z0-9_][A-Za-z0-9_.-]*")
CACHE_NAME = re.compile(r"[A-Za-z0-9_@.-]+")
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


def deployment(config):
    keys = {"workspace", "module", "module_name", "go", "go_sha256", "go_mod_sha256", "go_sum_sha256", "cache", "cache_manifest", "cache_manifest_sha256", "test_targets", "database", "local_dependency"}
    if type(config) is not dict or config.keys() != keys:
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
    if cache.is_relative_to(module) or module.is_relative_to(cache) or manifest.is_relative_to(cache):
        raise Refused("overlapping_roots")
    if not isinstance(config["module_name"], str) or not re.fullmatch(r"[a-z0-9][a-z0-9./_-]*", config["module_name"]):
        raise Refused("invalid_module_name")
    if config["database"] not in {"postgres", "sqlite", "both"}:
        raise Refused("invalid_database_selection")
    if config["go_sum_sha256"] != EXPECTED_SUM:
        raise Refused("unapproved_dependency_lock")
    targets = config["test_targets"]
    if type(targets) is not list or not 1 <= len(targets) <= 16 or len(targets) != len(set(targets)):
        raise Refused("literal_targets_required")
    paths = []
    for target in targets:
        if not isinstance(target, str) or not target or any(not NAME.fullmatch(p) or p in {".", ".."} for p in target.split("/")):
            raise Refused("literal_targets_required")
        path = within(plain(str(module / target)), module)
        if not path.is_dir():
            raise Refused("go_package_directory_required")
        paths.append(path)
    digest_file(go, config["go_sha256"])
    digest_file(module / "go.mod", config["go_mod_sha256"])
    digest_file(module / "go.sum", config["go_sum_sha256"])
    definition = (module / "go.mod").read_text(encoding="utf-8")
    if not definition.startswith("module " + config["module_name"] + "\n") or "github.com/jackc/pgx/v5 v5.13.0" not in definition or "modernc.org/sqlite v1.64.0" not in definition:
        raise Refused("unapproved_module_definition")
    if re.search(r"(?m)^\s*(toolchain|exclude|retract)\b", definition):
        raise Refused("unsupported_module_directive")
    replacement = config["local_dependency"]
    replace_lines = [line.strip() for line in definition.splitlines() if line.strip().startswith("replace ") or "=>" in line]
    local = None
    if replacement is None:
        if replace_lines:
            raise Refused("unsupported_module_directive")
    else:
        if type(replacement) is not dict or set(replacement) != {"module_name", "directory", "manifest", "manifest_sha256"}:
            raise Refused("invalid_local_dependency")
        dep_name = replacement["module_name"]
        if not isinstance(dep_name, str) or not re.fullmatch(r"[a-z0-9][a-z0-9./_-]*", dep_name):
            raise Refused("invalid_local_dependency")
        dep_dir = within(plain(replacement["directory"]), root)
        dep_manifest = within(plain(replacement["manifest"]), root)
        if not dep_dir.is_dir() or dep_dir.is_relative_to(module) or module.is_relative_to(dep_dir) or dep_manifest.is_relative_to(dep_dir):
            raise Refused("overlapping_roots")
        relative = os.path.relpath(dep_dir, module).replace("\\", "/")
        if " " in relative or replace_lines != ["replace " + dep_name + " => " + relative]:
            raise Refused("unapproved_local_replace")
        digest_file(dep_manifest, replacement["manifest_sha256"])
        local = (dep_dir, dep_manifest, replacement["manifest_sha256"])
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


def request(value, root, module, allowed):
    if type(value) is not dict or set(value) != {"operation", "args", "execution_context", "targets"} or value["operation"] != "tests" or value["args"] != []:
        raise Refused("closed_request_no_native_arguments")
    context = value["execution_context"]
    if type(context) is not dict or set(context) != {"scratch_directory"}:
        raise Refused("execution_scratch_required")
    scratch = within(plain(context["scratch_directory"]), root)
    if not scratch.is_dir() or scratch.is_relative_to(module) or module.is_relative_to(scratch):
        raise Refused("separate_execution_scratch_required")
    raw = value["targets"]
    if type(raw) is not list or not raw or len(raw) > len(allowed):
        raise Refused("explicit_nonempty_selection_required")
    targets = [within(plain(item), module) for item in raw]
    if len(set(targets)) != len(targets) or not set(targets) <= set(allowed):
        raise Refused("outside_approved_targets")
    return scratch, targets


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


def credentials():
    dsn = os.environ.get("MYBRAIN_TEST_PG_DSN", "")
    parsed = urlsplit(dsn)
    if parsed.scheme not in {"postgres", "postgresql"} or parsed.hostname not in {"127.0.0.1", "::1"} or not re.fullmatch(r"/mybrain_test_[a-z0-9_]+", parsed.path) or not parsed.username or not parsed.password or not re.fullmatch(r"[A-Za-z0-9_-]+", parsed.username) or not re.fullmatch(r"[A-Za-z0-9_-]+", parsed.password):
        raise Refused("synthetic_local_postgres_dsn_required")
    if parsed.query not in {"", "sslmode=disable"} or parsed.fragment:
        raise Refused("unsupported_postgres_dsn_options")
    return dsn, parsed.password


def response(status, message, version=None, reason=None, evidence=None):
    decision = {"status": status, "message": message}
    if reason:
        decision["reason"] = reason
    result = {"decision": decision, "external_tools": [{"tool_id": "go", "version": version}]}
    if evidence:
        result["evidence"] = {"format": "text", "data": evidence}
    return result, {"passed": 0, "failed": 1, "unavailable": 3}[status]


def run(value, config):
    try:
        root, module, cache, manifest, go, allowed, local = deployment(config)
        scratch, targets = request(value, root, module, allowed)
        if scratch.is_relative_to(cache) or cache.is_relative_to(scratch):
            raise Refused("separate_cache_and_scratch_required")
        verify_cache(cache, manifest)
        if local:
            verify_cache(local[0], local[1])
        initial_module = module_inventory(module)
        dsn, password = credentials() if config["database"] in {"postgres", "both"} else ("", "")
        env = {key: os.environ[key] for key in ("SystemRoot", "WINDIR", "SystemDrive") if key in os.environ}
        for key in ("GOCACHE", "GOPATH", "GOTMPDIR"):
            directory = scratch / key.lower()
            directory.mkdir()
            env[key] = str(directory)
        env.update({"GOMODCACHE": str(cache), "GOTOOLCHAIN": "local", "GOENV": "off", "GOWORK": "off", "GOPROXY": "off", "GOSUMDB": "off", "GOTELEMETRY": "off", "CGO_ENABLED": "0", "TMP": str(scratch), "TEMP": str(scratch), "TMPDIR": str(scratch), "HOME": str(scratch), "USERPROFILE": str(scratch), "MYBRAIN_TEST_SQLITE_DIR": str(scratch)})
        if dsn:
            env["MYBRAIN_TEST_PG_DSN"] = dsn
        probe = subprocess.run([go, "version"], cwd=module, env=env, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, check=False)
        if probe.returncode or not probe.stdout.startswith(("go version " + GO_VERSION + " ").encode()):
            return response("unavailable", "required_go_version_mismatch", reason="dependency_unavailable")
        packages = ["./" + target.relative_to(module).as_posix() for target in targets]
        expected = {config["module_name"] + "/" + target.relative_to(module).as_posix() for target in targets}
        result = subprocess.run([go, "test", "-json", "-count=1", "-vet=off", "-mod=readonly", "-buildvcs=false", *packages], cwd=module, env=env, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, check=False)
        if len(result.stdout) > MAX_OUTPUT:
            return response("unavailable", "native_output_limit", "1.27.4", reason="invalid_result")
        evidence = result.stdout.decode("utf-8")
        if dsn:
            evidence = evidence.replace(dsn, "<redacted-dsn>").replace(password, "<redacted-password>")
        for path, label in ((scratch, "<scratch>"), (root, "<workspace>")):
            evidence = evidence.replace(str(path).replace("\\", "\\\\"), label).replace(str(path), label).replace(path.as_posix(), label)
        digest_file(module / "go.mod", config["go_mod_sha256"])
        digest_file(module / "go.sum", config["go_sum_sha256"])
        digest_file(manifest, config["cache_manifest_sha256"])
        verify_cache(cache, manifest)
        if module_inventory(module) != initial_module:
            raise Refused("module_changed_during_test")
        if local:
            digest_file(local[1], local[2])
            verify_cache(local[0], local[1])
        if result.returncode:
            return response("failed", "go_tests_native_exit_" + str(result.returncode), "1.27.4", evidence=evidence)
        executed, passed = set(), set()
        for line in evidence.splitlines():
            event = json.loads(line)
            if type(event) is not dict:
                raise Refused("invalid_go_test_event")
            package = event.get("Package")
            if event.get("Test") and event.get("Action") == "run":
                if package not in expected:
                    raise Refused("unexpected_go_test_package")
                executed.add(package)
            elif not event.get("Test") and event.get("Action") == "pass":
                passed.add(package)
        if executed != expected or passed != expected:
            raise Refused("no_completed_tests_for_every_package")
        return response("passed", "go_tests_native_exit_0", "1.27.4", evidence=evidence)
    except Refused as exc:
        return response("unavailable", str(exc), reason="unsupported_input")
    except (OSError, UnicodeError, ValueError, TypeError):
        return response("unavailable", "native_execution_error", reason="execution_error")


def main():
    try:
        value = json.load(sys.stdin)
        config = json.loads(Path(__file__).with_name("config.json").read_text(encoding="utf-8"))
    except (OSError, UnicodeError, ValueError):
        result, code = response("unavailable", "deployment_or_request_unreadable", reason="invalid_configuration")
    else:
        result, code = run(value, config)
    sys.stdout.buffer.write(json.dumps(result, ensure_ascii=False).encode("utf-8") + b"\n")
    return code


if __name__ == "__main__":
    raise SystemExit(main())
