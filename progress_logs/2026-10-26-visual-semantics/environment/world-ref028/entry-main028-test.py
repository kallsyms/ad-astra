#!/usr/bin/env python3
"""Run the real entry, Results selection, block, and restoration with fixture I/O."""
import contextlib
import copy
import importlib.util
import io
import json
from pathlib import Path
import runpy
import tempfile
from types import SimpleNamespace
import unittest
from unittest.mock import patch

from PIL import Image

BUNDLE = Path(__file__).resolve().parent


def module(name, filename):
    spec = importlib.util.spec_from_file_location(name, BUNDLE / filename)
    value = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(value)
    return value


class WholeEntryTests(unittest.TestCase):
    def test_actual_entry_summary_selection_five_legs_and_both_restorations(self):
        import base64
        import zlib
        import sys
        sys.path.insert(0, str(BUNDLE / 'tools'))
        import rpcs3ctl
        import rpcs3_assist_probe
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            for directory in ('setup', 'native019', 'originals', 'movie', 'requests', 'server'):
                (root / directory).mkdir()
            runtime = SimpleNamespace(ROOT=root, BUNDLE=BUNDLE, TOOLS=BUNDLE / 'tools',
                                      apply=lambda: None, environment=lambda: {})
            state = dict(summary=False, taps=0, calls=[], images=[])
            fixture_module = module('pair_fixture028','world-ref-reader028-test.py')
            memory = fixture_module.TwoWorldFixture()
            original_life = dict(Phase=3, PhaseIndex=3)
            state['life'] = copy.deepcopy(original_life)
            process = ['fixture-process', 1]
            qualification = dict(passed=True, process=process, owner='fixture-owner', native_clock_address=4096)
            (root / 'native019/ordinary-world-qualification023-before.json').write_text(json.dumps(qualification))
            caller = module('caller_fixture028', 'world-ref-caller028.py')

            class Transport(caller.Transport):
                def send(self, label, action, domain='world_reference', **extra):
                    self.used.add(label)
                    self.session = 'fixture-session'
                    state['calls'].append(label)
                    result = dict(session_id=self.session, world_id=f'{123:016x}', alternate_world_id=f'{124:016x}', current={'Index':56},
                                  epoch=0, character_key='200000000ef35ec8', states={},
                                  source_world={'Unknown00':True,'TickIntervalMilliseconds':100},
                                  actual_whole_write_acknowledged=True)
                    if label == 'setup-playing3':
                        state['life'] = copy.deepcopy(extra['setup_state'])
                    if action == 'capture' and domain == 'lifetime':
                        result['baseline'] = copy.deepcopy(state['life'])
                    if label in ('setup-results7', 'cleanup-playing3'):
                        state['life']['Phase'] = extra['value']
                    if label == 'cleanup-original-life':
                        state['life'] = copy.deepcopy(original_life)
                    if label in ('control100','b200','restore'):
                        memory.period[123] = 200 if label == 'b200' else 100
                    if label in ('ref-a','ref-b','ref-a2','ref-restore'):
                        memory.selector = 124 if label == 'ref-b' else 123
                    return result

            def qualified(client, binding=None):
                memory.ticks += 10
                return (dict(world_id=f'{123:016x}', alternate_world_id=f'{124:016x}', current=56, actor_owner='fixture-owner',
                             interval_milliseconds=memory.period[123],ticks=memory.ticks), {'binding':'fixture'})

            class Pine:
                def __init__(self, *args):
                    pass
                def read(self, kind, address):
                    if address == 0x01AB6710:
                        return 4096
                    if address == 4108:
                        memory.ticks += 10
                        return memory.ticks
                    return memory.read(kind,address)
                def read_many(self, requests):
                    return [self.read(*request) for request in requests]

            class Recorder:
                pid = 999
                returncode = None
                def poll(self): return self.returncode
                def terminate(self): self.returncode = 0
                def wait(self, **kwargs): return self.returncode

            reference = json.loads((BUNDLE / 'summary-ui-reference022.json').read_text())
            def screenshot(path):
                image = Image.new('RGB', (1280,720))
                if state['summary']:
                    for item in reference['regions'].values():
                        x0,y0,x1,y1 = item['region']
                        mask = zlib.decompress(base64.b64decode(item['mask_zlib_base64']))
                        for offset, active in enumerate(mask):
                            if active:
                                image.putpixel((x0+offset%(x1-x0),y0+offset//(x1-x0)),(255,255,255))
                image.save(path)
                state['images'].append(Path(path).name)

            def fixture_load(real_load):
                def load(name, path):
                    value = real_load(name, path)
                    if Path(path).name == 'world-ref-caller028.py': value.Transport = Transport
                    if Path(path).name == 'world-clock-reader023.py': value.qualified_sample = qualified
                    if Path(path).name == 'world-ref-reader028.py':
                        value.base.world_candidates = memory.discovery
                        value.base.resource_for_index = memory.resource
                        value.base.qualified_sample = memory.qualified
                        value.base.load_summary = lambda: type('Summary',(),{'resolve':None})()
                    return value
                return load

            def run(command, **kwargs):
                filename = Path(command[1]).name
                if filename in ('prepare-results028.py','world-ref-block028.py'):
                    value = module('actual_'+filename.replace('.','_'), filename)
                    value.load = fixture_load(value.load)
                    with contextlib.redirect_stdout(io.StringIO()): value.main()
                elif filename == 'control020.py':
                    if 'screenshot' in command: screenshot(command[-1])
                    elif 'r1' in command:
                        state['taps'] += 1
                        state['summary'] = True
                elif filename not in ('identity-preflight021.py','qualify-world023-before.py','qualify-world023-after.py'):
                    raise AssertionError(command)
                return SimpleNamespace(returncode=0, stdout='fixture I/O',stderr='')

            with patch.dict('sys.modules',{'runtime020':runtime}), \
                 patch.object(rpcs3ctl,'PineClient',Pine), \
                 patch.object(rpcs3_assist_probe,'process_identity',return_value=tuple(process)), \
                 patch('subprocess.run',side_effect=run), patch('subprocess.Popen',return_value=Recorder()), \
                 patch('time.sleep'), contextlib.redirect_stdout(io.StringIO()):
                runpy.run_path(str(BUNDLE/'in-world-entry028.py'),run_name='__main__')
            result = json.loads((root/'block-result028.json').read_text())
            self.assertEqual(result['status'],'complete')
            self.assertTrue(result['interval_restored'])
            self.assertEqual(state['taps'],1)
            self.assertEqual([row['after']['interval_milliseconds'] for row in result['legs']],[200,100,200])
            self.assertTrue(result['reference_restored'])
            self.assertEqual(memory.selector,123)
            self.assertEqual(state['calls'][-3:],['restore','cleanup-playing3','cleanup-original-life'])
            self.assertEqual(state['life'],original_life)
            self.assertEqual(memory.period[123],100)
            self.assertIn('restored-playing-028.png',state['images'])
            self.assertEqual(json.loads((root/'entry-result028.json').read_text())['status'],'complete')


if __name__ == '__main__':
    unittest.main()
