"""Inspect exact native GPU readbacks; no replay, compositor or field simulation."""
import argparse
import hashlib
import json
from pathlib import Path
import sys

import matplotlib
matplotlib.use("Agg")
import matplotlib.pyplot as plt
import numpy as np


PROGRAM_SHA = '62abe78600471d93d7999c1448745983901c2dd6c5c2f18371cdb6072602b9c1'
TREATMENT_SHA = '79ebc52cf224e071c8fc06b95d88eef4213d66ab5ac747fe10d92a9500ee5681'
WIDTH, HEIGHT = 1024, 624
EXPECTED_STATE = {
    0x200: 0x4000000,
    0x204: 0x2700000,
    0x208: 0x90a0148,
    0x210: 0xe8e0000,
    0x214: 0xf400000,
    0x218: 0xde10000,
    0x220: 0x13,
    0x324: 0x10101,
    0x328: 0x0,
    0x32c: 0x0,
    0x330: 0x207,
    0x334: 0x24,
    0x338: 0x0,
    0x348: 0x0,
    0x34c: 0x0,
    0x350: 0x207,
    0x354: 0x24,
    0x358: 0x0,
    0x370: 0xe0,
    0x380: 0x0,
    0x8c0: 0x10000000,
    0x8c4: 0x10000000,
    0xa6c: 0x206,
    0xa70: 0x0,
    0xa74: 0x1,
    0x1830: 0x405,
    0x1834: 0x901,
    0x183c: 0x1,
    0x1d60: 0x3000480,
}


def bounds(mask):
    ys, xs = np.nonzero(mask)
    if not len(xs):
        return None
    return [int(xs.min()), int(ys.min()), int(xs.max()) + 1, int(ys.max()) + 1]


def native_rgb(raw, fmt, bpp):
    """Decode only explicitly named Vulkan native color formats."""
    if fmt in (37, 43, 44, 50, 51):
        assert bpp == 4
        rgba = np.frombuffer(raw, dtype=np.uint8).reshape(HEIGHT, WIDTH, 4)
        rgb = rgba[:, :, :3]
        if fmt in (44, 50):  # B8G8R8A8 UNORM/SRGB
            rgb = rgb[:, :, ::-1]
        return rgb.astype(np.float32) / 255
    if fmt == 91:  # R16G16B16A16_UNORM
        assert bpp == 8
        return np.frombuffer(raw, dtype="<u2").reshape(HEIGHT, WIDTH, 4)[:, :, :3].astype(np.float32) / 65535
    if fmt in (97, 109):  # R16G16B16A16_SFLOAT / R32G32B32A32_SFLOAT
        assert bpp == (8 if fmt == 97 else 16)
        dtype = "<f2" if fmt == 97 else "<f4"
        return np.frombuffer(raw, dtype=dtype).reshape(HEIGHT, WIDTH, 4)[:, :, :3].astype(np.float32)
    if fmt in (58, 64):  # A2R10G10B10 / A2B10G10R10 UNORM_PACK32
        assert bpp == 4
        words = np.frombuffer(raw, dtype="<u4").reshape(HEIGHT, WIDTH)
        channels = [(words >> shift) & 1023 for shift in (0, 10, 20)]
        if fmt == 58:
            channels.reverse()
        return np.stack(channels, axis=2).astype(np.float32) / 1023
    raise ValueError(f"Unsupported Vulkan color format {fmt}; no channel-order guess")


