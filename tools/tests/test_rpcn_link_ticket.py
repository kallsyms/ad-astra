import importlib.util
from pathlib import Path
import struct
import ssl
import unittest

spec=importlib.util.spec_from_file_location('rpcn_link_ticket',Path(__file__).resolve().parents[2]/'v2/internal/accountservice/downloads/rpcn_link_ticket.py')
m=importlib.util.module_from_spec(spec)
spec.loader.exec_module(m)

class Socket:
    def __init__(self,wire):self.wire=wire;self.sent=[]
    def recv(self,n):out=self.wire[:min(n,3)];self.wire=self.wire[len(out):];return out
    def sendall(self,data):self.sent.append(data)
    def getpeercert(self, binary_form=False):return b'untrusted certificate'

def packet(kind,cmd,rid,data):return m.HEADER.pack(kind,cmd,15+len(data),rid)+data

class TicketTests(unittest.TestCase):
    def test_tls_pin_rejected_before_credentials(self):
        sock=Socket(b'')
        with self.assertRaisesRegex(ValueError, 'no credentials sent'):
            m.get_ticket(sock,{'NPID':'Alice','Password':'secret'},'game',m.PUBLIC_RPCN_TLS_SHA256)
        self.assertEqual(sock.sent,[])

    def test_public_pin_only_applies_to_official_endpoint(self):
        ctx,pin=m.tls_settings('np.rpcs3.net',31313)
        self.assertEqual(pin,m.PUBLIC_RPCN_TLS_SHA256)
        self.assertEqual(ctx.verify_mode,ssl.CERT_NONE)
        for host,port in [('custom.example',31313),('np.rpcs3.net',1234)]:
            ctx,pin=m.tls_settings(host,port)
            self.assertIsNone(pin)
            self.assertEqual(ctx.verify_mode,ssl.CERT_REQUIRED)
            self.assertTrue(ctx.check_hostname)

    def test_login_and_fragmented_ticket(self):
        ticket=b'fake-NP-ticket'
        sock=Socket(packet(3,0,0,struct.pack('<I',32))+packet(1,0,1,b'\0')+packet(2,7,0,b'notification')+packet(1,28,2,b'\0'+struct.pack('<I',len(ticket))+ticket))
        self.assertEqual(m.get_ticket(sock,{'NPID':'Alice','Password':'test-hash','Token':'test-token'},'UP0002-BLUS31181_00'),ticket)
        self.assertEqual(sock.sent[0][15:],b'Alice\0test-hash\0test-token\0')
        self.assertEqual(sock.sent[1][15:],b'UP0002-BLUS31181_00\0'+struct.pack('<I',0))
    def test_linking_challenge_is_in_signed_cookie(self):
        ticket = b'challenge-ticket'
        sock = Socket(packet(3, 0, 0, struct.pack('<I', 32)) +
                      packet(1, 0, 1, b'\0') +
                      packet(1, 28, 2, b'\0' + struct.pack('<I', len(ticket)) + ticket))
        self.assertEqual(m.get_ticket(sock, {'NPID': 'Alice', 'Password': 'test'},
                                     'game', challenge='browser-session'), ticket)
        cookie = b'ad-astra:link:browser-session'
        self.assertEqual(sock.sent[1][15:], b'game\0' + struct.pack('<I', len(cookie)) + cookie)

    def test_reject_unknown_version_before_credentials(self):
        sock=Socket(packet(3,0,0,struct.pack('<I',999)))
        with self.assertRaises(ValueError):m.get_ticket(sock,{'NPID':'Alice','Password':'secret'},'game')
        self.assertEqual(sock.sent,[])
    def test_reject_bad_size(self):
        with self.assertRaises(ValueError):m.receive(Socket(m.HEADER.pack(1,0,14,0)))

if __name__=='__main__':unittest.main()
