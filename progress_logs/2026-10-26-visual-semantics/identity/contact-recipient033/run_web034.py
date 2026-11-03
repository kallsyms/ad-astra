#!/usr/bin/env python3
"""Finite successor to tools/tests/inventory_browser.py, using real services.

Run only against the private TestIdentityDisplayNameBrowserFixture overlay.
Both accounts and auth identities are synthetic; all traffic stays on loopback.
"""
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
    parser.add_argument("--source", type=Path, required=True)
    parser.add_argument("--output-dir", type=Path, required=True)
    parser.add_argument("--tmp-dir", type=Path, required=True)
    args = parser.parse_args()
    source = args.source.resolve()
    out = args.output_dir.resolve()
    out.mkdir(parents=True, exist_ok=False)
    args.tmp_dir.mkdir(parents=True, exist_ok=True)
    env = dict(os.environ, GOMAXPROCS="2", GOTMPDIR=str(args.tmp_dir.resolve()),
               D1_IDENTITY_DISPLAY_NAME_DIR=str(out))
    command = ["go", "test", "-p", "2", "./v2/internal/accountservice", "-run",
               "^TestIdentityDisplayNameBrowserFixture$", "-count=1", "-timeout=5m", "-v"]
    result = {"passed": False, "command": command,
              "source": str(source), "scope": "Account.DisplayName web inventory account selector only"}
    with (out / "fixture.log").open("w") as log:
        fixture = subprocess.Popen(command, cwd=source, env=env, stdout=log, stderr=subprocess.STDOUT)
        try:
            deadline = time.monotonic() + 120
            while not (out / "ready.json").exists():
                if fixture.poll() is not None or time.monotonic() > deadline:
                    raise RuntimeError("Disposable fixture did not become ready; inspect fixture.log")
                time.sleep(.2)
            ready = json.loads((out / "ready.json").read_text())
            responses, errors, inventory_requests = [], [], []
            with sync_playwright() as p:
                browser = p.chromium.launch(headless=True, args=["--no-sandbox"])
                result["browser_version"] = browser.version
                page = browser.new_page(viewport={"width": 1440, "height": 900})

                def guard_route(route):
                    host = urlparse(route.request.url).hostname
                    if host not in {"127.0.0.1", "localhost"}:
                        raise AssertionError("Unexpected external request")
                    route.continue_()

                def record_response(response):
                    parsed = urlparse(response.url)
                    params = parse_qs(parsed.query)
                    if parsed.path == "/inventory/api":
                        inventory_requests.append({"method": response.request.method,
                                                   "path": params.get("path", [""])[0],
                                                   "status": response.status})
                        if params.get("path") == ["/D1/Platform/User/GetMembershipsForCurrentUser/"]:
                            responses.append(response.json())

                page.route("**/*", guard_route)
                page.on("pageerror", lambda error: errors.append(str(error)))
                page.on("response", record_response)
                page.goto(ready["origin"])
                page.get_by_label("Username", exact=True).fill(ready["username"])
                page.get_by_label("Password", exact=True).fill(ready["password"])
                page.get_by_role("button", name="Sign in", exact=True).click()
                expect(page).to_have_url(ready["origin"] + "/inventory")
                expect(page.locator("#account-field")).to_be_visible(timeout=30000)
                expect(page.locator("#membership option")).to_have_count(2)
                expect(page.locator("#status")).to_contain_text("Updated", timeout=30000)
                options = page.locator("#membership option").evaluate_all(
                    "nodes => nodes.map(n => ({value:n.value,text:n.textContent}))")
                expected = {c["membershipId"]: c["storedName"] for c in ready["cases"]}
                assert {o["value"]: o["text"] for o in options} == expected
                assert not ({c["providerName"] for c in ready["cases"]} & {o["text"] for o in options})
                result["options"] = options
                result["visual_states"] = []
                for index, case in enumerate(ready["cases"]):
                    page.locator("#membership").select_option(case["membershipId"])
                    expect(page.locator("#membership")).to_have_value(case["membershipId"])
                    expect(page.locator("#status")).to_contain_text("Updated", timeout=30000)
                    expect(page.locator("#refresh")).to_be_enabled()
                    selected = page.locator("#membership").evaluate("s => s.selectedOptions[0].textContent")
                    assert selected == case["storedName"]
                    shot = out / ("stored-alpha.png" if index == 0 else "stored-beta.png")
                    page.screenshot(path=str(shot), full_page=True)
                    result["visual_states"].append({"membershipId": case["membershipId"],
                                                   "selected_text": selected,
                                                   "screenshot": shot.name,
                                                   "sha256": hashlib.sha256(shot.read_bytes()).hexdigest()})
                result["served_assets"] = []
                for name in ["inventory.js", "inventory-api.mjs"]:
                    response = page.request.get(ready["origin"] + "/assets/" + name)
                    raw = response.body()
                    expected_raw = (source / "v2/internal/accountservice/web" / name).read_bytes()
                    assert response.status == 200 and raw == expected_raw
                    result["served_assets"].append({"name": name, "sha256": hashlib.sha256(raw).hexdigest()})
                assert responses and not errors, errors
                for response in responses:
                    actual = response["Response"]["destinyMemberships"]
                    assert {a["membershipId"]: a["displayName"] for a in actual} == expected
                    assert all(a["membershipType"] == 2 for a in actual)
                assert all(r["status"] == 200 and r["method"] == "GET" for r in inventory_requests)
                result["membership_responses"] = responses
                result["inventory_requests"] = inventory_requests
                result["page_errors"] = errors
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
            if (out / "accounts-after.json").exists():
                before = (out / "accounts-before.json").read_bytes()
                after = (out / "accounts-after.json").read_bytes()
                result["account_rows_unchanged"] = before == after
                result["account_rows_sha256"] = hashlib.sha256(before).hexdigest()
            (out / "ready.json").unlink(missing_ok=True)
            (out / "result.json").write_text(json.dumps(result, indent=2) + "\n")
    if not result["passed"]:
        raise RuntimeError("Fixture or browser checks failed; inspect result and log")
    print("PASS: exact stored account names rendered by real inventory frontend; fixture closed")


if __name__ == "__main__":
    main()
