import copy
import importlib.util
import json
from pathlib import Path
import sqlite3
import subprocess
import sys
import tempfile
import unittest

import preflight110 as preflight
import run_channels110 as caller


class Sequence(unittest.TestCase):
    def plan(self):
        fields=caller.fields0()
        applied=[dict(revision=fields['field'+str(i)],immediate_revision=fields['field'+str(i+1)],
                      current=fields['field'+str(i+2)],target=fields['field'+str(i+2)]) for i in (0,3,6)]
        return caller.prepare(fields,applied)

    def publish(self,step,phase):
        values=phase['fields']
        return {},dict(frame_ts=10),dict(channels=[dict(revision=values['field'+str(i)],immediate_revision=values['field'+str(i+1)],target=values['field'+str(i+2)]) for i in (0,3,6)],authority=dict(handle='8080279a',fields=[1],outer=7))

    def observe(self,phase,after,deadline):
        channels=copy.deepcopy(phase['expected_applied'])
        a=dict(read_start_unix=10,native_ticks=[1,2],physical=dict(channels=copy.deepcopy(channels)))
        if phase['requires_intermediate_sample']: a['physical']['channels'][phase['channel']]['current']=.5
        b=copy.deepcopy(a);b['native_ticks']=[3,4];b['physical']['channels']=channels
        return [a,b]

    def test_complete_twelve_and_target_restore(self):
        value=caller.perform(self.plan(),self.publish,self.observe,0,90,lambda:1)
        self.assertEqual(12,len(value['phases']))
        self.assertFalse(value['pixel_verification'])
        self.assertEqual([1,0,1],[x['target'] for x in value['phases'][-1]['last']['physical']['channels']])
        self.assertEqual([1,1,0],[x['immediate_revision'] for x in value['phases'][-1]['last']['physical']['channels']])

    def test_uncertain_write_never_calls_next(self):
        calls=[]
        def publish(step,phase):
            calls.append(step)
            raise caller.UncertainWrite('no whole-write receipt')
        with self.assertRaises(caller.UncertainWrite): caller.perform(self.plan(),publish,self.observe,0,90,lambda:1)
        self.assertEqual([1],calls)

    def test_no_intermediate_refuses_before_immediate(self):
        calls=[]
        def publish(step,phase): calls.append(step);return self.publish(step,phase)
        def observe(phase,after,deadline):
            rows=self.observe(phase,after,deadline)
            rows[0]=copy.deepcopy(rows[-1])
            return rows
        with self.assertRaisesRegex(RuntimeError,'intermediate'): caller.perform(self.plan(),publish,observe,0,90,lambda:1)
        self.assertEqual([1,2,3],calls)

    def test_expiry_is_zero_publications(self):
        calls=[]
        with self.assertRaisesRegex(RuntimeError,'expired'): caller.perform(self.plan(),lambda *x:calls.append(x),self.observe,0,90,lambda:90)
        self.assertEqual([],calls)

    def test_whole_packet_other_fields_must_hold(self):
        def publish(step,phase):
            receipt,frame,decoded=self.publish(step,phase)
            decoded['authority']['outer']=step
            return receipt,frame,decoded
        with self.assertRaisesRegex(RuntimeError,'outer authority'): caller.perform(self.plan(),publish,self.observe,0,90,lambda:1)

    def test_stale_or_equal_revision_native_misapply_refused(self):
        def observe(phase,after,deadline):
            rows=self.observe(phase,after,deadline)
            if phase['phase']=='equal-revision-opposite-target':
                for row in rows: row['physical']['channels'][0]['target']=0
            return rows
        with self.assertRaisesRegex(RuntimeError,'settle'): caller.perform(self.plan(),self.publish,observe,0,90,lambda:1)


class InitialSettling(unittest.TestCase):
    def success(self,owner=7):
        return dict(returncode=0,stderr='',stdout=json.dumps(dict(physics=dict(owner=owner),camera=dict(camera_mode=4),uuid='PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a')))

    def test_two_empty_reads_then_success_has_full_final_guard(self):
        reads=[dict(returncode=1,stderr=caller.EMPTY_PHYSICS,stdout='')]*2+[self.success()]
        guards=[]
        result=caller.settle_initial(lambda:guards.append(1),lambda:reads.pop(0),7,lambda:0,lambda _:None)
        self.assertEqual(3,len(result['attempts']))
        self.assertEqual(4,len(guards))

    def test_initial_camera_waits_read_only_then_requires_full_guard(self):
        guards=[0]
        def guard():
            guards[0]+=1
            if guards[0]<3:raise caller.InitialCameraSettling()
        result=caller.settle_initial(guard,lambda:self.success(),7,lambda:0,lambda _:None)
        self.assertEqual('qualified_initial_physics',result['status'])
        self.assertEqual(4,guards[0])

    def test_never_ready_is_bounded_and_no_publication(self):
        now=[0]
        def sleep(seconds):now[0]+=seconds
        with self.assertRaisesRegex(RuntimeError,'no publication'):
            caller.settle_initial(lambda:None,lambda:dict(returncode=1,stderr=caller.EMPTY_PHYSICS,stdout=''),7,lambda:now[0],sleep)
        self.assertLess(now[0],3.2)

    def test_foreign_error_and_owner_are_not_loading(self):
        for result in (dict(returncode=1,stderr='error: foreign owner',stdout=''),self.success(owner=8)):
            with self.subTest(result=result),self.assertRaises(RuntimeError):
                caller.settle_initial(lambda:None,lambda:result,7,lambda:0,lambda _:None)

    def test_deadline_after_source_guard_has_zero_actor_reads(self):
        now=[0];reads=[]
        def guard():now[0]=4
        with self.assertRaises(RuntimeError):caller.settle_initial(guard,lambda:reads.append(1),7,lambda:now[0],lambda _:None)
        self.assertEqual([],reads)


