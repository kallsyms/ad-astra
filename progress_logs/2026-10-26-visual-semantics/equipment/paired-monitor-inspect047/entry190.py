"""Cleared186 sequence with a15s initial remote-allocation loading window."""
from concurrent.futures import ThreadPoolExecutor
import json
import time
import entry186 as base


def accept_loading(who, sample, anchors, qualified):
    anchor = dict(process=sample['process'],world=sample['world'],current=sample['current'],
        own={k:sample['own'][k] for k in ('index','row','character','guardian','bit44','source_word4c')},
        other={k:sample['other'][k] for k in ('index','row','character','bit44','source_word4c')})
    if who in anchors:
        base.require(anchor==anchors[who],'loading own/selected source identity drifted')
    anchors[who] = anchor
    if who in qualified:
        base.require(sample['ready'] and sample['other']['guardian']==qualified[who],
                     'qualified remote owner drifted during loading')
    if sample['ready']:
        qualified[who] = sample['other']['guardian']


class Window(base.Window):
    def await_world(self):
        instance = super().await_world()
        until = time.monotonic()+15
        anchors = {}
        qualified = {}
        while True:
            def read(who):
                row = base.CLIENTS[who]
                label = 'loading-players-'+str(self.sequence)+'-'+who
                path = self.guest+'/'+label+'.json'
                result = self.command(who,label,['python3','/run/helpers/loading_guard190.py',
                    '--pid',str(row['pid']),'--start',str(row['start']),
                    '--character',hex(row['character']),'--other-character',hex(row['other']),
                    '--output',path])
                return who,json.loads(result.stdout)
            with ThreadPoolExecutor(2) as pool:
                samples = dict(pool.map(read,base.CLIENTS))
            for who,sample in samples.items():
                accept_loading(who,sample,anchors,qualified)
            if all(sample['ready'] for sample in samples.values()):
                return instance
            base.require(time.monotonic()<until,'initial remote allocation did not settle within15s')
            time.sleep(.3)


base.Window = Window
if __name__ == '__main__':
    base.main()
