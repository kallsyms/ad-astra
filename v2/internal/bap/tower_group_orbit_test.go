package bap

import (
	"sync/atomic"
	"testing"
)

type towerDepartureConn struct {
	storyPartialWriteConn
	closed atomic.Bool
}

func (c *towerDepartureConn) Close() error {
	c.closed.Store(true)
	return nil
}

func registerTowerDepartureTrial(t *testing.T, host, guest *Session) (*Session, *Session, *towerDepartureConn, *towerDepartureConn) {
	t.Helper()
	hostMain, guestMain := host.sharedTowerMain, guest.sharedTowerMain
	hostMainConn, guestMainConn := &towerDepartureConn{}, &towerDepartureConn{}
	hostMain.conn, guestMain.conn = hostMainConn, guestMainConn
	board := initialActivityScoreboard([20]uint64{11, 22}, true)
	host.sharedTower.scoreboard = &board
	names := []string{"host-main", "guest-main", "host-activity", "guest-activity"}
	for index, peer := range []*Session{hostMain, guestMain, host, guest} {
		peer.id = names[index]
		peer.server.Registry.register(peer)
	}
	return hostMain, guestMain, hostMainConn, guestMainConn
}

func withdrawTowerDeparturePlayer(t *testing.T, sender, host, guest *Session) {
	t.Helper()
	current := &worldReference{bubbleReference: bubbleReference{Index: -1, Ordinal: -1, Hash: EmptyDefinitionHash}}
	if _, err := sharedCrossingRequest(t, sender, host, guest, SAClientAuthoritativeDataUpdate, sharedCrossingAuthority(worldAuthority{Current: current}), false); err != nil {
		t.Fatal("native owned Current withdrawal failed", err)
	}
}

func TestSharedTowerGroupOrbitPreservesEveryInvestmentStream(t *testing.T) {
	t.Parallel()
	for _, bothWithdrawFirst := range []bool{false, true} {
		name := "survivor-promoted-before-withdrawal"
		if bothWithdrawFirst {
			name = "both-withdraw-before-host-C0e"
		}
		t.Run(name, func(t *testing.T) {
			room, host, guest := sharedCrossingRoom(t)
			hostMain, guestMain, hostMainConn, guestMainConn := registerTowerDepartureTrial(t, host, guest)
			withdrawTowerDeparturePlayer(t, host, host, guest)
			if bothWithdrawFirst {
				withdrawTowerDeparturePlayer(t, guest, host, guest)
			}
			guestActivityConn := &towerDepartureConn{}
			if bothWithdrawFirst {
				guest.conn = guestActivityConn
			}
			if handled, err := host.handleSharedTower(t.Context(), NewSelectedAccountRequest(host.serviceToken, SAPeerLeaveRequest, nil, 0), 1, 0); !handled || err != nil {
				t.Fatal("native host C0e failed", err)
			}
			if hostMainConn.closed.Load() || guestMainConn.closed.Load() || bothWithdrawFirst && guestActivityConn.closed.Load() {
				t.Fatal("native group exit closed an investment stream or withdrawing peer activity")
			}
			if !bothWithdrawFirst {
				if room.host != guestMain || room.retired {
					t.Fatal("loaded survivor did not retain its existing host-promotion lifecycle")
				}
				withdrawTowerDeparturePlayer(t, guest, host, guest)
				guest.conn = guestActivityConn
			}
			if handled, err := guest.handleSharedTower(t.Context(), NewSelectedAccountRequest(guest.serviceToken, SAPeerLeaveRequest, nil, 0), 1, 0); !handled || err != nil {
				t.Fatal("withdrawing peer could not finish its own native C0e", err)
			}
			if !room.retired || hostMainConn.closed.Load() || guestMainConn.closed.Load() || hostMain.sharedTower != nil || guestMain.sharedTower != nil {
				t.Fatal("finished group exit retained the old room or closed an investment connection")
			}
			// Old activity EOF callbacks cannot tear down the next destination.
			next := &towerInstance{host: hostMain, members: map[*Session]bool{hostMain: true, guestMain: true}}
			for _, main := range []*Session{hostMain, guestMain} {
				main.sharedTower, main.sharedTowerMain = next, main
			}
			host.closeTowerGeneration()
			guest.closeTowerGeneration()
			if next.retired || hostMain.sharedTower != next || guestMain.sharedTower != next || hostMainConn.closed.Load() || guestMainConn.closed.Load() {
				t.Fatal("old native departure callback affected the new destination")
			}
		})
	}
}

func TestSharedTowerUnexpectedHostLossStillClosesUnreadyGeneration(t *testing.T) {
	t.Parallel()
	_, host, guest := sharedCrossingRoom(t)
	_, _, _, guestMainConn := registerTowerDepartureTrial(t, host, guest)
	withdrawTowerDeparturePlayer(t, host, host, guest)
	withdrawTowerDeparturePlayer(t, guest, host, guest)
	guestActivityConn := &towerDepartureConn{}
	guest.conn = guestActivityConn
	host.closeTowerGeneration()
	if !guestMainConn.closed.Load() || !guestActivityConn.closed.Load() {
		t.Fatal("unexpected transport loss was treated as an authenticated native group leave")
	}
}
