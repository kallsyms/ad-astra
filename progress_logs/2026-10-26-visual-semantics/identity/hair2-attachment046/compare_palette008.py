"""Compare native RGB changes without treating color inequality as raster coverage."""
import hashlib
import json
from pathlib import Path

import matplotlib
matplotlib.use("Agg")
import matplotlib.pyplot as plt
import numpy as np

import analyze_readbacks003 as native


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/identity-hair2-attachment046/evidence")


def read(directory, phase, name, bpp):
    data = directory.joinpath(f"{phase}-{name}.raw").read_bytes()
    return np.frombuffer(data, dtype=np.uint8).reshape(native.HEIGHT, native.WIDTH, bpp)


def states(directory):
    rows = [line.split("\t") for line in directory.joinpath("metadata.tsv").read_text().splitlines()]
    return {int(row[1], 0): int(row[2], 0) for row in rows if row[0] == "state"}


def main():
    baseline, treatment = ROOT / "A004", ROOT / "B005"
    manifest = json.loads(ROOT.joinpath("inputs002.json").read_text())
    proof_path = ROOT / "alpha-discard-proof007.json"
    proof = json.loads(proof_path.read_text())
    assert manifest["patch"]["extent_bytes"] == 16
    assert manifest["all_other_uncompressed_bytes_identical"]
    assert manifest["shared_program_applications"] == [10284, 10513]
    assert proof["status"].startswith("PASS:")
    assert proof["changed_literal_reaches_coverage_controls"] is False
    measurements = {phase: json.loads(directory.joinpath("analysis003.json").read_text())
                    for phase, directory in (("A", baseline), ("B", treatment))}
    for phase, directory, expected in (("A", baseline, manifest["baseline_program_sha256"]),
                                       ("B", treatment, manifest["treatment_program_sha256"])):
        assert hashlib.sha256(directory.joinpath("program.fp").read_bytes()).hexdigest() == expected
        assert proof["program_sha256"][phase] == measurements[phase]["program_sha256"] == expected
        assert measurements[phase]["independent_disabled_write_invariants_pass"]
        for name in ("color-a", "color-b"):
            assert measurements[phase]["colors"][name]["Vulkan_format"] == 44
            assert measurements[phase]["colors"][name]["bpp"] == 4
    expected_state = {int(key, 0): value for key, value in manifest["expected_state"].items()}
    assert states(baseline) == states(treatment) == expected_state

    guards = {"source_geometry_and_instructions_held": True,
              "changed_literal_has_no_alpha_discard_depth_dependency": True}
    for name, bpp in (("depth", 4), ("stencil", 1)):
        for phase in ("pre", "post"):
            guards[f"{phase}_{name}_identical"] = bool(np.array_equal(
                read(baseline, phase, name, bpp), read(treatment, phase, name, bpp)))
    arrays, masks = {}, {}
    region = np.zeros((native.HEIGHT, native.WIDTH), dtype=bool)
    for name in ("color-a", "color-b"):
        values = [read(directory, phase, name, 4)
                  for directory in (baseline, treatment) for phase in ("pre", "post")]
        arrays[name] = values
        a_pre, a_post, b_pre, b_post = values
        a_changed = np.any(a_pre != a_post, axis=2)
        b_changed = np.any(b_pre != b_post, axis=2)
        masks[name] = (a_changed, b_changed)
        region |= a_changed | b_changed
    assert region.any()
    colors, plot_rows = {}, []
    for name in ("color-a", "color-b"):
        a_pre, a_post, b_pre, b_post = arrays[name]
        a_changed, b_changed = masks[name]
        guards[f"{name}_pre_colors_identical_in_combined_region"] = bool(np.array_equal(a_pre[region], b_pre[region]))
        guards[f"{name}_attachment_alpha_held_in_combined_region"] = bool(
            np.array_equal(a_pre[:, :, 3][region], a_post[:, :, 3][region]) and
            np.array_equal(a_post[:, :, 3][region], b_post[:, :, 3][region]))
        a_rgb = a_post[:, :, [2, 1, 0]].astype(np.int16)
        b_rgb = b_post[:, :, [2, 1, 0]].astype(np.int16)
        delta = b_rgb - a_rgb
        changed = np.any(delta != 0, axis=2) & region
        colors[name] = {
            "A_draw_color_changed_texels": int(a_changed.sum()),
            "B_draw_color_changed_texels": int(b_changed.sum()),
            "color_changed_sets_equal": bool(np.array_equal(a_changed, b_changed)),
            "RGB_response_pixels_in_combined_region": int(changed.sum()),
            "RGB_response_bounds": native.bounds(changed),
            "maximum_absolute_RGB_byte_delta": int(np.max(np.abs(delta[region]))),
            "mean_signed_RGB_byte_delta": delta[region].mean(axis=0).tolist(),
            "pre_color_differences_outside_region": int((np.any(a_pre != b_pre, axis=2) & ~region).sum()),
        }
        plot_rows.append((name, a_rgb / 255, b_rgb / 255, np.max(np.abs(delta), axis=2), changed))
    guards["MRT_B_post_held_in_combined_region"] = bool(np.array_equal(arrays["color-b"][1][region], arrays["color-b"][3][region]))
    result = {
        "status": "Native RGB response under held source/alpha/depth/stencil conditions; no field acceptance",
        "guards": guards, "guard_pass": all(guards.values()), "colors": colors,
        "combined_color_changed_region": {"pixels": int(region.sum()), "bounds": native.bounds(region)},
        "capture_iterations": {phase: value["capture_iteration"] for phase, value in measurements.items()},
        "shared_program_applications": manifest["shared_program_applications"],
        "source_proof_sha256": hashlib.sha256(proof_path.read_bytes()).hexdigest(),
        "guard_correction": "006 refusal is preserved. RGB pre/post inequality measures a changed-color set, not raster coverage. Eight additional B texels equaled their pre-color in A and differ by only one or two byte levels in B. Fixed vertex inputs and the qualified palette-independent alpha/discard/depth paths replace the unjustified equal-color-set requirement.",
        "raster_coverage": "Not independently counted from these color readbacks. No exact subpixel or rounding equation is inferred.",
        "limits": [
            "The literal is shared with later draw10513. Only first draw10284 is read; no full-frame attribution.",
            "Original preview artifact, black replay, missing matching color initialization and final composition remain unresolved.",
            "This is a direct literal diagnostic, separate from prior live2414/2417 field-to-literal evidence; no live2486 publication is claimed.",
        ],
    }
    ROOT.joinpath("palette-comparison008.json").write_text(json.dumps(result, indent=2) + "\n")
    assert result["guard_pass"], "A source/control/precondition guard failed"
    box = native.bounds(region)
    box = [max(0, box[0] - 12), max(0, box[1] - 12), min(native.WIDTH, box[2] + 12), min(native.HEIGHT, box[3] + 12)]
    fig, axes = plt.subplots(2, 4, figsize=(12, 6), constrained_layout=True)
    for row_axes, (name, *images) in zip(axes, plot_rows):
        for ax, image, title in zip(row_axes, images, ("palette2414", "palette2486", "absolute RGB-byte delta", "RGB response")):
            options = {"vmin": 0, "vmax": 1} if image.dtype == np.bool_ else {}
            ax.imshow(image[box[1]:box[3], box[0]:box[2]], interpolation="nearest",
                      cmap="magma" if image.ndim == 2 else None, **options)
            ax.set_title(f"{name} {title}", fontsize=10)
            ax.set_axis_off()
    fig.suptitle("Selected-draw native RGB; source/alpha/control guards pass, no final composition", fontsize=11)
    fig.savefig(ROOT / "palette-comparison008.png", dpi=120)
    plt.close(fig)
    print(json.dumps(result, indent=2))


if __name__ == "__main__":
    main()
