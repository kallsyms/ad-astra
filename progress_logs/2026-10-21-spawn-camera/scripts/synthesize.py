"""Bounded Sol-only synthesis after preserving the two timed-out explorations."""
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
import gzip
import hashlib
import json
import os
import shutil
import signal
import subprocess
import threading
import time

ROOT = Path(__file__).resolve().parent
WORK = Path("/private/tmp/d1-spawn-camera-20261021")
CODEX = "/opt/homebrew/lib/node_modules/@openai/codex/node_modules/@openai/codex-darwin-arm64/vendor/aarch64-apple-darwin/bin/codex"


def run(condition):
    prior_tag = "sol-spire-spawns-"+condition
    tag = prior_tag+"-synthesis"
    original = WORK/"jobs"/prior_tag
    job = WORK/"jobs"/tag
    if job.exists():
        raise ValueError("preserve existing synthesis before any retry")
    shutil.copytree(original, job, copy_function=os.link,
                    ignore=shutil.ignore_patterns("TASK.md", "input-hashes.json", "scratch", "final.txt", "answer.json"))
    (job/"scratch").mkdir()
    if condition == "camera":
        shutil.copytree(original/"scratch", job/"prior-probes", copy_function=os.link)
    prompt = """Produce a concise enemy-arrival and spatial evidence ledger for the attached retail Destiny Garden's Spire frames, original seconds 530–649 inclusive at 1 fps. All 120 samples are attached. This is a bounded follow-up to an exploration that timed out without an answer; do not repeat broad exploration. Use gpt-6.1-sol only; no other agents, web, captures, server code or gameplay. Read only this workspace and write only scratch/ plus your final answer. No audio is supplied; paraphrase only visible subtitles.

Prioritize observed enemy arrival clusters, entry directions/doors/platforms, composition lower bounds, last visible kills, temporary door changes, and elapsed intervals. First visibility is not necessarily creation; last observed death does not prove whole-group clear. Do not infer a fixed engine timer from one playthrough. Cite the endpoint observations for any elapsed interval and leave unseen endpoints unknown. Package names are candidate IDs, not proof of a visual match. geometry/map-9.json, encounter-graph.json and sequence exports are available. Use at most THREE focused source/tool queries, apart from viewing supplied images. Do not exhaustively read every source. Native squad definitions may be absent; retain unknowns rather than guessing. A visible subtitle need not reveal earlier server arming.

Return ONLY JSON, at most roughly 1,500 words, with:
events: at most 12 key records {id,time_interval,observation,frames};
waves: at most 6 candidate arrival clusters {id,arrival_interval,visible_composition,entry_location,candidate_native_ids,last_observed_kill,clear_status,delay_observations,uncertainty};
spatial_findings: {candidate_correspondences,registered_player_xyz:null,limits};
camera_review: list of {probe,matching_features,mismatches,accepted,reason};
subtitle_cues: short paraphrases with frame intervals and unresolved trigger candidates;
unresolved: at most 8 important gaps.

Intervals use integer source-video seconds. Preserve ambiguity without expanding a generic checklist. Concentrate on actionable observations. Do not provide a long description of every bullet hit or HUD number. All camera positions are hypotheses unless independently checked against unused landmarks. The 26-pixel top timestamp strip is outside the original 640x360 gameplay image.
"""
    images = sorted((job/"frames").glob("*.jpg"))
    if condition == "camera":
        prompt += "\nThe previous exploration generated three proposed perspectives, now in prior-probes/probe-a/b/c.png with JSON camera/source receipts and labeled overlays. Clean probe PNGs are attached after the video frames. Compare these to the video; reject them if they do not establish matching landmarks. These are unregistered hypotheses, not ground truth. room.json documents missing/unsupported geometry; dynamic doors and textures are absent. A projected source origin is not the visible center of a mesh. No further rendering is needed for this synthesis. The exact renderer and source scene are supplied for provenance.\n"
        images += sorted((job/"prior-probes").glob("probe-?.png"))
    else:
        prompt += "\nThis is the focused baseline without added physical geometry or camera probes. Use the authored source atlas only; no geometry rendering. camera_review should be empty.\n"
    (job/"TASK.md").write_text(prompt)
    hashes = {str(p.relative_to(job)):hashlib.sha256(p.read_bytes()).hexdigest()
              for p in job.rglob("*") if p.is_file() and "scratch" not in p.parts}
    (job/"input-hashes.json").write_text(json.dumps(hashes, indent=2)+"\n")
    profile = ROOT/(tag+".sb")
    rules = (ROOT/(prior_tag+".sb")).read_text().replace(str(original), str(job))
    rules += f'\n(deny file-write* (subpath "{job/"prior-probes"}"))\n'
    profile.write_text(rules)
    log = ROOT/"runs"/tag
    log.mkdir()
    command = ["sandbox-exec", "-f", str(profile), CODEX, "exec", "--ignore-user-config", "--ignore-rules",
               "--ephemeral", "--skip-git-repo-check", "--dangerously-bypass-approvals-and-sandbox",
               "-C", str(job), "-m", "gpt-6.1-sol", "-c", 'model_reasoning_effort="medium"',
               "-c", "project_doc_max_bytes=0", "--json", "-o", str(job/"final.txt"),
               "-i", ",".join(str(p) for p in images), "-"]
    launch = dict(model_requested="gpt-6.1-sol", effort="medium", condition=condition,
                  stage="bounded synthesis", prior_attempt=prior_tag, image_attachments=len(images),
                  started_unix=time.time(), command=command,
                  prompt_sha256=hashlib.sha256(prompt.encode()).hexdigest())
    (log/"launch.json").write_text(json.dumps(launch, indent=2)+"\n")
    environment = os.environ.copy()
    for key in ("CODEX_SESSION_ID", "CODEX_THREAD_ID", "CODEX_TOOL_CALL_ID"):
        environment.pop(key, None)
    started = time.monotonic()
    with (job/"TASK.md").open() as stdin, (log/"stderr.log").open("w") as stderr, gzip.open(log/"events.jsonl.gz", "wt") as stdout:
        process = subprocess.Popen(command, cwd=job, env=environment, stdin=stdin,
                                   stdout=subprocess.PIPE, stderr=stderr, text=True, start_new_session=True)
        (log/"pid").write_text(str(process.pid))
        def drain():
            for line in process.stdout:
                stdout.write(line)
                stdout.flush()
        reader = threading.Thread(target=drain, daemon=True)
        reader.start()
        try:
            code = process.wait(timeout=600)
        except subprocess.TimeoutExpired:
            os.killpg(process.pid, signal.SIGTERM)
            try:
                process.wait(timeout=10)
            except subprocess.TimeoutExpired:
                os.killpg(process.pid, signal.SIGKILL)
                process.wait()
            code = "timeout"
        reader.join(timeout=10)
    receipt = dict(exit_code=code, seconds=round(time.monotonic()-started, 2), valid=False)
    if code == 0:
        try:
            answer = json.loads((job/"final.txt").read_text())
            required = {"events", "waves", "spatial_findings", "camera_review", "subtitle_cues", "unresolved"}
            if not required <= answer.keys():
                raise ValueError("missing synthesis fields")
            (log/"answer.json").write_text(json.dumps(answer, indent=2)+"\n")
            receipt["valid"] = True
        except (ValueError, OSError) as error:
            receipt["error"] = str(error)
    (log/"receipt.json").write_text(json.dumps(receipt, indent=2)+"\n")
    print(tag, json.dumps(receipt), flush=True)


if __name__ == "__main__":
    with ThreadPoolExecutor(max_workers=2) as pool:
        list(pool.map(run, ("focused", "camera")))
