#!/usr/bin/env python3
"""Headless inventory UI integration test against disposable real auth/game APIs.

Install playwright and its Chromium browser, then run:
  python3 tools/tests/inventory_browser.py --output-dir .d1/runlogs/inventory-web
No live accounts, emulator, production environment or Bungie OAuth is used.
"""
import argparse
import json
import os
from pathlib import Path
import subprocess
import time
from urllib.parse import parse_qs, urlparse

from playwright.sync_api import sync_playwright, expect


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--output-dir', type=Path, required=True)
    parser.add_argument('--offline-icons', action='store_true', help='stub external images for network-independent CI')
    args = parser.parse_args()
    out = args.output_dir.resolve()
    out.mkdir(parents=True, exist_ok=False)
    root = Path(__file__).resolve().parents[2]
    env = {**os.environ, 'D1_INVENTORY_BROWSER_DIR': str(out)}
    with (out / 'fixture.log').open('w') as log:
        fixture = subprocess.Popen(['go', 'test', './v2/internal/accountservice', '-run', '^TestInventoryBrowserFixture$', '-count=1', '-timeout=6m'], cwd=root, env=env, stdout=log, stderr=subprocess.STDOUT)
        try:
            deadline = time.monotonic() + 120
            while not (out / 'ready.json').exists():
                if fixture.poll() is not None or time.monotonic() > deadline:
                    raise RuntimeError('Fixture failed: ' + (out / 'fixture.log').read_text())
                time.sleep(.2)
            data = json.loads((out / 'ready.json').read_text())
            with sync_playwright() as p:
                browser = p.chromium.launch(headless=True, args=['--no-sandbox'])
                page = browser.new_page(viewport={'width': 1540, 'height': 1050})
                if args.offline_icons:
                    page.route('https://www.bungie.net/common/**', lambda route: route.fulfill(content_type='image/svg+xml', body='<svg xmlns="http://www.w3.org/2000/svg" width="60" height="60"><rect width="60" height="60" fill="#51617a"/></svg>'))
                api_calls = []
                def record_api(request):
                    if urlparse(request.url).path == '/inventory/api':
                        params = parse_qs(request.post_data or urlparse(request.url).query)
                        api_calls.append((request.method, params.get('path', [''])[0]))
                page.on('request', record_api)
                errors = []
                page.on('pageerror', lambda error: errors.append(str(error)))
                page.goto(data['origin'])
                page.get_by_label('Username', exact=True).fill('new-browser-user')
                page.get_by_label('Password', exact=True).fill('new disposable browser password')
                page.get_by_role('button', name='Create account', exact=True).click()
                expect(page).to_have_url(data['origin'] + '/account')
                expect(page.get_by_role('navigation')).to_contain_text('Inventory')
                page.get_by_role('button', name='Sign out', exact=True).click()
                page.get_by_label('Username', exact=True).fill(data['username'])
                page.get_by_label('Password', exact=True).fill(data['password'])
                page.get_by_role('button', name='Sign in', exact=True).click()
                expect(page).to_have_url(data['origin'] + '/inventory')
                expect(page.locator('.column-head')).to_have_count(4, timeout=30000)
                expect(page.locator('.column-head').last).to_contain_text('Vault')
                expect(page.locator('.column-head').first).to_contain_text('Level 40')
                expect(page.locator('.column-head').first).to_contain_text('280')
                # Icons are Bungie manifest paths. A failed external image must
                # fall back without breaking the item or any inventory action.
                assert page.locator('.item img[src^="https://www.bungie.net/common/"]').count() > 0
                page.locator('.item img').evaluate_all("imgs => Promise.all(imgs.filter(img => img.getBoundingClientRect().top < window.innerHeight).map(img => img.decode()))")
                page.screenshot(path=str(out / 'inventory-desktop.png'), full_page=True)
                before = page.locator('.item').count()
                page.get_by_label('Search inventory').fill('definitely-not-an-item')
                expect(page.locator('.item.non-match')).to_have_count(before)
                expect(page.locator('.item')).to_have_count(before)
                page.get_by_label('Search inventory').fill('')
                item_selector = f'.item[data-item="{data["itemId"]}"]'
                source = page.locator(item_selector)
                vault = page.locator('.slot-cell[data-destination="vault"][data-slot="primary"]')
                source.drag_to(vault)
                expect(vault.locator(item_selector)).to_have_count(1, timeout=15000)
                target = page.locator(f'.slot-cell[data-destination="{data["characters"][1]}"][data-slot="primary"]')
                vault.locator(item_selector).drag_to(target)
                expect(target.locator(item_selector)).to_have_count(1, timeout=15000)
                target.locator(item_selector).click()
                page.get_by_role('button', name='Equip', exact=True).click()
                expect(page.locator('#status')).to_contain_text('equipped', timeout=15000)
                expect(target.locator('.equip-zone').locator(item_selector)).to_have_count(1)
                page.get_by_role('button', name='Lock', exact=True).click()
                expect(page.get_by_role('button', name='Unlock', exact=True)).to_be_enabled(timeout=15000)
                page.get_by_role('button', name='Close item details').click()
                page.reload()
                expect(target.locator('.equip-zone').locator(item_selector)).to_have_count(1, timeout=15000)
                expect(target.locator(item_selector).locator('.locked')).to_have_count(1)
                # Move equipped gear back: a spare is equipped automatically.
                back = page.locator(f'.slot-cell[data-destination="{data["characters"][0]}"][data-slot="primary"]')
                target.locator(item_selector).drag_to(back)
                expect(back.locator(item_selector)).to_have_count(1, timeout=15000)
                expect(target.locator('.equip-zone .item')).to_have_count(1)
                page.set_viewport_size({'width': 390, 'height': 844})
                page.screenshot(path=str(out / 'inventory-mobile.png'), full_page=True)
                assert page.evaluate('document.documentElement.scrollWidth <= window.innerWidth'), 'page spills horizontally; inventory should scroll internally'
                page.get_by_role('link', name='Account', exact=True).click()
                expect(page.get_by_role('heading', name='1. Link RPCN')).to_be_visible()
                expect(page.get_by_role('navigation').get_by_role('button', name='Sign out')).to_be_visible()
                assert not errors, errors
                mutations = [path for method, path in api_calls if method == 'POST']
                assert mutations == ['/D1/Platform/Destiny/' + action + '/' for action in [
                    'TransferItem', 'TransferItem', 'EquipItem', 'SetLockState',
                    'EquipItem', 'TransferItem', 'TransferItem',
                ]], mutations
                assert all(path.startswith('/D1/Platform/') for _, path in api_calls), api_calls
                browser.close()
            (out / 'result.json').write_text(json.dumps({'passed': True, 'tested': ['first-login-account', 'return-login-inventory', 'headers', 'icons', 'search-dimming', 'drag-vault', 'drag-character', 'equip', 'lock', 'reload-persistence', 'equipped-replacement', 'mobile-layout', 'navigation']}, indent=2) + '\n')
            print('Inventory browser integration passed:', out)
        finally:
            (out / 'done').touch()
            try:
                fixture.wait(timeout=10)
            except subprocess.TimeoutExpired:
                fixture.terminate()
                fixture.wait(timeout=10)
            (out / 'ready.json').unlink(missing_ok=True)


if __name__ == '__main__':
    main()
