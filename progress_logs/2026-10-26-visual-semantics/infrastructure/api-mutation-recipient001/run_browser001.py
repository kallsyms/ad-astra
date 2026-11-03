#!/usr/bin/env python3
"""Real inventory UI move/restore plus fixed authenticated bulk-equip calls."""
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
    for flag in ["source", "overlay", "output-dir", "tmp-dir"]:
        parser.add_argument("--" + flag, type=Path, required=True)
    args = parser.parse_args()
    out = args.output_dir.resolve()
    out.mkdir(parents=True, exist_ok=False)
    args.tmp_dir.mkdir(parents=True, exist_ok=True)
    env = dict(os.environ, GOMAXPROCS="2", GOTMPDIR=str(args.tmp_dir.resolve()),
               D1_MUTATION_RECIPIENT_DIR=str(out))
    command = ["go", "test", "-overlay", str(args.overlay.resolve()), "-p", "2",
               "./v2/internal/accountservice", "-run", "^TestAPIMutationRecipientFixture001$",
               "-count=1", "-timeout=5m", "-v"]
    result = {"passed": False, "command": command, "scope":
              "Browser moves between two owned characters; fixed real EquipItems calls followed by real refreshed inventory. No production bulk-equip button or native claim."}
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
            item_ids = {name: str(int(item["runtime_key_hex"], 16))
                        for name, item in ready["items"].items()}
            titan, warlock = ready["titan"]["publicId"], ready["warlock"]["publicId"]
            responses, mutations, errors, external_images = {}, [], [], []
            with sync_playwright() as p:
                browser = p.chromium.launch(headless=True, args=["--no-sandbox"])
                result["browser_version"] = browser.version
                page = browser.new_page(viewport={"width": 1440, "height": 1000})

                def guard_route(route):
                    host = urlparse(route.request.url).hostname
                    if host not in {"127.0.0.1", "localhost"}:
                        assert host == "www.bungie.net" and route.request.resource_type == "image"
                        external_images.append(urlparse(route.request.url).path)
                        route.abort()
                    else:
                        route.continue_()

                def record_response(response):
                    parsed = urlparse(response.url)
                    if parsed.path != "/inventory/api":
                        return
                    if response.request.method == "GET":
                        path = parse_qs(parsed.query)["path"][0]
                        assert response.status == 200
                        responses[path] = response.json()
                    else:
                        form = parse_qs(response.request.post_data)
                        mutations.append({"path": form["path"][0],
                                          "payload": json.loads(form["payload"][0]),
                                          "status": response.status, "response": response.json()})

                def cell(character, bucket):
                    return page.locator(f'[data-destination="{character}"][data-slot="{bucket}"]')

                def selected_card(name):
                    return page.locator(f'[data-item="{item_ids[name]}"]')

                def refresh():
                    expect(page.locator("#refresh")).to_be_enabled()
                    page.locator("#refresh").click()
                    expect(page.locator("#status")).to_contain_text("Updated", timeout=30000)

                def screenshot(phase):
                    target = out / (phase + ".png")
                    page.screenshot(path=str(target), full_page=True)
                    states = {}
                    for path, response in responses.items():
                        if "/Inventory/Summary/" not in path:
                            continue
                        character = path.split("/Character/")[1].split("/")[0]
                        for item in response["Response"]["data"]["items"]:
                            if item["itemInstanceId"] in item_ids.values():
                                states[item["itemInstanceId"]] = {"character_public_id": character, "item": item}
                    result.setdefault("phases", []).append({"phase": phase, "screenshot": target.name,
                        "sha256": sha(target.read_bytes()), "actual_api_items": states})

                def fixed(path):
                    response = page.request.post(ready["origin"] + "/fixture/" + path,
                                                 headers={"Origin": ready["origin"]})
                    assert response.status == 200, response.text()
                    assert response.json() == {"passed": True}

                def move(destination):
                    selected_card("herRevenge").scroll_into_view_if_needed()
                    selected_card("herRevenge").click()
                    expect(page.locator("#item-dialog")).to_be_visible()
                    page.locator("#destination").select_option(destination)
                    expect(page.locator("#move-item")).to_be_enabled()
                    page.locator("#move-item").click()
                    expect(cell(destination, "primary").locator(f'[data-item="{item_ids["herRevenge"]}"]')).to_have_count(1, timeout=30000)
                    expect(page.locator("#refresh")).to_be_enabled()
                    expect(page.locator("#item-error")).to_be_empty()
                    page.keyboard.press("Escape")
                    expect(page.locator("#item-dialog")).not_to_be_visible()

                def equipped(name, bucket):
                    return cell(titan, bucket).locator(f'.equip-zone [data-item="{item_ids[name]}"]')

                page.route("**/*", guard_route)
                page.on("pageerror", lambda error: errors.append(str(error)))
                page.on("response", record_response)
                page.goto(ready["origin"])
                page.get_by_label("Username", exact=True).fill(ready["username"])
                page.get_by_label("Password", exact=True).fill(ready["password"])
                page.get_by_role("button", name="Sign in", exact=True).click()
                expect(page).to_have_url(ready["origin"] + "/inventory")
                expect(page.locator("#status")).to_contain_text("Updated", timeout=30000)
                expect(equipped("hardLight", "primary")).to_have_count(1)
                expect(equipped("preacher", "special")).to_have_count(1)
                expect(cell(titan, "primary").locator(f'.item-list [data-item="{item_ids["herRevenge"]}"]')).to_have_count(1)
                screenshot("01-baseline")
                fixed("wrong-hash")
                move(warlock)
                expect(cell(titan, "primary").locator(f'[data-item="{item_ids["herRevenge"]}"]')).to_have_count(0)
                screenshot("02-moved-to-warlock")
                move(titan)
                expect(cell(warlock, "primary").locator(f'[data-item="{item_ids["herRevenge"]}"]')).to_have_count(0)
                screenshot("03-move-restored")
                fixed("invalid-pair")
                refresh()
                expect(equipped("hardLight", "primary")).to_have_count(1)
                expect(equipped("preacher", "special")).to_have_count(1)
                fixed("equip-pair")
                refresh()
                expect(equipped("herRevenge", "primary")).to_have_count(1)
                expect(equipped("planC", "special")).to_have_count(1)
                screenshot("04-two-key-equipped")
                fixed("restore-pair")
                refresh()
                expect(equipped("hardLight", "primary")).to_have_count(1)
                expect(equipped("preacher", "special")).to_have_count(1)
                screenshot("05-equipment-restored")
                assert len(mutations) == 4
                assert all(m["path"] == "/D1/Platform/Destiny/TransferItem/" and m["status"] == 200 for m in mutations)
                assert [m["payload"]["characterId"] for m in mutations] == [titan, warlock, warlock, titan]
                assert [m["payload"]["transferToVault"] for m in mutations] == [True, False, True, False]
                assert all(m["payload"]["itemId"] == item_ids["herRevenge"] for m in mutations)
                result["browser_transfers"] = mutations
                result["identity_namespaces"] = {"titan": ready["titan"], "warlock": ready["warlock"],
                    "items": {name: {"publicId": item_ids[name], "runtimeKey": item["runtime_key_hex"],
                                      "publicHash": item["public_hash"], "rawKind": item["raw_bap_kind"]}
                              for name, item in ready["items"].items()}}
                result["served_assets"] = []
                for name in ["inventory.js", "inventory-api.mjs", "inventory-model.mjs"]:
                    response = page.request.get(ready["origin"] + "/assets/" + name)
                    assert response.status == 200
                    result["served_assets"].append({"name": name, "sha256": sha(response.body())})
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
            (out / "ready.json").unlink(missing_ok=True)
            (out / "result.json").write_text(json.dumps(result, indent=2) + "\n")
    if not result["passed"]:
        raise RuntimeError("Fixture/browser failed; inspect result/log")
    print("PASS: browser character move/restore; real API two-key equip/restore; both refusals atomic")


if __name__ == "__main__":
    main()
