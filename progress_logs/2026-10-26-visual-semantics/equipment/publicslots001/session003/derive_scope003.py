from pathlib import Path
import hashlib,json,subprocess
base=Path(__file__).resolve().parent.parent;out=base/'session003'
fixture=(base/'private_fixture.go.tmpl').read_text().replace('publicslots001','publicslots003')
fixture=fixture.replace('request.SubjectActivity == "" ||', 'request.SubjectActivity != "" ||').replace('source public capacity is not8', 'source public capacity is not5')
(out/'private_fixture.go.tmpl').write_text(fixture)
scope=(base/'private_scope.go.tmpl').read_text()
start=scope.index('func remotePublicSlotsCaptureScope(')
helper=scope[:start]
helper=helper.replace('"context"','"bytes"\n\t"context"').replace('"fmt"','"fmt"\n\n\t"github.com/kallsyms/ad-astra/internal/bapwire"')
helper=helper.replace('Subject, Observer remotePublicSlotsPeer','Subject, Observer remotePublicSlotsPeer\n\tSubjectSelection DirectorSelection\n\tSubjectActivityState bapwire.ActivitySelection\n\tSubjectPrepared bool\n\tSubjectAdmissionToken, SubjectAdmissionConnection uint64\n\tSubjectParticipationBody []byte')
rest='''// The subject has left through ordinary native input. Pin its surviving main
// and exact post-leave state; keep the observer's promoted Current24 world.
func remotePublicSlotsSubjectSnapshot(main *Session) (remotePublicSlotsPeer, activityResourceState, error) {
 peer := remotePublicSlotsPeer{Main: main, Account: 0x4000000007bad13f, Character: 0x200000000ef35ec8}
 if main == nil || main.closed.Load() || main.role != "main" || main.registryAccountID() != "local-account" || connectionHost(main.remote) != "172.30.252.20" {
  return peer, activityResourceState{}, fmt.Errorf("exact live subject main required")
 }
 registry := main.server.Registry
 registry.towerMu.Lock()
 detached := main.sharedTower == nil && main.sharedTowerMain == nil
 registry.towerMu.Unlock()
 if !detached { return peer, activityResourceState{}, fmt.Errorf("subject has not left Tower") }
 for _, activity := range registry.sessionsForRole("activity") {
  if activity.associatedMain() == main { return peer, activityResourceState{}, fmt.Errorf("subject activity connection remains live") }
 }
 a,c,err := main.accountProjectionState(context.Background())
 if err != nil || a.ParentKeyHex != "4000000007bad13f" || c.RuntimeKeyHex != "200000000ef35ec8" { return peer, activityResourceState{}, fmt.Errorf("subject selected identity changed") }
 main.mu.Lock()
 state := main.resourceActivity
 state.ParticipationBody = append([]byte(nil), state.ParticipationBody...)
 main.mu.Unlock()
 // The leave path may retain the Tower selection until an empty C2a arrives.
 // Both source-qualified forms must remain byte-for-byte fixed after capture.
 if state.Generation == 0 || !state.ParticipationInitialized || (state.Selection != towerActivity && state.Selection != (DirectorSelection{})) { return peer, state, fmt.Errorf("subject post-leave main state unavailable") }
 peer.Generation = state.Generation
 return peer,state,nil
}

func remotePublicSlotsCaptureScope(registry *Registry, main *Session, parameters remotePublicSlotsRequest) (*remotePublicSlotsScope, error) {
 if parameters.SubjectActivity != "" || parameters.AccountKey != "4000000007bad13f" || parameters.CharacterKey != "200000000ef35ec8" { return nil,fmt.Errorf("exact departed subject identity required") }
 observerMain,err := remotePublicSlotsSession(registry,"main",parameters.ObserverMain)
 if err != nil { return nil,err }
 observer,err := remotePublicSlotsSession(registry,"activity",parameters.ObserverActivity)
 if err != nil { return nil,err }
 if observerMain.registryAccountID() != "presentation-shared" || connectionHost(observerMain.remote) != "172.30.252.21" { return nil,fmt.Errorf("exact row5 observer required") }
 scope := &remotePublicSlotsScope{}
 var state activityResourceState
 scope.Subject,state,err = remotePublicSlotsSubjectSnapshot(main)
 if err != nil { return nil,err }
 scope.SubjectSelection,scope.SubjectActivityState = state.Selection,state.Activity
 scope.SubjectPrepared = state.Prepared
 scope.SubjectAdmissionToken,scope.SubjectAdmissionConnection = state.AdmissionToken,state.AdmissionConnection
 scope.SubjectParticipationBody = state.ParticipationBody
 scope.Observer,err = remotePublicSlotsPeerSnapshot(observerMain,observer,0x4000000107bad13f,0x200000010ef35ec8)
 if err != nil { return nil,err }
 scope.Room = observer.towerRoom()
 if scope.Room == nil { return nil,fmt.Errorf("observer Tower absent") }
 scope.Room.mu.Lock()
 scope.Host,scope.World = scope.Room.host,scope.Room.world
 var exists bool
 scope.Observer.Slot,exists = scope.Room.streams[observer]
 scope.Room.mu.Unlock()
 if !exists { return nil,fmt.Errorf("observer player slot absent") }
 return scope,scope.validate()
}

func (scope *remotePublicSlotsScope) validate() error {
 subject,state,err := remotePublicSlotsSubjectSnapshot(scope.Subject.Main)
 if err != nil { return err }
 if subject.Generation != scope.Subject.Generation || state.Selection != scope.SubjectSelection || state.Activity != scope.SubjectActivityState || state.Prepared != scope.SubjectPrepared || state.AdmissionToken != scope.SubjectAdmissionToken || state.AdmissionConnection != scope.SubjectAdmissionConnection || !bytes.Equal(state.ParticipationBody,scope.SubjectParticipationBody) { return fmt.Errorf("subject post-leave state changed") }
 expected := scope.Observer
 current,err := remotePublicSlotsPeerSnapshot(expected.Main,expected.Activity,expected.Account,expected.Character)
 if err != nil { return err }
 if current.Core != expected.Core || current.Generation != expected.Generation || current.Current != expected.Current || current.Epoch != expected.Epoch || current.SensorEpoch != expected.SensorEpoch || current.JoinIdentity != expected.JoinIdentity || current.JoinToken != expected.JoinToken || expected.Activity.towerRoom() != scope.Room { return fmt.Errorf("observer Tower lifetime changed") }
 a := scope.Room
 a.mu.Lock()
 defer a.mu.Unlock()
 if a.retired || !a.promoted || !a.managed || !a.bootstrapReady || a.host != scope.Host || a.world != scope.World || a.host != expected.Main || a.world != expected.Activity || len(a.streams) != 1 || len(a.members) != 1 || a.members[scope.Subject.Main] { return fmt.Errorf("departed-host/promoted-observer room changed") }
 slot,exists := a.streams[expected.Activity]
 if !exists || slot != expected.Slot || !a.members[expected.Main] || a.state.Counters[0] == nil || *a.state.Counters[0] != 1<<slot { return fmt.Errorf("singleton observer membership changed") }
 identity := a.state.Slots[slot].Identity
 if len(identity) != 40 || binary.BigEndian.Uint64(identity[24:32]) != expected.Character { return fmt.Errorf("observer slot identity changed") }
 sense := a.playerSense[slot]
 if sense == nil || !sense.State.Core.Ready() || !sense.State.Core.Started() { return fmt.Errorf("observer player not Ready/Started") }
 return nil
}

func (scope *remotePublicSlotsScope) describe() map[string]any {
 return map[string]any{"subject_main":scope.Subject.Main.id,"subject_activity":"", "observer_main":scope.Observer.Main.id,"observer_activity":scope.Observer.Activity.id,"subject_generation":scope.Subject.Generation,"subject_selection":scope.SubjectSelection,"subject_activity_state":scope.SubjectActivityState,"subject_prepared":scope.SubjectPrepared,"observer_slot":scope.Observer.Slot,"observer_generation":scope.Observer.Generation,"observer_current":scope.Observer.Current,"observer_epoch":scope.Observer.Epoch,"observer_sensor_epoch":scope.Observer.SensorEpoch,"host":scope.Host.id,"world":scope.World.id,"context":"ordinary departed subject; singleton promoted Tower observer"}
}
'''
(out/'private_scope.go.tmpl').write_text(helper+rest)
test=(base/'private_fixture_test.go.tmpl').read_text().replace('publicslots001','publicslots003')
test=test.replace('a.host, a.world = mains[0], activities[0]','''a.host, a.world = mains[1], activities[1]
 a.promoted, a.managed = true,true
 delete(a.members,mains[0]); delete(a.streams,activities[0]); delete(a.admissions,activities[0])
 mask = 2
 a.playerSense[0] = nil
 mains[0].sharedTower,mains[0].sharedTowerMain = nil,nil
 activities[0].closed.Store(true)
 delete(r.sessions,activities[0].id)''')
