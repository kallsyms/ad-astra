#!/usr/bin/env python3
"""Observe the existing real inventory browser fixture's DB-policy recipient.

Reuses TestInventoryBrowserFixture and the standard Playwright flow. Only the
upstream provider and external icons are fixtures; local DB/API/UI are real.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import subprocess
import time
from urllib.parse import urlparse

from playwright.sync_api import expect, sync_playwright


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source", type=Path, required=True)
    parser.add_argument("--output-dir", type=Path, required=True)
    parser.add_argument("--tmp-dir", type=Path, required=True)
    args = parser.parse_args()
    source, out = args.source.resolve(), args.output_dir.resolve()
    out.mkdir(parents=True, exist_ok=False)
    args.tmp_dir.mkdir(parents=True, exist_ok=True)
    env = dict(os.environ, GOMAXPROCS="2", GOTMPDIR=str(args.tmp_dir.resolve()),
               D1_INVENTORY_BROWSER_DIR=str(out))
    command = ["go", "test", "-p", "2", "./v2/internal/accountservice", "-run",
               "^TestInventoryBrowserFixture$", "-count=1", "-timeout=5m", "-v"]
    result = {"passed": False, "command": command, "source": str(source),
              "scope": "db.MaxCharactersPerAccount web import-limit explanation only"}
    with (out / "fixture.log").open("w") as log:
        fixture = subprocess.Popen(command, cwd=source, env=env,
                                   stdout=log, stderr=subprocess.STDOUT)
        try:
            deadline = time.monotonic() + 120
            while not (out / "ready.json").exists():
                if fixture.poll() is not None or time.monotonic() > deadline:
                    raise RuntimeError("Existing browser fixture did not become ready")
                time.sleep(.2)
            ready = json.loads((out / "ready.json").read_text())
            assert len(set(ready["characters"])) == 3
            responses, errors, external = [], [], []
            with sync_playwright() as p:
                browser = p.chromium.launch(headless=True, args=["--no-sandbox"])
                result["browser_version"] = browser.version
                page = browser.new_page(viewport={"width": 1440, "height": 1100})

                def route_request(route):
                    url = urlparse(route.request.url)
                    if url.hostname in {"127.0.0.1", "localhost"}:
                        route.continue_()
                    elif url.hostname == "www.bungie.net" and url.path.startswith("/common/"):
                        route.fulfill(content_type="image/svg+xml", body='<svg xmlns="http://www.w3.org/2000/svg" width="60" height="60"><rect width="60" height="60" fill="#51617a"/></svg>')
                    else:
                        external.append(route.request.url)
                        route.abort()

                def record_response(response):
                    if urlparse(response.url).path == "/imports/status":
                        assert response.request.method == "GET"
                        responses.append({"status": response.status, "body": response.json()})

                page.route("**/*", route_request)
                page.on("pageerror", lambda error: errors.append(str(error)))
                page.on("response", record_response)
                page.goto(ready["origin"])
                page.get_by_label("Username", exact=True).fill(ready["username"])
                page.get_by_label("Password", exact=True).fill(ready["password"])
                page.get_by_role("button", name="Sign in", exact=True).click()
                expect(page).to_have_url(ready["origin"] + "/inventory")
                page.get_by_role("navigation").get_by_role("link", name="Account", exact=True).click()
                expect(page).to_have_url(ready["origin"] + "/account")
                notice = page.locator("#import-availability")
                expected = "This RPCN account already has 3 characters in Sandbox. Delete a character before importing another."
                expect(notice).to_have_text(expected, timeout=30000)
                expect(page.locator('#import-form select[name="character"] option')).to_have_count(2)
                expect(page.locator("#import-submit")).to_be_disabled()
                page.locator("#import-refresh").click()
                expect(notice).to_have_text(expected, timeout=30000)
                expect(page.locator("#import-submit")).to_be_disabled()
                assert len(responses) >= 2
                for response in responses:
                    assert response["status"] == 200
                    body = response["body"]
                    assert body["ErrorCode"] == 1
                    accounts = body["Response"]["accounts"]
                    assert len(accounts) == 1
                    assert accounts[0]["characterCount"] == accounts[0]["characterLimit"] == 3
                    assert accounts[0]["rpcnIssuer"] == "test-issuer"
                    assert accounts[0]["rpcnUserId"] == "demo"
                served = page.request.get(ready["origin"] + "/assets/import.js")
                asset = (source / "v2/internal/accountservice/web/import.js").read_bytes()
                assert served.status == 200 and served.body() == asset
                assert not errors and not external, (errors, external)
                shot = out / "account-full-three.png"
                page.screenshot(path=str(shot), full_page=True)
                result.update({"notice_text": notice.inner_text(),
                               "import_disabled": page.locator("#import-submit").is_disabled(),
                               "eligible_upstream_choices": 2,
                               "actual_fixture_character_ids": ready["characters"],
                               "actual_import_status_responses": responses,
                               "served_import_js_sha256": hashlib.sha256(asset).hexdigest(),
                               "screenshot": shot.name,
                               "screenshot_sha256": hashlib.sha256(shot.read_bytes()).hexdigest(),
                               "page_errors": errors, "unexpected_external_requests": external})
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
        raise RuntimeError("Existing fixture or policy web observation failed")
    print("PASS: real Account page shows DB three-character limit; disposable fixture closed")


if __name__ == "__main__":
    main()
