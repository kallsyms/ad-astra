"""Derive the single-client cold recipe from the qualified contact030 recipe.

This renders files only. The rendered create script remains a separate, explicit
host action; no emulator/server is started by either renderer or create script.
"""

import argparse
from pathlib import Path

HERE = Path(__file__).resolve().parent
BASE = HERE.parents[1]


def replace_once(text, old, new):
    assert text.count(old) == 1, old
    return text.replace(old, new)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--phase", choices=("A", "B", "A2"), required=True)
    args = parser.parse_args()
    phase = args.phase
    original = BASE / "identity/contact-recipient030/create_runtime030.py"
    text = original.read_text()
    root = "/home/nickgregory/d1-visual-semantics-20261026/environment-tower-state009"
    text = replace_once(text, "Create the owned same-host pair, without booting either native client.",
                        "Create one owned cold row4 pair; no native boot or server start.")
    text = replace_once(text, 'ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/identity-contact030")',
                        f'ROOT = Path("{root}/{phase}")')
    text = replace_once(text, 'SHARED = Path("/home/nickgregory/d1-visual-semantics-20261026/shared/tools")',
                        f'SHARED = Path("{root}/tools")')
    text = replace_once(text,
        '    run(["docker", "network", "create", "--driver", "bridge", "--subnet", "172.30.254.0/24", NETWORK])',
        '    network = json.loads(run(["docker", "network", "inspect", NETWORK]))[0]\n'
        '    assert not network["Containers"], "namespace254 must be empty before creating the cold pair"')
    text = text.replace("d1-identity-contact030-server", f"d1-environment-tower-state009-{phase}-server")
    text = text.replace('f"d1-identity-contact030-{role}"', f'"d1-environment-tower-state009-{phase}-client"')
    text = text.replace("/run/bin/d1-v2-server-contact030", "/run/bin/server008")
    text = text.replace("/run/server/fixture030.sqlite", "/run/server/fixture.sqlite")
    text = text.replace("/run/server/account-bindings030.json", "/run/server/account-bindings.json")
    text = replace_once(text, '    server += bind(ROOT, "/run")',
                        f'    server += ["--env", "D1_COLD_TOWER_PHASE={phase}"]\n'
                        f'    server += ["--label", "org.d1.trial=environment-tower-state009", "--label", "org.d1.phase={phase}"]\n'
                        '    server += bind(ROOT, "/run")\n'
                        f'    server += bind("{root}/bin/server008", "/run/bin/server008", True)')
    text = replace_once(text, '    for role, address in [("subject", "172.30.254.20"), ("observer", "172.30.254.21")]:',
                        '    for role, address in [("client", "172.30.254.21")]:')
    text = replace_once(text, '        root = ROOT / role', '        root = ROOT')
    text = replace_once(text, '        for device in [',
                        f'        argv += ["--label", "org.d1.trial=environment-tower-state009", "--label", "org.d1.phase={phase}"]\n'
                        '        for device in [')
    text = replace_once(text, '        argv += bind(ROOT / "contact-tools", "/run/contact-tools", True)\n', "")
    text = replace_once(text, '"rows": {"subject": 3, "observer": 4}', '"rows": {"client": 4}')
    text = replace_once(text,
        '"clients": ["d1-identity-contact030-subject", "d1-identity-contact030-observer"]',
        f'"clients": ["d1-environment-tower-state009-{phase}-client"]')
    text = text.replace("runtime030-created.json", "runtime010-created.json")
    text = text.replace("created exact owned server and two stopped clients; no native boot",
                        "created exact owned server and one stopped row4 client; no native boot")
    # The cloned profile stays private. Only this non-secret ICD descriptor and
    # the already-reviewed namespace address helper are copied from the recipe.
    text = replace_once(text, '    assert ROOT.is_dir()',
        '    assert ROOT.is_dir()\n'
        '    import shutil\n'
        '    source = Path("/home/nickgregory/d1-visual-semantics-20261026/identity-contact030")\n'
        '    shutil.copyfile(source / "configure_addresses.py", ROOT / "configure_addresses.py")\n'
        '    shutil.copyfile(source / "observer/nvidia_icd.json", ROOT / "nvidia_icd.json")')
    output = HERE / f"create-cold-{phase}010.py.txt"
    with output.open("x") as stream:
        stream.write(text)
    print(output)


if __name__ == "__main__":
    main()
