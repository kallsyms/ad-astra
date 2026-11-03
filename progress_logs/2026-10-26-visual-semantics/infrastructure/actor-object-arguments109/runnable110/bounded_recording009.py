"""One continuous owned recorder, started only at the prepared phase boundary."""
import json
from pathlib import Path
import subprocess
import time


START_SCRIPT = r'''
import json,os,pathlib,sys,time
output=pathlib.Path(sys.argv[1]);metadata=pathlib.Path(sys.argv[2])
assert not output.exists() and not metadata.exists()
fields=pathlib.Path('/proc/self/stat').read_text().rsplit(')',1)[1].split()
metadata.write_text(json.dumps(dict(pid=os.getpid(),start_ticks=int(fields[19]),
    output=str(output),started_unix=time.time()))+'\n')
os.execvp('ffmpeg',['ffmpeg','-hide_banner','-nostdin','-y','-thread_queue_size','1024',
    '-f','x11grab','-framerate','30','-video_size','1280x720','-i',':99.0',
    '-t','110','-c:v','libx264','-preset','veryfast','-crf','20','-pix_fmt','yuv420p',
    '-an','-stats_period','0.1','-progress','pipe:1',str(output)])
'''

STOP_SCRIPT = r'''
import json,os,pathlib,signal,sys,time
metadata=pathlib.Path(sys.argv[1]);output=sys.argv[2]
if metadata.exists():
    record=json.loads(metadata.read_text());assert record['output']==output
    process=pathlib.Path('/proc')/str(record['pid'])
    if process.exists():
        fields=(process/'stat').read_text().rsplit(')',1)[1].split()
        if fields[0]!='Z':
            arguments=(process/'cmdline').read_bytes().split(bytes([0]))
            assert int(fields[19])==record['start_ticks'] and output.encode() in arguments
            assert pathlib.Path(arguments[0].decode()).name=='ffmpeg'
            os.kill(record['pid'],signal.SIGINT)
            for _ in range(100):
                if not process.exists() or (process/'stat').read_text().rsplit(')',1)[1].split()[0]=='Z':break
                time.sleep(.05)
            else:raise RuntimeError('owned recorder did not stop')
'''


class BoundedRecording:
    def __init__(self, guest_command, output, guest_directory):
        self.guest_command = list(guest_command)
        self.output = Path(output)
        self.guest_output = str(guest_directory) + '/continuous.mkv'
        self.guest_metadata = str(guest_directory) + '/recorder-process.json'
        self.progress = self.output / 'recorder-progress.log'
        self.process = None
        self.files = []
        self.first_frame = None

    def start(self):
        self.files = [(self.progress).open('xb'),
                      (self.output / 'recorder.stderr').open('xb')]
        self.process = subprocess.Popen(
            self.guest_command + ['python3', '-c', START_SCRIPT,
                                  self.guest_output, self.guest_metadata],
            stdout=self.files[0], stderr=self.files[1])
        end = time.monotonic() + 5
        while time.monotonic() < end:
            self.check()
            frames = [int(line.split('=', 1)[1]) for line in self.progress.read_text().splitlines()
                      if line.startswith('frame=') and line.split('=', 1)[1].strip().isdigit()]
            if frames and max(frames) > 0:
                self.first_frame = dict(observed_unix=time.time(), frame=max(frames))
                return
            time.sleep(.025)
        raise RuntimeError('continuous recorder produced no first frame before capture')

    def check(self):
        if self.process is None or self.process.poll() is not None:
            raise RuntimeError('continuous recorder stopped before the phase window ended')

    def finish(self):
        if self.process is None:
            return
        try:
            subprocess.run(self.guest_command + ['python3', '-c', STOP_SCRIPT,
                                                 self.guest_metadata, self.guest_output],
                           check=True, capture_output=True, timeout=8)
            self.process.wait(timeout=3)
        finally:
            for stream in self.files:
                stream.close()
