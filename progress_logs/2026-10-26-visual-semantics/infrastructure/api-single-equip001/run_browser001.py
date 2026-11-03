#!/usr/bin/env python3
"""One ordinary real Equip button, its API request, and restoration."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import subprocess
import time
from urllib.parse import parse_qs, urlparse

from playwright.sync_api import expect, sync_playwright


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ["source", "overlay", "output-dir", "tmp-dir"]:
        parser.add_argument("--" + name, type=Path, required=True)
    args = parser.parse_args()
    out = args.output_dir.resolve()
    out.mkdir(parents=True, exist_ok=False)
    args.tmp_dir.mkdir(parents=True, exist_ok=True)
    env = dict(os.environ, GOMAXPROCS="2", GOTMPDIR=str(args.tmp_dir.resolve()),
               D1_SINGLE_EQUIP_DIR=str(out))
    command = ["go", "test", "-overlay", str(args.overlay.resolve()), "-p", "2",
               "./v2/internal/accountservice", "-run", "^TestAPISingleEquipRecipient001$",
               "-count=1", "-timeout=5m", "-v"]
    result = {"passed": False, "command": command, "scope":
              "Actual production web Equip button invokes real authenticated single EquipItem; refreshed equipped zone and complete stored item payload restore. No native claim."}
    with (out / "fixture.log").open("w") as log:
        fixture = subprocess.Popen(command, cwd=args.source, env=env,
                                   stdout=log, stderr=subprocess.STDOUT)
        try:
            deadline = time.monotonic() + 160
            while not (out / "ready.json").exists():
                if fixture.poll() is not None or time.monotonic() > deadline:
                    raise RuntimeError("Fixture not ready; inspect fixture.log")
                time.sleep(.2)
            ready = json.loads((out / "ready.json").read_text())
            ids = {name: str(int(item["runtime_key_hex"], 16))
                   for name, item in ready["items"].items()}
            character = ready["character"]["publicId"]
            responses, mutations, errors, blocked = {}, [], [], []
            with sync_playwright() as p:
                browser = p.chromium.launch(headless=True, args=["--no-sandbox"])
                result["browser_version"] = browser.version
                page = browser.new_page(viewport={"width": 1440, "height": 1000})

                def route(request_route):
                    request = request_route.request
                    host = urlparse(request.url).hostname
                    if host not in {"127.0.0.1", "localhost"}:
                        assert host == "www.bungie.net" and request.resource_type == "image"
                        blocked.append(urlparse(request.url).path)
                        request_route.abort()
                    else:
                        request_route.continue_()

                def record(response):
                    parsed = urlparse(response.url)
                    if parsed.path != "/inventory/api":
                        return
                    if response.request.method == "GET":
                        assert response.status == 200
                        path = parse_qs(parsed.query)["path"][0]
                        responses[path] = response.json()
                    else:
                        form = parse_qs(response.request.post_data)
                        mutations.append({"path": form["path"][0],
                                          "request": json.loads(form["payload"][0]),
                                          "status": response.status, "response": response.json()})

                def card(name):
                    return page.locator(f'[data-item="{ids[name]}"]')

                def equipped(name):
                    return page.locator(f'[data-destination="{character}"][data-slot="primary"] .equip-zone [data-item="{ids[name]}"]')

                def capture(phase):
                    path = out / (phase + ".png")
                    page.screenshot(path=str(path), full_page=True)
                    summary_path = next(path for path in responses if f"/Character/{character}/Inventory/Summary/" in path)
                    selected = [item for item in responses[summary_path]["Response"]["data"]["items"]
                                if item["itemInstanceId"] in ids.values()]
                    assert len(selected) == 2
                    result.setdefault("phases", []).append({"phase": phase,
                        "screenshot": path.name, "sha256": hashlib.sha256(path.read_bytes()).hexdigest(),
                        "actual_api_items": selected})

                def equip(name):
                    card(name).scroll_into_view_if_needed()
                    card(name).click()
                    expect(page.locator("#item-dialog")).to_be_visible()
                    page.locator("#destination").select_option(character)
                    expect(page.locator("#equip-item")).to_be_enabled()
                    page.locator("#equip-item").click()
                    expect(equipped(name)).to_have_count(1, timeout=30000)
                    expect(page.locator("#refresh")).to_be_enabled()
                    expect(page.locator("#item-error")).to_be_empty()
                    page.keyboard.press("Escape")
                    expect(page.locator("#item-dialog")).not_to_be_visible()

                page.route("**/*", route)
                page.on("response", record)
                page.on("pageerror", lambda error: errors.append(str(error)))
                page.goto(ready["origin"])
                page.get_by_label("Username", exact=True).fill(ready["username"])
                page.get_by_label("Password", exact=True).fill(ready["password"])
                page.get_by_role("button", name="Sign in", exact=True).click()
                expect(page).to_have_url(ready["origin"] + "/inventory")
                expect(page.locator("#status")).to_contain_text("Updated", timeout=30000)
                expect(equipped("hardLight")).to_have_count(1)
                expect(equipped("herRevenge")).to_have_count(0)
                capture("01-baseline")
                equip("herRevenge")
                expect(equipped("hardLight")).to_have_count(0)
                capture("02-single-equipped")
                equip("hardLight")
                expect(equipped("herRevenge")).to_have_count(0)
                capture("03-restored")
                assert len(mutations) == 2
                assert [mutation["request"]["itemId"] for mutation in mutations] == [ids["herRevenge"], ids["hardLight"]]
                assert all(m["path"] == "/D1/Platform/Destiny/EquipItem/" and m["status"] == 200
                           and m["request"]["characterId"] == character for m in mutations)
                assert not errors, errors
                result["mutations"] = mutations
                result["identity_namespaces"] = {"character": ready["character"],
                    "items": {name: {"runtimeKey": item["runtime_key_hex"], "publicId": ids[name],
                                      "publicHash": item["public_hash"], "rawKind": item["raw_bap_kind"]}
                              for name, item in ready["items"].items()}}
                result["served_assets"] = []
                for name in ["inventory.js", "inventory-api.mjs", "inventory-model.mjs"]:
                    response = page.request.get(ready["origin"] + "/assets/" + name)
                    assert response.status == 200
                    result["served_assets"].append({"name": name, "sha256": hashlib.sha256(response.body()).hexdigest()})
                result["page_errors"], result["blocked_external_images"] = errors, sorted(set(blocked))
                browser.close()
            result["passed"] = True
        finally:
            (out / "done").touch()
            try:
                fixture.wait(timeout=15)
            except subprocess.TimeoutExpired:
                fixture.terminate()
                fixture.wait(timeout=10)
            result["fixture_exit_code"] = fixture.returncode
            result["passed"] = result["passed"] and fixture.returncode == 0
            (out / "ready.json").unlink(missing_ok=True)
            (out / "result.json").write_text(json.dumps(result, indent=2) + "\n")
    if not result["passed"]:
        raise RuntimeError("Fixture/browser failed; inspect result/log")
    print("PASS: actual real UI single EquipItem, exact API identities and restored item payload")


if __name__ == "__main__":
    main()
