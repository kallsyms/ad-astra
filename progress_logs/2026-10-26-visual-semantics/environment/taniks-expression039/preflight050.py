"""Run existing full-main fixture controls in the actual image with normal layout."""
from pathlib import Path
import subprocess
import tempfile

root = Path(tempfile.mkdtemp(prefix="taniks-controls050-"))
base = root / "progress_logs/2026-10-26-visual-semantics"
trial = base / "environment/taniks-expression039"
trial.mkdir(parents=True)
for source in Path("/run/observer").iterdir():
    if source.is_file():
        (trial / source.name).symlink_to(source)
for relative, source in [("infrastructure/boolean-player-interaction036/read_receiver061.py", "/run/observer/read_receiver061.py"),
                         ("presentation/P12-direct-wrapper-read192.py", "/run/observer/P12-direct-wrapper-read192.py")]:
    target = base / relative
    target.parent.mkdir(parents=True, exist_ok=True)
    target.symlink_to(source)
(root / "tools").symlink_to("/run/tools")
result = subprocess.run(["python3", "-m", "unittest", "discover", "-s", str(trial),
                         "-p", "test_runtime_reference050.py", "-v"], capture_output=True, text=True)
Path("/run/evidence/client/controls-runtime-reference050.txt").write_text(result.stdout + result.stderr)
print(result.stdout + result.stderr)
raise SystemExit(result.returncode)
