#!/usr/bin/env python3
"""Compare baseline and candidate Liverpool scheduling on an existing Linux Ninja build."""

import argparse
import json
from pathlib import Path
import shlex
import subprocess

LIVERPOOL = "src/video_core/amdgpu/liverpool.cpp"
MAIN = "src/main.cpp"


def object_path(source):
    return f"CMakeFiles/shadps4.dir/{source}.o"


def ninja_commands(build, target):
    return subprocess.check_output(["ninja", "-t", "commands", target], cwd=build, text=True)


def compile_overlay(build, source_path, relative, overlay):
    compile_command = ninja_commands(build, object_path(relative)).splitlines()[-1]
    args = shlex.split(compile_command)
    output = overlay.with_suffix(".cpp.o")
    args[args.index("-o") + 1] = str(output)
    args[args.index("-MF") + 1] = str(output) + ".d"
    args[-1:] = ["-iquote", str(source_path / Path(relative).parent), str(overlay)]
    subprocess.run(args, cwd=build, check=True)
    return str(output)


def upstream_link(build):
    # Ninja's CMake rule wraps a single linker invocation in shell no-ops.
    link_line = ninja_commands(build, "shadps4").splitlines()[-1]
    args = shlex.split(link_line)
    if args[:2] != [":", "&&"] or args[-2:] != ["&&", ":"]:
        raise ValueError("Expected a CMake Ninja link command, or supply --link-recipe")
    return args[2:-2]


def link_controls(build, recipe, replacements, binary):
    missing = replacements.keys() - set(recipe)
    if missing:
        raise ValueError(f"Link recipe is missing objects {sorted(missing)}")
    args = [replacements.get(arg, arg) for arg in recipe]
    args[args.index("-o") + 1] = str(binary)
    subprocess.run(args, cwd=build, check=True)


def with_draw_observer(source):
    namespace = "namespace AmdGpu {"
    declaration = "void ObserveSchedulerControlDraw(const Regs&, u32, u32);"
    draw_case = "            case PM4ItOpcode::DrawIndexAuto: {"
    observer = "                ObserveSchedulerControlDraw(regs, cblock.ce_count, cblock.de_count);"
    if source.count(draw_case) != 1 or source.count(namespace) != 1:
        raise ValueError("Unexpected Liverpool draw dispatch source")
    source = source.replace(namespace, f"{namespace}\n\n{declaration}")
    return source.replace(draw_case, f"{draw_case}\n{observer}")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source", type=Path, required=True, help="shadPS4 source checkout")
    parser.add_argument("--build", type=Path, required=True, help="Completed Ninja build")
    parser.add_argument("--baseline", type=Path, required=True, help="Unpatched liverpool.cpp")
    parser.add_argument("--candidate", type=Path, required=True, help="Patched liverpool.cpp")
    parser.add_argument("--output-dir", type=Path, required=True)
    parser.add_argument("--link-build", type=Path, help="Separate linker working directory")
    parser.add_argument("--link-recipe", type=Path, help="Alternate JSON linker argv")
    args = parser.parse_args()
    output = args.output_dir.resolve()
    output.mkdir(parents=True, exist_ok=True)
    build = args.build.resolve()
    link_build = args.link_build.resolve() if args.link_build else build
    recipe = json.loads(args.link_recipe.read_text()) if args.link_recipe else upstream_link(build)
    main_source = Path(__file__).with_name("renderer_ce_de_controls.cpp").resolve()
    # Compile from the output directory so no object or dependency file is left in the repo.
    harness = output / main_source.name
    harness.write_text(main_source.read_text())
    main_object = compile_overlay(build, args.source.resolve(), MAIN, harness)

    receipts = []
    for name, path in (("baseline", args.baseline), ("candidate", args.candidate)):
        overlay = output / f"liverpool-{name}-controls.cpp"
        overlay.write_text(with_draw_observer(path.read_text()))
        gpu_object = compile_overlay(build, args.source.resolve(), LIVERPOOL, overlay)
        binary = output / f"ce-de-controls-{name}"
        link_controls(link_build, recipe,
                      {object_path(MAIN): main_object, object_path(LIVERPOOL): gpu_object},
                      binary)
        command = [str(binary)]
        if name == "baseline":
            command.append("--baseline")
        result = subprocess.run(command, check=True, text=True, capture_output=True, timeout=10)
        receipt = f"{name}\n{result.stdout}"
        print(receipt, end="")
        receipts.append(receipt)
    (output / "controls.log").write_text("".join(receipts))


if __name__ == "__main__":
    main()
