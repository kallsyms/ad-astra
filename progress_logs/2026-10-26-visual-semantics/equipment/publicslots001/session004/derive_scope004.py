#!/usr/bin/env python3
"""Fix PublicSlots scope to the observed subjectTower/observerOrbit context."""
from pathlib import Path
import hashlib
import json
import subprocess

BASE = Path(__file__).resolve().parent.parent
OUT = Path(__file__).resolve().parent
fixture = (BASE / 'private_fixture.go.tmpl').read_text().replace('publicslots001', 'publicslots004')
fixture = fixture.replace('request.ObserverActivity == "" ||', 'request.ObserverActivity != "" ||')
fixture = fixture.replace('source public capacity is not8', 'source public capacity is not5')
(OUT / 'private_fixture.go.tmpl').write_text(fixture)
previous = (BASE / 'session003/private_scope.go.tmpl').read_text()
helper = previous[:previous.index('// The subject has left')]
helper = helper.replace('SubjectSelection', 'ObserverSelection').replace('SubjectActivityState', 'ObserverActivityState').replace('SubjectPrepared', 'ObserverPrepared').replace('SubjectAdmission', 'ObserverAdmission').replace('SubjectParticipationBody', 'ObserverParticipationBody')
start = previous.index('func remotePublicSlotsSubjectSnapshot(')
stop = previous.index('\nfunc remotePublicSlotsCaptureScope(', start)
orbit = previous[start:stop].replace('remotePublicSlotsSubjectSnapshot', 'remotePublicSlotsObserverSnapshot')
orbit = orbit.replace('0x4000000007bad13f', '0x4000000107bad13f').replace('0x200000000ef35ec8', '0x200000010ef35ec8')
orbit = orbit.replace('"4000000007bad13f"', '"4000000107bad13f"').replace('"200000000ef35ec8"', '"200000010ef35ec8"')
orbit = orbit.replace('"local-account"', '"presentation-shared"').replace('172.30.252.20', '172.30.252.21').replace('subject', 'observer')
old = '''if state.Generation == 0 || !state.ParticipationInitialized || (state.Selection != towerActivity && state.Selection != (DirectorSelection{}))'''
new = '''if !state.ParticipationInitialized || state.Selection != (DirectorSelection{}) || state.Prepared || state.AdmissionToken != 0 || state.AdmissionConnection != 0'''
assert old in orbit
orbit = orbit.replace(old, new)
comment = orbit.index('\t// The leave path') if '\t// The leave path' in orbit else -1
orbit = orbit.replace('// The leave path may retain the Tower selection until an empty C2a arrives.\n\t// Both source-qualified forms must remain byte-for-byte fixed after capture.', '// Fresh Orbit has no selected activity/admission. Pin its actual state.')
rest = '''
func remotePublicSlotsCaptureScope(registry *Registry, main *Session, parameters remotePublicSlotsRequest) (*remotePublicSlotsScope, error) {
 if main.registryAccountID() != "local-account" || connectionHost(main.remote) != "172.30.252.20" || parameters.SubjectActivity == "" || parameters.ObserverActivity != "" || parameters.AccountKey != "4000000007bad13f" || parameters.CharacterKey != "200000000ef35ec8" { return nil,fmt.Errorf("exact Tower subject and Orbit observer required") }
 subject,err := remotePublicSlotsSession(registry,"activity",parameters.SubjectActivity)
 if err != nil { return nil,err }
 observerMain,err := remotePublicSlotsSession(registry,"main",parameters.ObserverMain)
 if err != nil { return nil,err }
 scope := &remotePublicSlotsScope{}
 scope.Subject,err = remotePublicSlotsPeerSnapshot(main,subject,0x4000000007bad13f,0x200000000ef35ec8)
 if err != nil { return nil,err }
 var state activityResourceState
 scope.Observer,state,err = remotePublicSlotsObserverSnapshot(observerMain)
 if err != nil { return nil,err }
 scope.ObserverSelection,scope.ObserverActivityState = state.Selection,state.Activity
 scope.ObserverPrepared = state.Prepared
 scope.ObserverAdmissionToken,scope.ObserverAdmissionConnection = state.AdmissionToken,state.AdmissionConnection
 scope.ObserverParticipationBody = state.ParticipationBody
 scope.Room = subject.towerRoom()
 if scope.Room == nil { return nil,fmt.Errorf("subject Tower absent") }
 scope.Room.mu.Lock()
 scope.Host,scope.World = scope.Room.host,scope.Room.world
 var exists bool
 scope.Subject.Slot,exists = scope.Room.streams[subject]
 scope.Room.mu.Unlock()
 if !exists { return nil,fmt.Errorf("subject player slot absent") }
 return scope,scope.validate()
}

func (scope *remotePublicSlotsScope) validate() error {
 observer,state,err := remotePublicSlotsObserverSnapshot(scope.Observer.Main)
 if err != nil { return err }
 if observer.Generation != scope.Observer.Generation || state.Selection != scope.ObserverSelection || state.Activity != scope.ObserverActivityState || state.Prepared != scope.ObserverPrepared || state.AdmissionToken != scope.ObserverAdmissionToken || state.AdmissionConnection != scope.ObserverAdmissionConnection || !bytes.Equal(state.ParticipationBody,scope.ObserverParticipationBody) { return fmt.Errorf("observer Orbit state changed") }
 expected := scope.Subject
 current,err := remotePublicSlotsPeerSnapshot(expected.Main,expected.Activity,expected.Account,expected.Character)
 if err != nil { return err }
 if current.Core != expected.Core || current.Generation != expected.Generation || current.Current != expected.Current || current.Epoch != expected.Epoch || current.SensorEpoch != expected.SensorEpoch || current.JoinIdentity != expected.JoinIdentity || current.JoinToken != expected.JoinToken || expected.Activity.towerRoom() != scope.Room { return fmt.Errorf("subject Tower lifetime changed") }
 a := scope.Room
 a.mu.Lock()
 defer a.mu.Unlock()
 if a.retired || !a.bootstrapReady || a.host != scope.Host || a.world != scope.World || a.host != expected.Main || a.world != expected.Activity || len(a.streams) != 1 || len(a.members) != 1 || a.members[scope.Observer.Main] { return fmt.Errorf("singleton subject Tower changed") }
 slot,exists := a.streams[expected.Activity]
 if !exists || slot != expected.Slot || !a.members[expected.Main] || a.state.Counters[0] == nil || *a.state.Counters[0] != 1<<slot { return fmt.Errorf("subject membership changed") }
 identity := a.state.Slots[slot].Identity
 if len(identity) != 40 || binary.BigEndian.Uint64(identity[24:32]) != expected.Character { return fmt.Errorf("subject slot identity changed") }
 sense := a.playerSense[slot]
 if sense == nil || !sense.State.Core.Ready() || !sense.State.Core.Started() { return fmt.Errorf("subject player not Ready/Started") }
 return nil
}

func (scope *remotePublicSlotsScope) describe() map[string]any {
 return map[string]any{"subject_main":scope.Subject.Main.id,"subject_activity":scope.Subject.Activity.id,"observer_main":scope.Observer.Main.id,"observer_activity":"","observer_generation":scope.Observer.Generation,"observer_selection":scope.ObserverSelection,"observer_activity_state":scope.ObserverActivityState,"subject_slot":scope.Subject.Slot,"subject_generation":scope.Subject.Generation,"subject_current":scope.Subject.Current,"subject_epoch":scope.Subject.Epoch,"subject_sensor_epoch":scope.Subject.SensorEpoch,"host":scope.Host.id,"world":scope.World.id,"context":"singleton Tower subject; fresh Orbit observer; independently qualified defaultPublic native selector"}
}
'''
(OUT / 'private_scope.go.tmpl').write_text(helper + '// The target remains in Tower; the recipient stays in its independent Orbit.\n' + orbit + rest)
test = (BASE / 'private_fixture_test.go.tmpl').read_text().replace('publicslots001', 'publicslots004')
test = test.replace('a.host, a.world = mains[0], activities[0]', '''a.host, a.world = mains[0], activities[0]
 delete(a.members,mains[1]); delete(a.streams,activities[1]); delete(a.admissions,activities[1])
 mask = 1
 a.playerSense[1] = nil
 mains[1].sharedTower,mains[1].sharedTowerMain = nil,nil
 mains[1].resourceActivity = activityResourceState{ParticipationInitialized:true}
 activities[1].closed.Store(true)
 delete(r.sessions,activities[1].id)''')
