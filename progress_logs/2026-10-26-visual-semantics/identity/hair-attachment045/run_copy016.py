"""Build/run the clause ownership check against the retained actual C++ build."""
import hashlib
import json
from pathlib import Path
import shlex
import subprocess


ROOT = Path("/owned")
BUILD = ROOT / "build"


def execute(argv, label, timeout):
    result = subprocess.run(argv, cwd=BUILD, capture_output=True, text=True, timeout=timeout)
    ROOT.joinpath(f"copy016-{label}.log").write_text(result.stdout + result.stderr)
    if result.returncode:
        raise RuntimeError(f"{label} failed with code {result.returncode}")
    return result.stdout


def main():
    entries = json.loads(BUILD.joinpath("compile_commands.json").read_text())
    entry = next(row for row in entries if row["file"].endswith("/RSX/NV47/FW/draw_call.cpp"))
    original = shlex.split(entry["command"])
    compile_argv = [original[0]]
    skip_next = False
    for arg in original[1:]:
        if skip_next:
            skip_next = False
        elif arg in ("-o", "-c"):
            skip_next = True
        elif not arg.startswith("@"):
            compile_argv.append(arg)
    compile_argv += ["-o", "/owned/draw_clause_copy016.o", "-c", "/owned/draw_clause_copy016.cpp"]
    execute(compile_argv, "compile", 120)

    original_link = shlex.split(ROOT.joinpath("link-command016.txt").read_text())
    start = original_link.index("/usr/bin/clang++-22")
    end = original_link.index("&&", start)
    link_argv = original_link[start:end]
    index = link_argv.index("rpcs3/CMakeFiles/rpcs3.dir/main.cpp.o")
    link_argv[index] = "/owned/draw_clause_copy016.o"
    link_argv[link_argv.index("-o") + 1] = "/owned/draw_clause_copy016"
    execute(link_argv, "link", 180)
    output = execute(["/owned/draw_clause_copy016"], "run", 30)

    sources = {}
    for relative in ("rpcs3/Emu/RSX/NV47/FW/draw_call.hpp", "rpcs3/Emu/RSX/NV47/FW/draw_call.cpp",
                     "rpcs3/Emu/RSX/Common/simple_array.hpp"):
        sources[relative] = hashlib.sha256(Path("/rpcs3", relative).read_bytes()).hexdigest()
    result = {
        "status": "PASS", "output": output,
        "compile_argv": compile_argv, "link_argv": link_argv,
        "harness_sha256": hashlib.sha256(ROOT.joinpath("draw_clause_copy016.cpp").read_bytes()).hexdigest(),
        "actual_source_sha256": sources,
        "scope": "Actual retained headers and linked draw_call implementation; compiled/unbegun clause copied and begun locally. Original begin flag and inline/heap range ownership remain independent. No GPU, emulator startup or renderer-state mutation.",
    }
    ROOT.joinpath("copy016-result.json").write_text(json.dumps(result, indent=2) + "\n")
    print(output, end="")


if __name__ == "__main__":
    main()
