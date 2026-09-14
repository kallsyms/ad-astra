import importlib.util
from pathlib import Path
import struct
import unittest

spec=importlib.util.spec_from_file_location('rpcn_link_ticket',Path(__file__).resolve().parents[1]/'rpcn_link_ticket.py')
m=importlib.util.module_from_spec(spec)
spec.loader.exec_module(m)

class Socket:
    def __init__(self,wire):self.wire=wire;self.sent=[]
    def recv(self,n):out=self.wire[:min(n,3)];self.wire=self.wire[len(out):];return out
    def sendall(self,data):self.sent.append(data)

def packet(kind,cmd,rid,data):return m.HEADER.pack(kind,cmd,15+len(data),rid)+data

class TicketTests(unittest.TestCase):
    def test_login_and_fragmented_ticket(self):
        ticket=b'fake-NP-ticket'
        sock=Socket(packet(3,0,0,struct.pack('<I',32))+packet(1,0,1,b'\0')+packet(2,7,0,b'notification')+packet(1,28,2,b'\0'+struct.pack('<I',len(ticket))+ticket))
        self.assertEqual(m.get_ticket(sock,{'NPID':'Alice','Password':'test-hash','Token':'test-token'},'UP0002-BLUS31181_00'),ticket)
        self.assertEqual(sock.sent[0][15:],b'Alice\0test-hash\0test-token\0')
        self.assertEqual(sock.sent[1][15:],b'UP0002-BLUS31181_00\0'+struct.pack('<I',0))
    def test_reject_unknown_version_before_credentials(self):
        sock=Socket(packet(3,0,0,struct.pack('<I',999)))
        with self.assertRaises(ValueError):m.get_ticket(sock,{'NPID':'Alice','Password':'secret'},'game')
        self.assertEqual(sock.sent,[])
    def test_reject_bad_size(self):
        with self.assertRaises(ValueError):m.receive(Socket(m.HEADER.pack(1,0,14,0)))

if __name__=='__main__':unittest.main()