def analyze(root, runtime_log):
    assert sys.byteorder == "little", "Native Vulkan readback byte order is host-dependent"
    metadata = root.joinpath("metadata.tsv").read_text().splitlines()
    aspects, states, complete = {}, {}, False
    for line in metadata:
        parts = line.split("\t")
        if parts[0] == "refusal":
            raise ValueError(f"Probe refused: {line}")
        if parts[0] == "state":
            states[int(parts[1], 0)] = int(parts[2], 0)
        if parts[0] == "aspect":
            key = (parts[1], parts[2])
            assert key not in aspects
            aspects[key] = {k: int(v, 0) for k, v in (item.split("=", 1) for item in parts[3:])}
        if parts[0] == "complete":
            assert not complete
            complete = parts[1] == "1"
    assert complete and len(aspects) == 8
    assert states == EXPECTED_STATE, "Captured draw state differs from the source-qualified RRC"
    program = root.joinpath("program.fp").read_bytes()
    assert len(program) == 1040 and hashlib.sha256(program).hexdigest() == PROGRAM_SHA
    arrays, files, total = {}, [], 0
    for key, row in aspects.items():
        assert row["width"] == WIDTH and row["height"] == HEIGHT and row["row_length"] == WIDTH
        phase, name = key
        path = root / f"{phase}-{name}.raw"
        expected = WIDTH * HEIGHT * row["bpp"]
        assert expected == row["bytes"] == path.stat().st_size
        total += expected
        assert total <= 64 * 1024 * 1024
        raw = path.read_bytes()
        arrays[key] = raw
        files.append({"file": path.name, "bytes": len(raw), "sha256": hashlib.sha256(raw).hexdigest(),
                      "mtime_ns": path.stat().st_mtime_ns})
    for name in ("color-a", "color-b", "depth", "stencil"):
        pre, post = aspects[("pre", name)], aspects[("post", name)]
        assert pre == post, f"Attachment identity or format changed for {name}"
    stencil_before = np.frombuffer(arrays[("pre", "stencil")], dtype=np.uint8).reshape(HEIGHT, WIDTH)
    stencil_after = np.frombuffer(arrays[("post", "stencil")], dtype=np.uint8).reshape(HEIGHT, WIDTH)
    stencil_changed = stencil_before != stencil_after
    depth_before = np.frombuffer(arrays[("pre", "depth")], dtype=np.uint8).reshape(HEIGHT, WIDTH, 4)
    depth_after = np.frombuffer(arrays[("post", "depth")], dtype=np.uint8).reshape(HEIGHT, WIDTH, 4)
    depth_changed = np.any(depth_before != depth_after, axis=2)
    result = {
        "status": "Native before/after attachment observation; no field-name acceptance",
        "program_sha256": PROGRAM_SHA, "width": WIDTH, "height": HEIGHT,
        "stencil_test_enabled": False,
        "stencil_changed_pixels": int(stencil_changed.sum()),
        "stencil_changed_bounds": bounds(stencil_changed),
        "depth": {
            "Vulkan_format": aspects[("pre", "depth")]["format"],
            "raw_four_byte_changed_pixels": int(depth_changed.sum()),
            "changed_bounds": bounds(depth_changed),
            "interpretation": "Exact native aspect bytes compared; no numeric depth unpacking assumed.",
        },
        "colors": {}, "files": files, "capture_iteration": capture_iteration(runtime_log),
        "limits": [
            "Replayed capture with instrumented synchronization; original-frame equivalence is not assumed.",
            "No HairColor field was changed; a selected-draw output region is not a visual name pass.",
            "The frame has a retained depth/stencil clear but no matching retained color clear.",
            "The derivative changes a shared program also used later at 10513; only first application 10284 is selected. No full-frame attribution.",
            "Native buffer previews use direct format decoding and clipping to 0..1, without final composition or tone mapping.",
        ],
        "versions": {"numpy": np.__version__, "matplotlib": matplotlib.__version__},
    }
    fig, axes = plt.subplots(3, 4, figsize=(16, 8.5), constrained_layout=True)
    zoom_data = []
    for y, name in enumerate(("color-a", "color-b")):
        row = aspects[("pre", name)]
        raw_before = np.frombuffer(arrays[("pre", name)], dtype=np.uint8).reshape(HEIGHT, WIDTH, row["bpp"])
        raw_after = np.frombuffer(arrays[("post", name)], dtype=np.uint8).reshape(HEIGHT, WIDTH, row["bpp"])
        raw_changed = np.any(raw_before != raw_after, axis=2)
        before = native_rgb(arrays[("pre", name)], row["format"], row["bpp"])
        after = native_rgb(arrays[("post", name)], row["format"], row["bpp"])
        finite = np.isfinite(before).all(axis=2) & np.isfinite(after).all(axis=2)
        changed = finite & np.any(before != after, axis=2)
        difference = np.where(finite, np.max(np.abs(after - before), axis=2), 0)
        result["colors"][name] = {
            "Vulkan_format": row["format"], "bpp": row["bpp"],
            "raw_texel_changed_pixels": int(raw_changed.sum()), "raw_changed_bounds": bounds(raw_changed),
            "finite_RGB_changed_pixels": int(changed.sum()), "changed_bounds": bounds(changed),
            "nonfinite_before_or_after_pixels": int((~finite).sum()),
            "maximum_absolute_component_delta": float(difference.max()),
        }
        images = [np.clip(np.nan_to_num(before), 0, 1), np.clip(np.nan_to_num(after), 0, 1), difference, changed]
        zoom_data.append((name, images, bounds(raw_changed)))
        titles = [f"{name} before (clipped native RGB)", f"{name} after (clipped native RGB)",
                  f"{name} absolute RGB delta", f"{name} changed finite RGB"]
        for ax, img, title in zip(axes[y], images, titles):
            ax.imshow(img, interpolation="nearest", cmap="magma" if img.ndim == 2 else None)
            ax.set_title(title, fontsize=9)
    for ax, img, title in zip(axes[2], [stencil_before, stencil_after, depth_changed, stencil_changed],
                             ["Stencil before", "Stencil after", "Depth change (writes disabled)", "Stencil change (test disabled)"]):
        options = {"vmin": 0, "vmax": 1} if img.dtype == np.bool_ else {}
        ax.imshow(img, interpolation="nearest", cmap="gray", **options)
        ax.set_title(title, fontsize=9)
    for ax in axes.flat:
        ax.set_axis_off()
    fig.savefig(root / "native-attachment-observation.png", dpi=120)
    plt.close(fig)
    boxes = [box for _, _, box in zoom_data if box is not None]
    if boxes:
        box = [max(0, min(b[0] for b in boxes) - 12), max(0, min(b[1] for b in boxes) - 12),
               min(WIDTH, max(b[2] for b in boxes) + 12), min(HEIGHT, max(b[3] for b in boxes) + 12)]
        result["nearest_pixel_crop_bounds"] = box
        fig, axes = plt.subplots(2, 4, figsize=(12, 6), constrained_layout=True)
        for row_axes, (name, images, _) in zip(axes, zoom_data):
            for ax, img, label in zip(row_axes, images, ("before", "after", "absolute RGB delta", "changed RGB")):
                options = {"vmin": 0, "vmax": 1} if img.dtype == np.bool_ else {}
                ax.imshow(img[box[1]:box[3], box[0]:box[2]], interpolation="nearest",
                          cmap="magma" if img.ndim == 2 else None, **options)
                ax.set_title(f"{name} {label}", fontsize=10)
                ax.set_axis_off()
        fig.suptitle(f"Native attachment crop {box}; nearest pixels, no final composition", fontsize=11)
        fig.savefig(root / "selected-region-native.png", dpi=120)
        plt.close(fig)
    result["independent_disabled_write_invariants_pass"] = not stencil_changed.any() and not depth_changed.any()
    root.joinpath("analysis003.json").write_text(json.dumps(result, indent=2) + "\n")
    assert result["independent_disabled_write_invariants_pass"], "Disabled depth/stencil writes changed native aspect bytes"
    return result


