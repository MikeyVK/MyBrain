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
        adapter["request"](request, tmp_path, module, [allowed])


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
