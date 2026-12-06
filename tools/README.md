# PS4 development tools

Use the [Orbis lab instructions](ps4/README.md) for shadNet sign-in, catalog generation, package extraction and shadPS4 operation. The [port notes](../notes/ps4-port.md) link tools and evidence for each supported activity. Live control helpers are documented in the [assist guide](ps4/assist-usage.md).

## Shared tools

- `package_sensor_catalog.py`, `package_native_types.py` and `package_unlock_contexts.py` support native scene and resource extraction.
- `generate_selected_schema.py` and `static_bap_schema.py` regenerate the structural baseline used by the Orbis schema overrides from the historical descriptor source.
- `verify_bubble_roundtrip.py` reads server traces for scene transition checks.
- `diff_bap_capture.py` and `diff_bap_traces.py` compare BAP records. Preserve connection identity when comparing interleaved traces.
- `ad_astra_config.py` creates private consumer configuration. Supply the PS4 account origin and game API URLs. `ad_astra_api.py` calls the authenticated game API.
- `export_git_history.py` and `check_container_image.py` prepare and verify local service images. See the [build instructions](../deploy/README.md).

## Offline checks

From the repository root:

```sh
python3 -m unittest discover -s tools/tests
python3 -m unittest discover -s tools/ps4
node --test tools/tests/inventory_model.test.mjs
```

Run on Linux to exercise the X11 worker’s process-identity and held-key release tests. The browser integration requires Playwright and Chromium, uses disposable local databases and accepts a new output directory:

```sh
python3 tools/tests/inventory_browser.py --offline-icons --output-dir .d1/ps4/inventory-browser
```
