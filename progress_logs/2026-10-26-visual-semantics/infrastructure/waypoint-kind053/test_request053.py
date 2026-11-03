"""Caller refusal controls using retained009 authority and modeled receipts."""
import copy
import importlib.util
import json
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

HERE=Path(__file__).parent
spec=importlib.util.spec_from_file_location('request053',HERE/'request053.py')
caller=importlib.util.module_from_spec(spec)
spec.loader.exec_module(caller)


class Requests(unittest.TestCase):
    def scenario(self,kind,corruption=None,missing_publish=False):
        baseline=json.loads((HERE/'retained-baseline009.json').read_text())
        context=dict(catalog='restoration',current=dict(Index=56),epoch=0,character_key='2000000011f35ec8',
                     session_id='activity-owned',generation=1,occurrence=1)
        with tempfile.TemporaryDirectory() as temporary:
            root=Path(temporary);out=root/'evidence';(root/'probe/requests-v4').mkdir(parents=True);(out/'probe').mkdir(parents=True);(out/'client').mkdir()
            (root/'input').mkdir();(root/'input/binary053.json').write_text(json.dumps({'sha256':'binary'}))
            def receipt(label,result):
                (root/'probe/requests-v4'/(label+'.receipt.json')).write_text(json.dumps(
                    dict(binary_sha256='binary',source_digest=caller.SOURCE,result=result)))
            receipt('inspect',context)
            receipt('capture'+str(kind),dict(context,baseline=baseline))
            native=dict(mode='read-only',before=dict(waypoint_kind=9),
                        after=dict(waypoint_kind=9,current_ordinal=56),finished_unix=999)
            for action in ('publish','restore'):
                sample=copy.deepcopy(native)
                if missing_publish and action=='restore':
                    sample['before']['waypoint_kind']=kind
                    sample['after']['waypoint_kind']=kind
                (out/'client'/('before-'+action+str(kind)+'.json')).write_text(json.dumps(sample))
            replace=caller.os.replace
            def terminal(source,destination):
                replace(source,destination)
                request=json.loads(destination.read_text());action=request['action']
                before=copy.deepcopy(baseline);desired=copy.deepcopy(baseline)
                if action=='publish': desired['Waypoints'][0]['Kind']=kind
                else: before['Waypoints'][0]['Kind']=kind
                result=dict(context,before=before,captured_baseline=baseline,requested=desired,committed=copy.deepcopy(desired))
                if corruption=='sibling': result['committed']['Waypoints'][0]['Target']['Index']+=1
                echoed=dict(case_id='',action='',scope='',domain='',expected_session_id='',catalog='',registry=0,
                            family=0,sensor_name='',baseline_id='',field='',value=None,setup_state=None,
                            parameters=None,deadline_unix_milli=0)
                echoed.update(request)
                row=dict(status='written',request=echoed,request_sha256=caller.hashlib.sha256(destination.read_bytes()).hexdigest(),
                         binary_sha256='binary',source_digest=caller.SOURCE,result=result)
                if corruption=='source': row['source_digest']='foreign'
                if corruption=='echo': row['request']['parameters']=[]
                (out/'probe/receipt.json').write_text(json.dumps(row)+'\n')
            with patch.object(caller,'ROOT',root),patch.object(caller,'OUT',out),patch.object(caller.time,'time',return_value=1000),patch.object(caller.os,'replace',side_effect=terminal):
                if missing_publish:
                    with self.assertRaises(FileNotFoundError): caller.send('restore'+str(kind))
                    self.assertFalse((root/'server/probe-request053.json').exists())
                    return
                if corruption:
                    with self.assertRaises(RuntimeError): caller.send('publish'+str(kind))
                    with self.assertRaises(FileExistsError): caller.send('publish'+str(kind))
                    return
                caller.send('publish'+str(kind))
                with self.assertRaises(FileExistsError): caller.send('publish'+str(kind))
                native['before']['waypoint_kind']=kind;native['after']['waypoint_kind']=kind
                (out/'client'/('before-restore'+str(kind)+'.json')).write_text(json.dumps(native))
                caller.send('restore'+str(kind))

    def test_kind1_and8_full_restore(self):
        for kind in (1,8):
            with self.subTest(kind=kind): self.scenario(kind)

    def test_corruption_refuses_and_cannot_retry(self):
        for corruption in ('source','echo','sibling'):
            with self.subTest(corruption=corruption): self.scenario(1,corruption)

    def test_no_restore_after_unknown_publication(self):
        self.scenario(8,missing_publish=True)


if __name__=='__main__':
    unittest.main()
