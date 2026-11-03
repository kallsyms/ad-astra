"""Compare the exact selected-draw native output under guarded held preconditions."""
import json
import hashlib
from pathlib import Path

import matplotlib
matplotlib.use("Agg")
import matplotlib.pyplot as plt
import numpy as np

import analyze_readbacks003 as native


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/identity-hair2-attachment046/evidence")


def read(directory, phase, name, bpp):
    data = (directory / f"{phase}-{name}.raw").read_bytes()
    return np.frombuffer(data, dtype=np.uint8).reshape(native.HEIGHT, native.WIDTH, bpp)


def main():
    manifest = json.loads(ROOT.joinpath("inputs002.json").read_text())
    assert manifest["patch"]["extent_bytes"] == 16 and manifest["all_other_uncompressed_bytes_identical"]
    assert manifest["shared_program_applications"] == [10284, 10513]
    assert manifest["baseline_program_sha256"] == native.PROGRAM_SHA
    treatment = ROOT / "B005"
    baseline = ROOT / "A004"
    assert hashlib.sha256(baseline.joinpath("program.fp").read_bytes()).hexdigest() == native.PROGRAM_SHA
    native.PROGRAM_SHA = manifest["treatment_program_sha256"]
    measured_treatment = native.analyze(treatment, treatment / "RPCS3.log")
    measured_baseline = json.loads(baseline.joinpath("analysis003.json").read_text())
    for observation in (measured_baseline, measured_treatment):
        for name in ("color-a", "color-b"):
            assert observation["colors"][name]["Vulkan_format"] == 44
            assert observation["colors"][name]["bpp"] == 4
    result = {"status": "Native palette-literal diagnostic; no appearance-field or final-display acceptance",
              "guards": {}, "colors": {}, "source": "inputs002.json"}
    result["capture_iterations"] = {"A": measured_baseline["capture_iteration"], "B": measured_treatment["capture_iteration"]}
    result["shared_program_applications"] = manifest["shared_program_applications"]
    result["separate_existing_field_to_literal_link"] = {
        "field": "bapwire.Appearance.HairColor[2]", "source_id": "sym_bb25ac508ef8024caa4f3c2b",
        "evidence": ["../hair-selected-draw-result001.json", "../hair-hover002-result001.json",
                     "../../infrastructure/hair-hover-treatment-bindings-independent001.json"],
        "scope": "Prior actual field 2414/2417 publications join the selected source geometry and one bound palette vector. This replay changes that literal input directly; it does not perform another live field trial.",
    }
    guards = result["guards"]
    for name, bpp in (("depth", 4), ("stencil", 1)):
        for phase in ("pre", "post"):
            guards[f"{phase}_{name}_identical"] = bool(np.array_equal(
                read(baseline, phase, name, bpp), read(treatment, phase, name, bpp)))

    plot_rows = []
    all_coverage = np.zeros((native.HEIGHT, native.WIDTH), dtype=bool)
    for name in ("color-a", "color-b"):
        a_pre, a_post = (read(baseline, phase, name, 4) for phase in ("pre", "post"))
        b_pre, b_post = (read(treatment, phase, name, 4) for phase in ("pre", "post"))
        a_coverage = np.any(a_pre != a_post, axis=2)
        b_coverage = np.any(b_pre != b_post, axis=2)
        coverage = a_coverage | b_coverage
        all_coverage |= coverage
        guards[f"{name}_coverage_identical"] = bool(np.array_equal(a_coverage, b_coverage))
        guards[f"{name}_pre_colors_identical_in_region"] = bool(np.array_equal(a_pre[coverage], b_pre[coverage]))
        # This AMD source/config uses the already qualified native BGRA8 format44.
        a_rgb = a_post[:, :, [2, 1, 0]].astype(np.int16)
        b_rgb = b_post[:, :, [2, 1, 0]].astype(np.int16)
        delta = b_rgb - a_rgb
        changed = np.any(delta != 0, axis=2) & coverage
        result["colors"][name] = {
            "coverage_pixels": int(coverage.sum()), "coverage_bounds": native.bounds(coverage),
            "RGB_changed_pixels_in_region": int(changed.sum()), "RGB_change_bounds": native.bounds(changed),
            "maximum_absolute_RGB_byte_delta": int(np.max(np.abs(delta[coverage]))) if coverage.any() else 0,
            "mean_signed_RGB_byte_delta": delta[coverage].mean(axis=0).tolist() if coverage.any() else None,
            "pre_colors_differing_outside_region": int((np.any(a_pre != b_pre, axis=2) & ~coverage).sum()),
        }
        plot_rows.append((name, a_rgb / 255, b_rgb / 255, np.max(np.abs(delta), axis=2), changed))
    result["guard_pass"] = all(guards.values())
    result["limits"] = [
        "One authored palette literal changed in an immutable derived RRC; no live field was changed here. The same program is applied again later at10513, so no full-frame attribution follows.",
        "Existing native field-to-literal source/input proofs are separate from this GPU-output diagnostic.",
        "Black replay display, missing matching color initialization and original-frame/final-compositor equivalence remain unresolved.",
    ]
    output = ROOT / "palette-comparison006.json"
    output.write_text(json.dumps(result, indent=2) + "\n")
    assert result["guard_pass"], "Held preconditions differ; no palette-output causal interpretation"
    box = native.bounds(all_coverage)
    assert box is not None
    box = [max(0, box[0] - 12), max(0, box[1] - 12),
           min(native.WIDTH, box[2] + 12), min(native.HEIGHT, box[3] + 12)]
    fig, axes = plt.subplots(2, 4, figsize=(12, 6), constrained_layout=True)
    for row_axes, (name, *images) in zip(axes, plot_rows):
        for ax, img, label in zip(row_axes, images, ("palette2414", "palette2486", "absolute RGB-byte delta", "changed RGB")):
            options = {"vmin": 0, "vmax": 1} if img.dtype == np.bool_ else {}
            ax.imshow(img[box[1]:box[3], box[0]:box[2]], interpolation="nearest",
                      cmap="magma" if img.ndim == 2 else None, **options)
            ax.set_title(f"{name} {label}", fontsize=10)
            ax.set_axis_off()
    fig.suptitle(f"Selected draw native crop {box}; held preconditions pass, no final composition", fontsize=11)
    fig.savefig(ROOT / "palette-comparison006.png", dpi=120)
    plt.close(fig)
    print(json.dumps(result, indent=2))


if __name__ == "__main__":
    main()
