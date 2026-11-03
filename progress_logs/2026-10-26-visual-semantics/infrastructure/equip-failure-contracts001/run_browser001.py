#!/usr/bin/env python3
"""Run the fixed equip eligibility DB/API fixture against the actual web assets."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import subprocess
import time
from urllib.parse import parse_qs, urlparse

from playwright.sync_api import expect, sync_playwright


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source", type=Path, required=True)
    parser.add_argument("--overlay", type=Path, required=True)
    parser.add_argument("--output-dir", type=Path, required=True)
    parser.add_argument("--tmp-dir", type=Path, required=True)
    args = parser.parse_args()
    out = args.output_dir.resolve()
    out.mkdir(parents=True, exist_ok=False)
    args.tmp_dir.mkdir(parents=True, exist_ok=True)
    env = dict(os.environ, GOMAXPROCS="2", GOTMPDIR=str(args.tmp_dir.resolve()),
               D1_EQUIP_FAILURE_DIR=str(out))
    command = ["go", "test", "-overlay", str(args.overlay.resolve()), "-p", "2",
               "./v2/internal/accountservice", "-run", "^TestEquipFailureBrowserFixture001$",
               "-count=1", "-timeout=5m", "-v"]
    result = {"passed": False, "command": command,
              "scope": "Current API equip-failure policy and actual same-character web control; fixed disclosed typed grants"}
    with (out / "fixture.log").open("w") as log:
        fixture = subprocess.Popen(command, cwd=args.source, env=env,
                                   stdout=log, stderr=subprocess.STDOUT)
        try:
            deadline = time.monotonic() + 150
            while not (out / "ready.json").exists():
                if fixture.poll() is not None or time.monotonic() > deadline:
                    raise RuntimeError("Fixture not ready; inspect fixture.log")
                time.sleep(.2)
            ready = json.loads((out / "ready.json").read_text())
            responses, errors, external_images = [], [], []
            with sync_playwright() as p:
                browser = p.chromium.launch(headless=True, args=["--no-sandbox"])
                result["browser_version"] = browser.version
                page = browser.new_page(viewport={"width": 1440, "height": 900})

                def guard_route(route):
                    host = urlparse(route.request.url).hostname
                    if host not in {"127.0.0.1", "localhost"}:
                        assert host == "www.bungie.net" and route.request.resource_type == "image"
                        external_images.append(urlparse(route.request.url).path)
                        route.abort()
                        return
                    route.continue_()

                def record_response(response):
                    parsed = urlparse(response.url)
                    if parsed.path != "/inventory/api":
                        return
                    path = parse_qs(parsed.query)["path"][0]
                    assert response.status == 200 and response.request.method == "GET"
                    if "/Inventory/Summary/" in path or "/MyAccount/Vault/" in path:
                        responses.append({"path": path, "body": response.json()})

                page.route("**/*", guard_route)
                page.on("pageerror", lambda error: errors.append(str(error)))
                page.on("response", record_response)
                page.goto(ready["origin"])
                page.get_by_label("Username", exact=True).fill(ready["username"])
                page.get_by_label("Password", exact=True).fill(ready["password"])
                page.get_by_role("button", name="Sign in", exact=True).click()
                expect(page).to_have_url(ready["origin"] + "/inventory")
                expect(page.locator("#status")).to_contain_text("Updated", timeout=30000)
                actual_items, definitions = {}, {}
                for response in responses:
                    data = response["body"]["Response"]["data"]
                    items = data.get("items", [])
                    items += [i for group in data.get("buckets", []) for i in group.get("items", [])]
                    actual_items.update({i["itemInstanceId"]: i for i in items})
                    definitions.update(response["body"]["Response"]["definitions"]["items"])
                result["cases"] = []
                for case in ready["cases"]:
                    item_id = case["itemInstanceId"]
                    item = actual_items[item_id]
                    definition = definitions[str(item["itemHash"])]
                    assert definition == case["definition"]
                    assert item["cannotEquipReason"] == case["expected_reason"]
                    assert item["canEquip"] is (case["expected_reason"] == 0)
                    card = page.locator(f'[data-item="{item_id}"]')
                    expect(card).to_have_count(1)
                    card.scroll_into_view_if_needed()
                    card.click()
                    expect(page.locator("#item-dialog")).to_be_visible()
                    expect(page.locator("#item-title")).to_have_text(definition["itemName"])
                    page.locator("#destination").select_option(ready["characterId"])
                    if case["expected_button_enabled"]:
                        expect(page.locator("#equip-item")).to_be_enabled()
                    else:
                        expect(page.locator("#equip-item")).to_be_disabled()
                    shot = out / f'equip-reason-{case["expected_reason"]}-{item_id}.png'
                    page.screenshot(path=str(shot))
                    result["cases"].append({**case, "api_item": item,
                        "dialog_text": page.locator("#item-detail").inner_text(),
                        "actual_button_enabled": page.locator("#equip-item").is_enabled(),
                        "selected_destination": page.locator("#destination").input_value(),
                        "screenshot": shot.name, "screenshot_sha256": sha(shot.read_bytes())})
                    page.keyboard.press("Escape")
                    expect(page.locator("#item-dialog")).not_to_be_visible()
                assert {case["expected_reason"] for case in result["cases"]} == {0, 2, 8, 16}
                result["served_assets"] = []
                for name in ["inventory.js", "inventory-api.mjs", "inventory-model.mjs"]:
                    response = page.request.get(ready["origin"] + "/assets/" + name)
                    assert response.status == 200
                    result["served_assets"].append({"name": name, "sha256": sha(response.body())})
                shot = out / "equip-controls-grid.png"
                page.screenshot(path=str(shot), full_page=True)
                result["screenshot"] = {"path": shot.name, "sha256": sha(shot.read_bytes())}
                result["inventory_responses"] = responses
                result["page_errors"] = errors
                result["blocked_external_images"] = sorted(set(external_images))
                assert not errors, errors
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
            if (out / "items-after.json").exists():
                before = (out / "items-before.json").read_bytes()
                result["item_rows_unchanged"] = before == (out / "items-after.json").read_bytes()
                result["item_rows_sha256"] = sha(before)
            (out / "ready.json").unlink(missing_ok=True)
            (out / "result.json").write_text(json.dumps(result, indent=2) + "\n")
    if not result["passed"]:
        raise RuntimeError("Fixture/browser failed; inspect result/log")
    print("PASS: actual API equip flags/controls, fixture closed")


if __name__ == "__main__":
    main()
