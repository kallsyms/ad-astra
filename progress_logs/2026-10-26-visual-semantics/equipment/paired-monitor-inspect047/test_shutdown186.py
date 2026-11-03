"""CPU process-contract controls; no Docker, PINE, profile, or input access."""
import json
import subprocess
import unittest
from bounded_shutdown186 import close_owned


class Commands:
    def __init__(self):
        self.now=0.0
        self.commands=[]
        self.running=True
        self.foreign=False
        self.timeout_stop=False

    def __call__(self,command,**options):
        self.commands.append(command)
        self.now+=.01
        assert options['timeout']<=4
        if command[:2]==['docker','inspect']:
            body=[dict(Id=key,State=dict(Pid=10 if self.running else 0,Running=self.running))
                  for key in command[2:]]
            if self.foreign:body[0]['Id']='f'*64
            return subprocess.CompletedProcess(command,0,json.dumps(body),'')
        if command[:2]==['docker','stop']:
            self.running=False
        if command[-1:] == ['stop'] and self.timeout_stop:
            raise subprocess.TimeoutExpired(command,options['timeout'])
        output=json.dumps(dict(processes=[],tracked_pid=None)) if command[-1:] == ['status'] else ''
        return subprocess.CompletedProcess(command,0,output,'')


class ShutdownTests(unittest.TestCase):
    def runtime(self):
        return dict(clients=dict(leader=dict(cid='a'*64),follower=dict(cid='b'*64)),
                    server=dict(cid='c'*64))

    def test_both_standard_stops_and_actual_closed_state_within_deadline(self):
        commands=Commands()
        result=close_owned(self.runtime(),0,commands,lambda:commands.now)
        self.assertTrue(result['closed_within30s'])
        self.assertTrue(all(x['standard_native_status_pass'] for x in result['native']))
        self.assertEqual(sum(c[:2]==['docker','stop'] for c in commands.commands),3)
        self.assertEqual(sum(c[-1:]==['stop'] for c in commands.commands),2)

    def test_foreign_full_cid_prevents_every_input_and_stop(self):
        commands=Commands();commands.foreign=True
        with self.assertRaises(RuntimeError):
            close_owned(self.runtime(),0,commands,lambda:commands.now)
        self.assertEqual(len(commands.commands),1)
        self.assertEqual(commands.commands[0][:2],['docker','inspect'])

    def test_standard_stop_timeout_still_closes_only_frozen_containers(self):
        commands=Commands();commands.timeout_stop=True
        result=close_owned(self.runtime(),0,commands,lambda:commands.now)
        self.assertTrue(result['closed_within30s'])
        self.assertEqual(sum(x['exit_code']==124 for x in result['commands']),2)
        stopped={c[-1] for c in commands.commands if c[:2]==['docker','stop']}
        self.assertEqual(stopped,{'a'*64,'b'*64,'c'*64})

    def test_late_caller_cannot_claim_timely_cleanup(self):
        commands=Commands();commands.now=31
        result=close_owned(self.runtime(),0,commands,lambda:commands.now)
        self.assertTrue(result['closed'])
        self.assertFalse(result['closed_within30s'])


if __name__=='__main__':unittest.main()