test=test.replace('SubjectActivity: activities[0].id','SubjectActivity: ""')
test=test.replace('scope.Subject.Activity.closed.Store(true)','scope.Subject.Main.closed.Store(true)')
test=test.replace('peer := scope.Subject','peer := scope.Observer')
test=test.replace('[]remotePublicSlotsPeer{scope.Subject, scope.Observer}','[]remotePublicSlotsPeer{scope.Observer}')
test += '''
func TestRemotePublicSlotsDepartedMainGuards(t *testing.T) {
 _,scope,_ := remotePublicSlotsTestFixture(t)
 main := scope.Subject.Main
 generation := main.resourceActivity.Generation
 main.resourceActivity.Generation++
 if scope.validate() == nil { t.Fatal("changed subject generation accepted") }
 main.resourceActivity.Generation = generation
 main.sharedTower = scope.Room
 if scope.validate() == nil { t.Fatal("subject rejoined room accepted") }
 main.sharedTower = nil
 scope.Room.promoted = false
 if scope.validate() == nil { t.Fatal("unpromoted room accepted") }
 scope.Room.promoted = true
 if err := scope.validate(); err != nil { t.Fatal(err) }
}
'''
(out/'private_fixture_test.go.tmpl').write_text(test)
subprocess.run(['gofmt','-w',*[str(out/x) for x in ['private_fixture.go.tmpl','private_scope.go.tmpl','private_fixture_test.go.tmpl']]],check=True)
record={'derived_from':'equipment/publicslots001 immutable runtime001 fixed PublicSlots adapter','changed_scope':'Subject left Tower normally, live main/account/character/post-leave state pinned; observer owns singleton promoted Current24 room. No unchecked activity fallback. Native default selector and retained popup must independently qualify before publication.','unchanged':'Typed5/0 final Join leaf, source pages/Join snapshots, recipient and whole-writer/predecessor guards. No production source or admission-policy change.','files':{x:hashlib.sha256((out/x).read_bytes()).hexdigest() for x in ['private_fixture.go.tmpl','private_scope.go.tmpl','private_fixture_test.go.tmpl']}}
(out/'scope-derivation003.json').write_text(json.dumps(record,indent=2)+'\n')
print(json.dumps(record,indent=2))