def capture_iteration(runtime_log):
    lines = runtime_log.read_text(errors="replace").splitlines()
    starts = 0
    selected = []
    renderer = []
    for number, line in enumerate(lines, 1):
        if "Vulkan: Renderer initialized on device" in line:
            renderer.append(line)
        if "{RSX Replay}" in line and "sys_rsx_context_attribute(context_id=0x55555555, package_id=0x1, a3=0x10000000, a4=0x10000000," in line:
            starts += 1
        if "D1 selected Hair2 attachments: complete=1" in line:
            selected.append({"ordinal": starts, "log_line": number, "notice": line})
    assert len(selected) == 1 and selected[0]["ordinal"] > 0
    assert len(renderer) == 1
    assert "Verification failed" not in "\n".join(lines)
    return {**selected[0], "actual_renderer": renderer[0],
            "source": "rsx_replay.cpp:180..245 emits one loop-start context attribute at 187 per iteration; source SHA 60ec9cefa8a154b4df9601f59101d30a9259933b56e08b40a51ccacb3a99f964",
            "limit": "Ordinal counts source replay iterations, not original gameplay frames or final display equivalence."}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("directory", type=Path)
    parser.add_argument("runtime_log", type=Path)
    parser.add_argument("--treatment", action="store_true")
    args = parser.parse_args()
    global PROGRAM_SHA
    if args.treatment:
        PROGRAM_SHA = TREATMENT_SHA
    result = analyze(args.directory, args.runtime_log)
    print(json.dumps({key: result[key] for key in ("status", "capture_iteration", "colors")}))


if __name__ == "__main__":
    main()
