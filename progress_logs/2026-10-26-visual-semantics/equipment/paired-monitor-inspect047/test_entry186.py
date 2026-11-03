"""CPU caller controls using fake process responses; no Docker/PINE execution."""
import copy
import hashlib
import json
from pathlib import Path
import subprocess
import tempfile
import threading
import unittest
from unittest import mock

import entry186 as entry


class EntryTests(unittest.TestCase):
    def fixture(self, root):
        clients={who:dict(**entry.CHARACTERS[who],cid=letter*64,pid=number,
                         start=1000+number,ip='172.30.198.'+str(20+index))
                 for index,(who,letter,number) in enumerate(
                     [('leader','a',41),('follower','b',42)])}
        argv='/run/server127\0serve\0-insecure-local-auth\0-shared-tower\0-local-account-bindings\0/run/bindings.json\0'
        binding='{"172.30.198.20":"pair-leader","172.30.198.21":"pair-follower"}\n'
        proof=dict(status='PASS',runtime_clients=clients,server_cid='c'*64,
                   server_argv_sha256=hashlib.sha256(argv.encode()).hexdigest(),
                   bindings_sha256=hashlib.sha256(binding.encode()).hexdigest())
        preflight=root/'preflight.json'
        preflight.write_text(json.dumps(proof))
        binary=root/'server127';binary.write_bytes(b'fixture-normal-binary')
        runtime=dict(kind='monitor046-owned-deployment',host='test-host',root=str(root),
                     ram=str(root/'ram'),clients=clients,network='trial-network',
                     server=dict(cid='c'*64,ip='172.30.198.10',binary=str(binary),log=str(root/'server.log')),
                     preflight=dict(path=str(preflight),sha256=hashlib.sha256(preflight.read_bytes()).hexdigest()))
        return runtime,proof,argv,binding

    def scope(self):
        return mock.patch.multiple(entry,ROOT=None,RAM=None,CLIENTS={},RUNTIME=None,
                                   PREFLIGHT=None,NETWORK=None,SERVER_LOG=None,SERVER_BINARY=None,create=True)

    def test_changed_ip_cannot_reuse_an_old_deployment_receipt(self):
        with tempfile.TemporaryDirectory() as directory,self.scope():
            runtime,proof,argv,binding=self.fixture(Path(directory))
            runtime['clients']['leader']['ip']='172.30.199.20'
            with mock.patch.object(entry.socket,'gethostname',return_value='test-host'):
                with self.assertRaisesRegex(RuntimeError,'this exact CID/IP/account'):
                    entry.configure_runtime(runtime)
            self.assertIsNone(entry.ROOT)

    def deployment(self, runtime, argv, binding, wrong_ip=False, wrong_argv=False):
        calls=[]
        window=object.__new__(entry.Window)
        def command(who,label,arguments,**options):
            calls.append(label)
            if label=='actual-server-argv':
                raw=argv+'foreign' if wrong_argv else argv
            elif label=='actual-account-bindings':
                raw=binding
            else:
                role=runtime['server'] if label=='server-inspect' else runtime['clients'][label.split('-')[0]]
                ip='172.30.186.20' if wrong_ip and label=='leader-inspect' else role['ip']
                raw=json.dumps([dict(Id=role['cid'],State=dict(Running=True),
                    NetworkSettings=dict(Networks={'trial-network':dict(IPAddress=ip)}))])
            return subprocess.CompletedProcess(arguments,0,raw,'')
        window.command=command
        original=hashlib.sha256
        def digest(raw):
            if raw==b'fixture-normal-binary':
                return mock.Mock(hexdigest=lambda:entry.BINARY_SHA)
            return original(raw)
        with mock.patch.object(entry.hashlib,'sha256',side_effect=digest):
            window.preflight_deployment()
        return calls

    def test_actual_new_ip_argv_and_binding_all_traverse_the_caller(self):
        with tempfile.TemporaryDirectory() as directory,self.scope():
            runtime,proof,argv,binding=self.fixture(Path(directory))
            with mock.patch.object(entry.socket,'gethostname',return_value='test-host'):
                entry.configure_runtime(runtime)
            calls=self.deployment(runtime,argv,binding)
            self.assertEqual(calls,['leader-inspect','follower-inspect','server-inspect',
                                   'actual-server-argv','actual-account-bindings'])

    def test_actual_old_ip_and_unmatched_argv_refuse(self):
        for failure in ('ip','argv'):
            with self.subTest(failure=failure),tempfile.TemporaryDirectory() as directory,self.scope():
                runtime,proof,argv,binding=self.fixture(Path(directory))
                with mock.patch.object(entry.socket,'gethostname',return_value='test-host'):
                    entry.configure_runtime(runtime)
                with self.assertRaisesRegex(RuntimeError,'namespace/address|serving argv'):
                    self.deployment(runtime,argv,binding,wrong_ip=failure=='ip',wrong_argv=failure=='argv')

    def test_required_failure_closes_before_any_source_followup(self):
        with tempfile.TemporaryDirectory() as directory,self.scope():
            root=Path(directory);(root/'setup').mkdir()
            (root/'runtime.json').write_text('{}')
            (root/'window').mkdir()
            order=[]
            class RefusingWindow:
                def __init__(self,label):
                    self.first_refusal=12.5
                    self.directory=root/'window'
                def preflight_deployment(self):
                    order.append('preflight')
                def entry(self,instance):
                    order.append('required-refusal')
                    raise RuntimeError('exact remote owner absent')
            def close(runtime,first):
                self.assertEqual(first,12.5)
                order.append('owned-close')
                return dict(closed=True,closed_within30s=True)
            with mock.patch.object(entry,'ROOT',root),mock.patch.object(entry,'configure_runtime'), \
                    mock.patch.object(entry,'Window',RefusingWindow),mock.patch.object(entry,'close_owned',side_effect=close), \
                    mock.patch('sys.argv',['entry186','--runtime',str(root/'runtime.json'),
                                           '--label','failure','--instance','actual']):
                with self.assertRaisesRegex(RuntimeError,'remote owner absent'):
                    entry.main()
            self.assertEqual(order,['preflight','required-refusal','owned-close'])
            self.assertEqual(len(list((root/'setup').glob('automatic-close186-*.json'))),1)

    def test_failed_worker_blocks_later_dependent_commands(self):
        window=object.__new__(entry.Window)
        window.lock=threading.Lock();window.first_refusal=None
        window.abort=threading.Event();window.sequence=0
        def fail():
            raise RuntimeError('full owner changed')
        with self.assertRaisesRegex(RuntimeError,'full owner changed'):
            window.run_guarded(fail)
        with mock.patch.object(entry.subprocess,'run') as invoke:
            with self.assertRaisesRegex(RuntimeError,'already refused'):
                window.command('leader','never-input',['python3','control'])
            invoke.assert_not_called()

    def test_shutdown_failure_is_persisted_and_never_called_a_pass(self):
        with tempfile.TemporaryDirectory() as directory,self.scope():
            root=Path(directory);(root/'setup').mkdir();(root/'window').mkdir()
            (root/'runtime.json').write_text('{}')
            class RefusingWindow:
                def __init__(self,label):
                    self.first_refusal=None
                    self.directory=root/'window'
                def preflight_deployment(self):
                    raise RuntimeError('required setup failed')
            with mock.patch.object(entry,'ROOT',root),mock.patch.object(entry,'configure_runtime'), \
                    mock.patch.object(entry,'Window',RefusingWindow), \
                    mock.patch.object(entry,'close_owned',side_effect=RuntimeError('full CID differs')), \
                    mock.patch('sys.argv',['entry186','--runtime',str(root/'runtime.json'),
                                           '--label','failure','--instance','actual']):
                with self.assertRaisesRegex(RuntimeError,'missed its30-second'):
                    entry.main()
            receipt=json.loads(next((root/'setup').glob('automatic-close186-*.json')).read_text())
            self.assertFalse(receipt['shutdown']['closed'])
            self.assertIn('full CID differs',receipt['shutdown']['error'])

    def test_evidence_write_failure_does_not_prevent_owned_close(self):
        with tempfile.TemporaryDirectory() as directory,self.scope():
            root=Path(directory);(root/'setup').mkdir();(root/'window').mkdir()
            (root/'runtime.json').write_text('{}')
            class RefusingWindow:
                def __init__(self,label):
                    self.first_refusal=None
                    self.directory=root/'window'
                def preflight_deployment(self):
                    raise RuntimeError('required setup failed')
            write=Path.write_text
            def full(path,*arguments,**keywords):
                if path.name=='refused.json':
                    raise OSError('No space left on device')
                return write(path,*arguments,**keywords)
            with mock.patch.object(entry,'ROOT',root),mock.patch.object(entry,'configure_runtime'), \
                    mock.patch.object(entry,'Window',RefusingWindow), \
                    mock.patch.object(entry,'close_owned',return_value=dict(closed=True,closed_within30s=True)) as close, \
                    mock.patch.object(Path,'write_text',full), \
                    mock.patch('sys.argv',['entry186','--runtime',str(root/'runtime.json'),
                                           '--label','failure','--instance','actual']):
                with self.assertRaisesRegex(RuntimeError,'required setup failed'):
                    entry.main()
                close.assert_called_once()
            receipt=json.loads(next((root/'setup').glob('automatic-close186-*.json')).read_text())
            self.assertTrue(receipt['shutdown']['closed'])
            self.assertIn('No space',receipt['refusal']['record_error'])


if __name__=='__main__':
    unittest.main()
