#!/usr/bin/env python3
"""Headless inventory UI integration test against disposable real auth/game APIs.

Install playwright and its Chromium browser, then run:
  python3 tools/tests/inventory_browser.py --output-dir .d1/runlogs/inventory-web
The fixture uses a loopback Bungie OAuth and Destiny API provider.
"""
import argparse
import json
import os
from pathlib import Path
import subprocess
import time
from urllib.parse import parse_qs, urlparse

from playwright.sync_api import sync_playwright, expect


def import_guardians(page):
    page.locator('form[action="/links/bungie"] button').click()
    form = page.locator('#import-form')
    choices = form.locator('select[name="character"]')
    availability = page.locator('#import-availability')
    submit = page.locator('#import-submit')
    expect(availability).to_contain_text('2 of 3', timeout=15000)
    expect(choices.locator('option')).to_have_count(3)
    sources = {}
    for value in choices.locator('option').evaluate_all('options => options.map(o => o.value)'):
        source = json.loads(value)
        sources[source['membershipType'], source['membershipId'], source['characterId']] = value
    assert set(sources) == {(2, '777', '901'), (2, '777', '902'), (1, '888', '903')}, sources
    choices.select_option(sources[2, '777', '901'])
    expect(submit).to_be_enabled()
    submit.click()
    expect(page.locator('.notice')).to_have_text('Character imported.', timeout=30000)
    expect(availability).to_contain_text('already has 3 characters', timeout=30000)
    expect(submit).to_be_disabled()
    expect(choices.locator('option')).to_have_count(2)
    remaining = choices.locator('option').evaluate_all('options => options.map(o => JSON.parse(o.value).characterId)')
    assert set(remaining) == {'902', '903'}, remaining
    page.reload()
    expect(availability).to_contain_text('already has 3 characters', timeout=15000)
    expect(choices.locator('option')).to_have_count(2)
    environment = form.locator('select[name="environment"]')
    environment.select_option('live')
    expect(availability).to_contain_text('0 of 3 character slots used in Live', timeout=15000)
    expect(choices.locator('option')).to_have_count(3)
    expect(submit).to_be_enabled()
    choices.select_option(sources[1, '888', '903'])
    submit.click()
    expect(page.locator('.notice')).to_have_text('Character imported.', timeout=30000)
    environment.select_option('live')
    expect(availability).to_contain_text('1 of 3 character slots used in Live', timeout=15000)
    expect(choices.locator('option')).to_have_count(2)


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
                expect(page.locator('#import-form')).to_have_count(0)
                page.get_by_role('button', name='Sign out', exact=True).click()
                page.get_by_label('Username', exact=True).fill(data['username'])
                page.get_by_label('Password', exact=True).fill(data['password'])
                page.get_by_role('button', name='Sign in', exact=True).click()
                expect(page).to_have_url(data['origin'] + '/inventory')
                expect(page.locator('.column-head')).to_have_count(3, timeout=30000)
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
                vault.locator(item_selector).drag_to(target.locator('.equip-zone'))
                expect(target.locator(item_selector)).to_have_count(1, timeout=15000)
                target.locator(item_selector).click()
                expect(target.locator('.equip-zone').locator(item_selector)).to_have_count(1, timeout=15000)
                expect(page.locator('#status')).to_have_text('')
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
                expect(page.locator('form[action="/links/shadnet"]')).to_be_visible()
                expect(page.get_by_role('navigation').get_by_role('button', name='Sign out')).to_be_visible()
                import_guardians(page)
                page.get_by_role('link', name='Inventory', exact=True).click()
                expect(page.locator('.column-head')).to_have_count(4, timeout=15000)
                expect(page.locator('.column-head').filter(has_text='Level 23')).to_have_count(1)
                page.locator('#environment').select_option('live')
                expect(page.locator('.column-head')).to_have_count(2, timeout=15000)
                expect(page.locator('.column-head').filter(has_text='Level 10')).to_have_count(1)
                assert not errors, errors
                mutations = [path for method, path in api_calls if method == 'POST']
                assert mutations == ['/D1/Platform/Destiny/' + action + '/' for action in [
                    'TransferItem', 'TransferItem', 'EquipItem', 'SetLockState',
                    'EquipItem', 'TransferItem', 'TransferItem',
                ]], mutations
                assert all(path.startswith('/D1/Platform/') for _, path in api_calls), api_calls
                browser.close()
            tested = [
                'first-login-account', 'return-login-inventory', 'headers', 'icons', 'search-dimming',
                'drag-vault', 'drag-character', 'equip', 'lock', 'reload-persistence', 'equipped-replacement',
                'mobile-layout', 'navigation', 'shadnet-account-link', 'bungie-oauth', 'ps4-character-import',
                'xbox-one-character-import', 'import-history-filter', 'import-character-limit', 'import-environment-change',
            ]
            (out / 'result.json').write_text(json.dumps({'passed': True, 'tested': tested}, indent=2) + '\n')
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