test = test.replace('ObserverActivity: activities[1].id', 'ObserverActivity: ""')
test = test.replace('[]remotePublicSlotsPeer{scope.Subject, scope.Observer}', '[]remotePublicSlotsPeer{scope.Subject}')
test += '''
func TestRemotePublicSlotsOrbitRecipientGuards(t *testing.T) {
 _,scope,_ := remotePublicSlotsTestFixture(t)
 main := scope.Observer.Main
 main.resourceActivity.Generation++
 if scope.validate() == nil { t.Fatal("changed Orbit recipient generation accepted") }
 main.resourceActivity.Generation--
 main.sharedTower = scope.Room
 if scope.validate() == nil { t.Fatal("recipient entered Tower but guard accepted") }
 main.sharedTower = nil
 main.resourceActivity.Prepared = true
 if scope.validate() == nil { t.Fatal("prepared recipient admission accepted") }
 main.resourceActivity.Prepared = false
 if err := scope.validate(); err != nil { t.Fatal(err) }
}
'''
(OUT / 'private_fixture_test.go.tmpl').write_text(test)
files = ['private_fixture.go.tmpl', 'private_scope.go.tmpl', 'private_fixture_test.go.tmpl']
subprocess.run(['gofmt', '-w', *[str(OUT / n) for n in files]], check=True)
record = {'source_scope': 'Exact subject Tower Current24/C03 singleton; exact observer initialized independent Orbit main with no selected activity, admission or live activity socket. Native domain1 mode0/defaultPublic and incoming1 independently guarded before publication.', 'unchanged': 'Same frozen typed PublicSlots5/0 final Join projector and whole-writer/source/predecessor protections; no generic selector, production behavior or admission change.', 'files': {n: hashlib.sha256((OUT / n).read_bytes()).hexdigest() for n in files}}
(OUT / 'scope-derivation004.json').write_text(json.dumps(record, indent=2) + '\n')
print(json.dumps(record))