class Deployment(unittest.TestCase):
    def spec(self,root):
        db=root/'own.sqlite'
        with sqlite3.connect(db) as c:
            c.executescript('CREATE TABLE accounts(id,parent_key_hex,selected_character_id);CREATE TABLE characters(id,account_id,runtime_key_hex);')
            c.execute('INSERT INTO accounts VALUES(?,?,?)',('generated-destination','400000000abad13f','own'))
            c.execute('INSERT INTO characters VALUES(?,?,?)',('own','generated-destination','2000000011f35ec8'))
        binding=root/'bindings.json';binding.write_text(json.dumps({'172.30.185.20':'generated-destination'}))
        binary=root/'server';binary.write_bytes(b'private exact frozen bytes')
        devices=['/dev/nvidia'+x for x in ('0','ctl','-uvm','-uvm-tools','-modeset')]
        client=dict(Id='owned-client',Image='image',State=dict(Running=False,Pid=0,OOMKilled=False),
                    HostConfig=dict(CapAdd=['CAP_SYS_PTRACE'],Devices=[dict(PathOnHost=x) for x in devices],DeviceRequests=[dict(Count=-1,Capabilities=[['gpu']])]),
                    NetworkSettings=dict(Networks=dict(owned=dict(IPAddress='172.30.185.20'))),Mounts=[])
        server=dict(Id='owned-server',Image='image',State=copy.deepcopy(client['State']),HostConfig=dict(CapAdd=['CAP_NET_ADMIN']),Mounts=[],Config=dict(Cmd=['/run/start-owned.sh']))
        paths=[]
        for name,value in (('client',client),('server',server)):
            path=root/(name+'.json');path.write_text(json.dumps([value]));paths.append(str(path))
        pins={name:dict(path=str(binary),sha256=preflight.digest(binary)) for name in
              ('server_binary','rpcs3_binary','boot_elf','config','server_script','client_script','reader','pid_binding')}
        return dict(client_inspect=paths[0],server_inspect=paths[1],client_cid='owned-client',server_cid='owned-server',
                    client_image='image',server_image='image',nvidia_devices=devices,client_ip='172.30.185.20',
                    bindings=str(binding),db=str(db),files=pins,
                    client_mounts={},server_mounts={},server_cmd=['/run/start-owned.sh'])

    def test_actual_cli_temp_filesystem_and_exclusive_output(self):
        with tempfile.TemporaryDirectory() as tmp:
            root=Path(tmp);spec=self.spec(root);path=root/'spec.json';path.write_text(json.dumps(spec));out=root/'result.json'
            argv=[sys.executable,str(Path(preflight.__file__)),'--spec',str(path),'--output',str(out)]
            p=subprocess.run(argv,capture_output=True);self.assertEqual(0,p.returncode,p.stderr)
            self.assertEqual('stopped_deployment_preflight_pass',json.loads(out.read_text())['status'])
            before=out.read_bytes();self.assertNotEqual(0,subprocess.run(argv,capture_output=True).returncode);self.assertEqual(before,out.read_bytes())

    def test_foreign_account_wrong_mount_running_gpu_and_changed_binary(self):
        for failure in ('binding','running','gpu','mount','binary'):
            with self.subTest(failure=failure),tempfile.TemporaryDirectory() as tmp:
                root=Path(tmp);spec=self.spec(root)
                if failure=='binding':Path(spec['bindings']).write_text('{"172.30.234.20":"generated-destination"}')
                elif failure=='mount':spec['client_mounts']['/run/elf']=dict(source=str(root/'missing'),rw=False)
                elif failure=='binary':Path(spec['files']['server_binary']['path']).write_bytes(b'changed')
                else:
                    p=Path(spec['client_inspect']);item=json.loads(p.read_text())[0]
                    if failure=='running':item['State'].update(Running=True,Pid=7)
                    else:item['HostConfig']['DeviceRequests']=[]
                    p.write_text(json.dumps([item]))
                with self.assertRaises(ValueError):preflight.check(spec)

    def test_explicit_stopped_ipam_assignment_then_actual_foreign_refuses(self):
        with tempfile.TemporaryDirectory() as tmp:
            root=Path(tmp);spec=self.spec(root);path=Path(spec['client_inspect']);item=json.loads(path.read_text())[0]
            network=item['NetworkSettings']['Networks']['owned']
            network.update(IPAddress='',IPAMConfig=dict(IPv4Address='172.30.185.20'))
            path.write_text(json.dumps([item]));self.assertEqual('stopped_deployment_preflight_pass',preflight.check(spec)['status'])
            network['IPAddress']='172.30.201.20';path.write_text(json.dumps([item]))
            with self.assertRaises(ValueError):preflight.check(spec)


if __name__=='__main__':unittest.main()
