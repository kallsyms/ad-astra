package main

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"flag"
	"fmt"
	"log/slog"
	"math/big"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/kallsyms/d1-server/internal/bap"
	d1http "github.com/kallsyms/d1-server/internal/http"
	"github.com/kallsyms/d1-server/internal/lobby"
	"github.com/kallsyms/d1-server/internal/manifest"
	"github.com/kallsyms/d1-server/internal/signon"
	"github.com/kallsyms/d1-server/internal/stun"
)

func main() {
	var (
		httpAddr                                         = flag.String("http", "127.0.0.1:8080", "HTTP listen address")
		httpsAddr                                        = flag.String("https", "127.0.0.1:8443", "HTTPS listen address")
		certFile                                         = flag.String("cert", "", "TLS certificate file; if empty, an ephemeral self-signed cert is used")
		keyFile                                          = flag.String("key", "", "TLS key file; if empty, an ephemeral self-signed cert is used")
		disableHTTP                                      = flag.Bool("no-http", false, "disable the HTTP listener")
		disableHTTPS                                     = flag.Bool("no-https", false, "disable the HTTPS listener")
		httpsCleartext                                   = flag.Bool("https-accept-cleartext", false, "diagnostic: accept plain HTTP on the HTTPS listen address")
		stunAddrs                                        = flag.String("stun", "127.0.0.1:3478,127.0.0.1:3074", "comma-separated STUN UDP listen addresses")
		disableSTUN                                      = flag.Bool("no-stun", false, "disable the STUN UDP listener")
		worldUDPAddrs                                    = flag.String("world-udp", "", "comma-separated experimental activity/world UDP listen addresses; logs 0x12d tokenized world traffic and falls back to Demonware NAT/bdDTLS handling")
		lobbyTCPAddrs                                    = flag.String("lobby-tcp", "", "comma-separated Demonware lobby TCP listen addresses")
		lobbyAckMode                                     = flag.String("lobby-ack-mode", "", "Demonware lobby header ack mode: default framed 210 ack, or raw for diagnostics")
		lobbyReadyID                                     = flag.Uint64("lobby-ready-id", 1, "Demonware encrypted lobby ready/session id sent after auth_done")
		lobbyPostAuth                                    = flag.String("lobby-post-auth-records", "", "comma-separated experimental post-auth encrypted 210 records as type:hex, for example 3:0800000000")
		lobbyPushMode                                    = flag.String("lobby-push-mode", "", "experimental post-auth Demonware lobby push mode")
		lobbyPushHex                                     = flag.String("lobby-push-hex", "", "experimental raw hex post-auth Demonware lobby push payload; overrides -lobby-push-mode")
		lobbyHoldChar                                    = flag.Bool("lobby-hold-character-list-task", false, "hold Demonware service 0x8a task 9 open for character-list diagnostics")
		lobbyCharLimit                                   = flag.Int("lobby-character-list-task-completion-limit", -1, "maximum number of Demonware service 0x8a task 9 completions per lobby connection before holding later requests open; -1 is unlimited")
		disableLobby                                     = flag.Bool("no-lobby", false, "disable the Demonware lobby TCP listener")
		bapTCPAddrs                                      = flag.String("bap-tcp", "127.0.0.1:10000", "comma-separated BAP TCP listen addresses")
		bapAdvertise                                     = flag.String("bap-advertise", "", "BAP endpoint advertised in SignOn as ip:port; defaults to the first -bap-tcp address")
		bapPushMode                                      = flag.String("bap-push-mode", "", "experimental encrypted BAP push mode; known modes: "+strings.Join(bap.KnownPushModes(), ", "))
		bapPushHex                                       = flag.String("bap-push-hex", "", "comma-separated payloads for -bap-push-mode hex; entries may be mode:<built-in>, BAP id prefix 0xa1:<hex>, or app wrapper app:<app-id>:<hex>; raw entries default to id 0x12d")
		bapPushTrigger                                   = flag.String("bap-push-trigger", "post-nat", "when to send experimental BAP pushes: post-nat, post-generated-ack, first-keepalive, post-keepalive[-N|-from-N], post-stage20-generated[-N|-from-N], post-id-<bap-id>[-N|-from-N]; comma/+ lists are accepted")
		bapPushStartDelay                                = flag.Duration("bap-push-start-delay", 0, "delay before the first experimental BAP push after its trigger; useful for attaching GDB")
		bapPushDelay                                     = flag.Duration("bap-push-delay", 0, "delay between experimental BAP pushes in a multi-push mode")
		bapPushDelays                                    = flag.String("bap-push-delays", "", "comma-separated Go durations before push 2, push 3, etc.; entries not listed fall back to -bap-push-delay")
		bapPushCadence                                   = flag.String("bap-push-cadence", "burst", "experimental BAP multi-push cadence: burst, per-trigger, chunk:<n>, or repeat-burst")
		bapPushRewriteSAToken                            = flag.Bool("bap-push-rewrite-selected-account-token", false, "with BAP id 0x09 pushes, rewrite captured selected-account service tokens to the current live selected-account service token")
		bap0AResponse                                    = flag.String("bap-0a-response", "off", "response mode for encrypted BAP id 0x0a requests; known modes: "+strings.Join(bap.KnownZeroAResponseModes(), ", "))
		bap0ATrigger                                     = flag.String("bap-0a-trigger", "immediate", "when to send a configured BAP id 0x0a response: immediate, first-keepalive, or stage20-first-keepalive")
		bap0ADelay                                       = flag.Duration("bap-0a-delay", 0, "delay before sending a queued BAP id 0x0a response after its trigger; useful for attaching GDB")
		bap0AOrder                                       = flag.String("bap-0a-first-keepalive-order", "after-status", "when a first-keepalive 0x0a trigger queues a response, send it before-status, after-status, after-pushes, or after-next-keepalive")
		bapReplayCapture                                 = flag.String("bap-replay-capture", "", "decrypted BAP JSONL capture or built-in alias to replay against live client requests; aliases: "+strings.Join(bap.KnownReplayCaptureAliases(), ", "))
		bapReplayActivityCapture                         = flag.String("bap-replay-activity-capture", "", "optional decrypted BAP JSONL capture used only by the replay activity listener")
		bapReplayActivityConnection                      = flag.String("bap-replay-activity-connection", "", "optional 0-based captured connection index, or comma-separated connection sequence, used only by the replay activity listener")
		bapReplayActivity                                = flag.String("bap-replay-activity-endpoint", "", "rewrite captured BAP 0x10/0x11 activity TCP handoff endpoints to this ip:port")
		bapReplayPeerUDP                                 = flag.String("bap-replay-peer-udp-endpoint", "", "rewrite captured BAP 0x2a/0x2b Demonware peer UDP endpoint records to this ip:port; special values: none/no-p2p synthesize a no-peer response, zero zeroes private+public sockaddrs, drop/suppress/omit skip peer-record replies")
		bapReplayActivityStateUDP                        = flag.String("bap-replay-activity-state-udp-endpoint", "", "rewrite captured BAP 0x12d activity-state world/peer UDP endpoint fields to this ip:port; special values: none/no-p2p/zero zero endpoint fields, drop leaves captured values; defaults to -bap-replay-peer-udp-endpoint when empty")
		bapReplayForceKA                                 = flag.Int("bap-replay-force-after-keepalive", 0, "with -bap-replay-capture, force-send the next captured encrypted server exchange after keepalive N")
		bapReplayForceKAs                                = flag.String("bap-replay-force-after-keepalives", "", "with -bap-replay-capture, comma-separated keepalive indexes where the next captured encrypted server exchange is force-sent")
		bapReplayServerOnly                              = flag.Bool("bap-replay-force-server-initiated-only", false, "with -bap-replay-force-after-keepalive, skip captured response frames for client requests that the live client has not sent")
		bapReplayPrimeAct                                = flag.Bool("bap-replay-prime-activity-clear", false, "diagnostic: immediately send the selected captured clear 0x1f response on the replay activity endpoint after TCP accept")
		bapReplayPaceAct                                 = flag.Bool("bap-replay-activity-pacing", false, "with -bap-replay-capture, preserve captured timing inside encrypted response batches that contain the BAP 0x11 activity endpoint or selected-account kind 0x12 activity marker")
		bapReplayPaceMax                                 = flag.Duration("bap-replay-activity-pacing-max-delay", 3*time.Second, "maximum single sleep inserted by -bap-replay-activity-pacing; 0 disables capping")
		bapReplaySAJoinDelay                             = flag.Duration("bap-replay-selected-account-join-response-delay", 0, "with -bap-replay-capture, delay a selected-account kind 0x04 join result after matching the live kind 0x03 request")
		bapReplaySAFinalStatusDelay                      = flag.Duration("bap-replay-selected-account-final-status-delay", 0, "with -bap-replay-capture, delay the exact final selected-account kind 0x05 status row (body 000000001580)")
		bapReplaySAJoinGate                              = flag.String("bap-replay-selected-account-join-response-gate-file", "", "with -bap-replay-capture, wait for this marker before sending a selected-account kind 0x04 join result")
		bapReplaySAActivityPrepReadyFile                 = flag.String("bap-replay-selected-account-activity-prep-ready-file", "", "with -bap-replay-capture, write this marker when the first pre-0x30 selected-account kind 0x0f poll follows the compact kind 0x15 boundary")
		bapReplayEndpointTail                            = flag.Duration("bap-replay-endpoint-launch-tail-delay", 0, "with -bap-replay-suppress-launch-skipped-promotion, send the deferred post-0x11 launch-tail server frames after this delay instead of waiting for the next launch poll/status request")
		bapReplayEndpointTailSkip                        = flag.Int("bap-replay-endpoint-launch-tail-frame-skip", 0, "number of deferred post-0x11 launch-tail server frames to skip before applying -bap-replay-endpoint-launch-tail-frame-limit")
		bapReplayEndpointTailLim                         = flag.Int("bap-replay-endpoint-launch-tail-frame-limit", -1, "maximum number of deferred post-0x11 launch-tail server frames to send; -1 sends all, 0 drops the deferred tail")
		bapReplayLaunchDelay                             = flag.Duration("bap-replay-launch-subtype3-delay", 0, "with -bap-replay-capture, delay replies to BAP 0x2a subtype-3 launch/status requests by this duration")
		bapReplayPreferNoPeer1C                          = flag.Bool("bap-replay-prefer-nopeer-1c", false, "with -bap-replay-capture, prefer a later no-peer BAP 0x10 exchange that includes server 0x1c application challenge")
		bapReplayPreserveActToken                        = flag.Bool("bap-replay-preserve-zero-activity-token", false, "when the live BAP 0x10 activity token is all zeroes, preserve the captured 0x11 token instead of rewriting it")
		bapReplayNoPromoteAct                            = flag.Bool("bap-replay-suppress-activity-state-promotion", false, "with -bap-replay-capture, do not promote skipped server-only 0x12d activity-state frames ahead of their captured request boundary")
		bapReplayNoPromoteStatus                         = flag.Bool("bap-replay-suppress-status-promotion", false, "with -bap-replay-capture, do not promote skipped server-only frames ahead of a post-activity BAP 0xab status-report match")
		bapReplayNoPromoteLaunch                         = flag.Bool("bap-replay-suppress-launch-promotion", false, "with -bap-replay-capture, do not promote skipped server-only frames ahead of a BAP 0x2a subtype-3 launch/status match")
		bapReplayNoLaunchSkipped                         = flag.Bool("bap-replay-suppress-launch-skipped-promotion", false, "with -bap-replay-capture, do not prefix skipped server-only frames before a BAP 0x2a subtype-3 launch/status response while still allowing future launch-tail promotion")
		bapReplayPreservePreActivityLaunchRecords        = flag.Bool("bap-replay-preserve-pre-activity-launch-records", false, "with -bap-replay-capture, keep captured pre-activity launch-completion record-list frames instead of suppressing them before the activity endpoint exists")
		bapReplaySAAllow25To23                           = flag.Bool("bap-replay-selected-account-allow-25-to-23", false, "with -bap-replay-capture, allow live selected-account kind 0x25 to consume captured kind 0x23 response bursts after a promoted 0x30 or 0x2f")
		bapReplaySAAllow25Across24To15                   = flag.Bool("bap-replay-selected-account-allow-25-across-24-to-15", false, "with -bap-replay-capture, allow live selected-account kind 0x25 to step across a captured no-response 0x24 and consume the following captured kind 0x15 response burst")
		bapReplaySAAllow25Across24To15AfterSeen15        = flag.Bool("bap-replay-selected-account-allow-25-across-24-to-15-after-seen15", false, "with -bap-replay-capture, diagnostic: allow live selected-account kind 0x25 to step across captured 0x24->0x15 even after a live kind 0x15 was observed")
		bapReplaySA25CrossContinuationExchangeLimit      = flag.Int("bap-replay-selected-account-25-cross-continuation-exchange-limit", 0, "with -bap-replay-capture, diagnostic: after a live selected-account 0x25 consumes captured 0x24->0x15, append up to this many following captured selected-account response exchanges")
		bapReplaySASynthetic2FStatus                     = flag.Bool("bap-replay-selected-account-synthetic-2f-status", false, "with -bap-replay-capture, diagnostic: answer unmatched selected-account high_water kind 0x2f with a minimal status and mark the post-0x2f boundary as promoted")
		bapReplaySAAllowPost2F                           = flag.Bool("bap-replay-selected-account-allow-post-2f-poll-continuation", false, "with -bap-replay-capture, allow live selected-account kind 0x0f polls after promoted 0x2f to consume captured kind 0x15/0x2d continuation bursts")
		bapReplaySAAllowPost25                           = flag.Bool("bap-replay-selected-account-allow-post-25-poll-continuation", false, "with -bap-replay-capture, diagnostic: allow live selected-account kind 0x0f polls after promoted 0x25 to consume captured continuation rows such as 0x06/0x12/0x15/0x24/0x30")
		bapReplaySAPost25FullContinuation                = flag.Bool("bap-replay-selected-account-post-25-poll-full-continuation", false, "with -bap-replay-selected-account-allow-post-25-poll-continuation, diagnostic: let post-0x25 live 0x0f polls consume the full captured activity continuation rows, including 0x25/0x1a/0x20/0x2c and short 0x15 branches")
		bapReplaySAPost25BurstContinuation               = flag.Bool("bap-replay-selected-account-post-25-poll-burst-continuation", false, "with -bap-replay-selected-account-post-25-poll-full-continuation, diagnostic: let one live 0x0f poll drain multiple captured post-0x25 activity continuation response bursts")
		bapReplaySAPost25ExactOnly                       = flag.Bool("bap-replay-selected-account-post-25-poll-exact-only", false, "with -bap-replay-selected-account-allow-post-25-poll-continuation, diagnostic: let post-0x25 live 0x0f polls consume only captured 0x0f rows, preserving captured control/world rows for matching live requests")
		bapReplaySAPost25StatusOnly                      = flag.Bool("bap-replay-selected-account-post-25-poll-status-only", false, "with -bap-replay-selected-account-allow-post-25-poll-continuation, diagnostic: let post-0x25 live 0x0f polls consume only captured selected-account status/control rows, preserving captured 0x06/0x12 rows for live 0x06/0x12 requests")
		bapReplaySAStatusOnPreservedNonStatus15Polls     = flag.Bool("bap-replay-selected-account-status-on-preserved-nonstatus-15-polls", false, "with -bap-replay-selected-account-allow-post-25-poll-continuation, answer live selected-account 0x0f polls parked at a preserved captured non-status 0x15 branch with a generated minimal status")
		bapReplaySAStrict06ResponseBurstMatch            = flag.Bool("bap-replay-selected-account-strict-06-response-burst-match", false, "with -bap-replay-capture, require body-compatible selected-account 0x06 requests before replaying a captured 0x06 response burst")
		bapReplayActSAAllowPost25                        = flag.Bool("bap-replay-activity-selected-account-allow-post-25-poll-continuation", false, "with -bap-replay-capture, enable post-0x25 live 0x0f poll continuation only on the activity replay listener")
		bapReplayActSAPost25FullContinuation             = flag.Bool("bap-replay-activity-selected-account-post-25-poll-full-continuation", false, "with -bap-replay-activity-selected-account-allow-post-25-poll-continuation, apply full post-0x25 continuation only on the activity replay listener")
		bapReplayActSAPost25BurstContinuation            = flag.Bool("bap-replay-activity-selected-account-post-25-poll-burst-continuation", false, "with -bap-replay-activity-selected-account-post-25-poll-full-continuation, apply burst post-0x25 continuation only on the activity replay listener")
		bapReplayActSAPost25ExactOnly                    = flag.Bool("bap-replay-activity-selected-account-post-25-poll-exact-only", false, "with -bap-replay-activity-selected-account-allow-post-25-poll-continuation, apply exact-only post-0x25 continuation only on the activity replay listener")
		bapReplayActSAPost25StatusOnly                   = flag.Bool("bap-replay-activity-selected-account-post-25-poll-status-only", false, "with -bap-replay-activity-selected-account-allow-post-25-poll-continuation, apply status/control-only post-0x25 continuation only on the activity replay listener")
		bapReplayActSAStatusOnPreservedNonStatus15Polls  = flag.Bool("bap-replay-activity-selected-account-status-on-preserved-nonstatus-15-polls", false, "activity listener override for -bap-replay-selected-account-status-on-preserved-nonstatus-15-polls")
		bapReplayActSAStrict06ResponseBurstMatch         = flag.Bool("bap-replay-activity-selected-account-strict-06-response-burst-match", false, "activity listener override for -bap-replay-selected-account-strict-06-response-burst-match")
		bapReplayActSAReleaseResponding24AfterPolls      = flag.Int("bap-replay-activity-selected-account-release-responding-24-after-polls", 0, "with -bap-replay-activity-selected-account-post-25-poll-status-only, after this many repeated live selected-account 0x0f polls, release a preserved captured responding 0x24 branch on the activity replay listener")
		bapReplayActSAReleaseResponding25AfterPolls      = flag.Int("bap-replay-activity-selected-account-release-responding-25-after-polls", 0, "with -bap-replay-activity-selected-account-post-25-poll-full-continuation, after this many repeated live selected-account 0x0f polls, release a preserved captured responding 0x25 branch on the activity replay listener")
		bapReplayActSAReleaseNoResponse24AfterPolls      = flag.Int("bap-replay-activity-selected-account-release-no-response-24-after-polls", 0, "with -bap-replay-activity-selected-account-post-25-poll-status-only, after this many repeated live selected-account 0x0f polls, consume a preserved captured no-response 0x24 branch on the activity replay listener")
		bapReplaySAReleaseNonStatus06AfterPolls          = flag.Int("bap-replay-selected-account-release-nonstatus-06-after-polls", 0, "with -bap-replay-selected-account-allow-post-25-poll-continuation, after this many repeated live selected-account 0x0f polls, arm a preserved captured non-status 0x06 branch for the next compatible live 0x06; 0 leaves the branch exact-match only")
		bapReplayActSAReleaseNonStatus06AfterPolls       = flag.Int("bap-replay-activity-selected-account-release-nonstatus-06-after-polls", 0, "activity listener override for -bap-replay-selected-account-release-nonstatus-06-after-polls; 0 inherits the global/default behavior")
		bapReplaySAReleaseNonStatus15AfterPolls          = flag.Int("bap-replay-selected-account-release-nonstatus-15-after-polls", 0, "with -bap-replay-selected-account-allow-post-25-poll-continuation, after this many repeated live selected-account 0x0f polls, release a preserved captured non-status 0x15 branch; 0 preserves it for a live 0x15")
		bapReplayActSAReleaseNonStatus15AfterPolls       = flag.Int("bap-replay-activity-selected-account-release-nonstatus-15-after-polls", 0, "activity listener override for -bap-replay-selected-account-release-nonstatus-15-after-polls; 0 inherits the global/default behavior")
		bapReplaySAReleaseNonStatus15ToLiveAfterPolls    = flag.Int("bap-replay-selected-account-release-nonstatus-15-to-live-after-polls", 0, "with -bap-replay-selected-account-allow-post-25-poll-continuation, after this many deferred polls at a preserved non-status 0x15 branch, release that branch only when a live short 0x15 arrives")
		bapReplayActSAReleaseNonStatus15ToLiveAfterPolls = flag.Int("bap-replay-activity-selected-account-release-nonstatus-15-to-live-after-polls", 0, "activity listener override for -bap-replay-selected-account-release-nonstatus-15-to-live-after-polls; 0 inherits the global/default behavior")
		bapReplaySAReleaseTerminal15AfterPolls           = flag.Int("bap-replay-selected-account-release-terminal-15-after-polls", 0, "with -bap-replay-selected-account-allow-post-25-poll-continuation, after this many repeated live selected-account 0x0f polls, release a preserved terminal captured 0x15 branch; 0 preserves it for a live 0x15")
		bapReplayActSAReleaseTerminal15AfterPolls        = flag.Int("bap-replay-activity-selected-account-release-terminal-15-after-polls", 0, "activity listener override for -bap-replay-selected-account-release-terminal-15-after-polls; 0 inherits the global/default behavior")
		bapReplaySAPreferPost30Polls                     = flag.Bool("bap-replay-selected-account-prefer-post30-polls", false, "with -bap-replay-capture, diagnostic: preserve the captured post-0x30 selected-account poll boundary before trying the captured kind 0x15 continuation burst")
		bapReplaySAPost30NoResponse25                    = flag.Bool("bap-replay-selected-account-post30-no-response-25", false, "with -bap-replay-capture, diagnostic: treat a live selected-account kind 0x25 after a consumed no-response kind 0x30 as the next captured no-response kind 0x25")
		bapReplaySAPromotePostProbe25                    = flag.Bool("bap-replay-selected-account-promote-post-probe-25", false, "with -bap-replay-capture, diagnostic: after unmatched live selected-account 0x0c/0x0d no-peer probes, allow one live 0x25 to consume the next captured 0x25 response burst when only the phase word differs")
		bapReplaySAPromotePostProbe15                    = flag.Bool("bap-replay-selected-account-promote-post-probe-15", false, "with -bap-replay-capture, diagnostic: after post-probe 0x25 promotion, allow live selected-account kind 0x15 to consume the next captured kind 0x15 response burst across no-response 0x24/0x13 bookkeeping")
		bapReplaySAAllow15As30                           = flag.Bool("bap-replay-selected-account-allow-15-as-30", false, "with -bap-replay-capture, diagnostic: allow a live selected-account kind 0x15 after a promoted 0x25 to consume the next captured no-response kind 0x30")
		bapReplaySAAllow15As11                           = flag.Bool("bap-replay-selected-account-allow-15-as-11", false, "with -bap-replay-capture, diagnostic: allow a live short selected-account kind 0x15 after a promoted 0x25 to consume the next captured no-response kind 0x11")
		bapReplaySAAllow0FAs30                           = flag.Bool("bap-replay-selected-account-allow-0f-as-30", false, "with -bap-replay-capture, diagnostic: allow a live selected-account kind 0x0f poll after a promoted 0x25 to consume the next captured no-response kind 0x30")
		bapReplaySADeferShort15At24                      = flag.Bool("bap-replay-selected-account-defer-short-15-at-24", false, "with -bap-replay-capture, diagnostic: defer a live short selected-account kind 0x15 when the replay cursor is parked at a captured responding kind 0x24 branch")
		bapReplaySAPromotePost15Skipped24                = flag.Bool("bap-replay-selected-account-promote-post15-skipped-24-response", false, "with -bap-replay-capture, diagnostic: after live selected-account 0x15 consumes a captured 0x15 burst, also append the following captured kind 0x24 response burst if present")
		bapReplaySAPostTail12Delay                       = flag.Duration("bap-replay-selected-account-post-tail-12-delay", 0, "with -bap-replay-capture, diagnostic: after coordinated main launch-tail release from an activity selected-account marker, delay the immediately following selected-account kind 0x12 row")
		bapReplaySADropFirst25                           = flag.Bool("bap-replay-selected-account-drop-first-25-status", false, "with -bap-replay-capture, diagnostic: drop the first kind-0x05 selected-account status row from the first kind-0x25 response burst")
		bapReplaySAProbeMode                             = flag.String("bap-replay-selected-account-probe-mode", "minimal", "with -bap-replay-capture, policy for unmatched selected-account 0x0c/0x0d no-peer probes; known modes: "+strings.Join(bap.KnownSelectedAccountProbeModes(), ", "))
		bapReplayActSAProbeMode                          = flag.String("bap-replay-activity-selected-account-probe-mode", "", "with -bap-replay-capture, override selected-account 0x0c/0x0d no-peer probe policy only on the activity replay listener; known modes: "+strings.Join(bap.KnownSelectedAccountProbeModes(), ", "))
		bapReplaySARewrite                               = flag.String("bap-replay-selected-account-rewrite", "request-spans", "with -bap-replay-capture, rewrite selected-account response payload fields from the matched live request; known modes: "+strings.Join(bap.KnownSelectedAccountRewriteModes(), ", "))
		bapReplaySA30StatusRewrite                       = flag.String("bap-replay-selected-account-30-status-rewrite", "off", "with -bap-replay-capture, diagnostic: rewrite the first word of selected-account kind-0x30 kind-0x05 status responses; known modes: "+strings.Join(bap.KnownSelectedAccount30StatusRewriteModes(), ", "))
		bapReplayTerminalMode                            = flag.String("bap-replay-selected-account-terminal", "capture", "with -bap-replay-capture, policy for selected-account 0x0e terminal tail mismatches; known modes: "+strings.Join(bap.KnownSelectedAccountTerminalModes(), ", "))
		bapReplayActTerminalMode                         = flag.String("bap-replay-activity-selected-account-terminal", "", "with -bap-replay-capture, override selected-account 0x0e terminal mismatch policy only on the activity replay listener; known modes: "+strings.Join(bap.KnownSelectedAccountTerminalModes(), ", "))
		bapReplayActivityAuthorityOverride               = flag.String("bap-replay-activity-authority-override", "", "with the activity capture replayer, project an internal activity identity into an exact captured global-activity row; patrol-native-control enables the same replay matching without payload projection; patrol-deltas-local-authority-control substitutes the captured auxiliary Deltas state pair; patrol-deltas-primary-local-authority-control substitutes the full captured primary Deltas state family; patrol-deltas-primary-local-status-control keeps that state family but preserves Mars's post-0x30 status cadence; patrol-deltas-primary-mars-boundary-control keeps that state family on the native Mars response boundary without later bridges; projected values include patrol-plains-oasis-primary-bootstrap-slice-ready-republish, patrol-plains-oasis, patrol-plains-oasis-late-switch, patrol-plains-oasis-mars-after-first-global, patrol-plains-oasis-mars-switch-row-2, patrol-plains-oasis-switch-row-4, patrol-plains-oasis-staged-row-4, patrol-plains-oasis-scenario-only, patrol-plains-oasis-descriptor-scenario, patrol-plains-oasis-coherent-index, patrol-plains-oasis-forced-destination, patrol-plains-oasis-named-index, patrol-plains-oasis-named-index-keys, patrol-plains-oasis-descriptor-bridge, patrol-plains-oasis-descriptor-bridge-keys, patrol-plains-oasis-mars-order, and patrol-plains-oasis-cosmo-access")
		bapDemoVaultGjallarhorn                          = flag.Bool("bap-demo-vault-gjallarhorn", false, "demo: legacy flag name; replay the captured 20260609-154432 weapon vault container update on the main BAP connection")
		bapDemoVaultGjallarhornOrdinal                   = flag.Int("bap-demo-vault-gjallarhorn-incident-ordinal", 3, "demo: activity selected-account kind-0x12 incident ordinal that should trigger the captured weapon vault update")
		bapDemoVaultItemKind                             = flag.Uint("bap-demo-vault-item-kind", 0, "demo: rewrite captured Khvostov compact item-kind references to this raw 16-bit value, e.g. 0x8e0f; 0 keeps the captured 0x8e0e")
		bapDemoCharacterItemTargetKey                    = flag.Uint64("bap-demo-character-item-target-key", 0x60000019d4579372, "demo: runtime item key to rewrite in replayed character resource-list payloads")
		bapDemoCharacterItemSourceKind                   = flag.Uint("bap-demo-character-item-source-kind", 0x8e0e, "demo: expected captured compact item kind before rewrite")
		bapDemoCharacterItemKind                         = flag.Uint("bap-demo-character-item-kind", 0, "demo: rewrite character resource-list item-kind references to this raw 16-bit value, e.g. 0x8e17; 0 disables")
		bapDemoCharacterItemRewriteMode                  = flag.String("bap-demo-character-item-rewrite-mode", "coherent", "demo: character item rewrite scope; known modes: "+strings.Join(bap.KnownDemoCharacterItemRewriteModes(), ", "))
		bapTraceJSONL                                    = flag.String("bap-trace-jsonl", "", "diagnostic: write plaintext BAP connection/frame JSONL for local replay diffing")
		disableBAP                                       = flag.Bool("no-bap", false, "disable the BAP TCP listener and omit the advertised SignOn endpoint")
		logBodies                                        = flag.Bool("log-bodies", true, "log small request bodies for protocol discovery")
		siloID                                           = flag.Uint64("silo-id", 1, "mock SignOn silo id")
		contentVersion                                   = flag.String("content-version", "d1-local", "mock SignOn content version")
		signOnMode                                       = flag.String("signon-mode", signon.ModeSuccess, "mock SignOn response mode: success, account-detail, account-detail-once, account-detail-matrix, or account-detail-matrix-once")
		signOnFlags                                      = flag.String("signon-feature-flags", "0x10", "mock SignOn root feature bitfield; accepts decimal or 0x-prefixed values")
		signOnRetail                                     = flag.Bool("signon-retail-content-config", false, "include the retail PS3 content/NAT config field observed in the 2026-05-27 SignOn capture")
		signOnRetailKeys                                 = flag.Bool("signon-retail-bap-keys", false, "use retail PS3 BAP token keys in the SignOn success payload without requiring the retail content config")
		signOnRetailRoot                                 = flag.Bool("signon-retail-root-metadata", false, "include captured retail SignOn root metadata fields without requiring the retail content config")
		signOnRetailURL                                  = flag.String("signon-retail-content-base-url", "", "override the base URL embedded in the retail PS3 content config field")
		signOnRetailPath                                 = flag.String("signon-retail-content-path", "", "override the path embedded in the retail PS3 content config field")
		signOnRetailLocal                                = flag.Bool("signon-retail-local-session", false, "use the local SignOn session blob while keeping retail BAP token keys/content config")
		packageDir                                       = flag.String("package-dir", defaultPackageDir(), "Destiny packages directory for content manifest synthesis")
		manifestFile                                     = flag.String("content-manifest-file", "", "optional raw content manifest file to serve instead of synthesizing one from -package-dir")
		manifestToken                                    = flag.String("content-manifest-token", "", "optional secondary token emitted in synthesized content manifests")
		sessionBlobHex                                   = flag.String("session-blob-hex", "", "optional hex session/game-authority blob")
	)
	flag.StringVar(bapReplaySARewrite, "bap-replay-selected-account-rewrite-mode", "request-spans", "deprecated alias for -bap-replay-selected-account-rewrite")
	flag.Parse()

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	slog.SetDefault(logger)
	if !bap.IsKnownReplayActivityAuthorityOverride(strings.TrimSpace(*bapReplayActivityAuthorityOverride)) {
		logger.Error("invalid BAP replay activity authority override", "value", *bapReplayActivityAuthorityOverride)
		os.Exit(2)
	}

	sessionBlob, err := signon.SessionBlobFromHexOrDefault(*sessionBlobHex)
	if err != nil {
		logger.Error("invalid session blob", "err", err)
		os.Exit(2)
	}
	featureFlags, err := strconv.ParseUint(strings.TrimSpace(*signOnFlags), 0, 32)
	if err != nil {
		logger.Error("invalid SignOn feature flags", "value", *signOnFlags, "err", err)
		os.Exit(2)
	}
	postAuthRecords, err := lobby.ParsePostAuthRecords(*lobbyPostAuth)
	if err != nil {
		logger.Error("invalid lobby post-auth records", "err", err)
		os.Exit(2)
	}
	bapIP, bapPort, err := advertisedBAPEndpoint(*bapAdvertise, *bapTCPAddrs)
	if err != nil {
		logger.Error("invalid BAP endpoint", "err", err)
		os.Exit(2)
	}
	bapReplayForceAfterKeepalives, err := parsePositiveIntList(*bapReplayForceKAs)
	if err != nil {
		logger.Error("invalid BAP replay force keepalive list", "value", *bapReplayForceKAs, "err", err)
		os.Exit(2)
	}
	if *disableBAP {
		bapIP = nil
		bapPort = 0
	}
	if *bapDemoVaultItemKind > 0xffff {
		logger.Error("invalid BAP demo vault item kind", "value", *bapDemoVaultItemKind)
		os.Exit(2)
	}
	if *bapDemoCharacterItemSourceKind > 0xffff {
		logger.Error("invalid BAP demo character item source kind", "value", *bapDemoCharacterItemSourceKind)
		os.Exit(2)
	}
	if *bapDemoCharacterItemKind > 0xffff {
		logger.Error("invalid BAP demo character item kind", "value", *bapDemoCharacterItemKind)
		os.Exit(2)
	}
	if !bap.IsKnownDemoCharacterItemRewriteMode(*bapDemoCharacterItemRewriteMode) {
		logger.Error("invalid BAP demo character item rewrite mode", "value", *bapDemoCharacterItemRewriteMode, "known_modes", bap.KnownDemoCharacterItemRewriteModes())
		os.Exit(2)
	}
	bapTracer, err := bap.NewFrameTracer(strings.TrimSpace(*bapTraceJSONL))
	if err != nil {
		logger.Error("invalid BAP trace JSONL path", "path", *bapTraceJSONL, "err", err)
		os.Exit(2)
	}
	defer func() {
		if err := bapTracer.Close(); err != nil {
			logger.Warn("failed to close BAP trace JSONL", "path", *bapTraceJSONL, "err", err)
		}
	}()

	handler := d1http.New(d1http.Config{
		LogBodies: *logBodies,
		SignOn: signon.Options{
			SiloID:               *siloID,
			ContentVersion:       *contentVersion,
			SessionBlob:          sessionBlob,
			RefreshSeconds:       uint64((4 * time.Hour).Seconds()),
			FeatureFlags:         uint32(featureFlags),
			FeatureFlagsSet:      true,
			BAPIP:                bapIP,
			BAPPort:              bapPort,
			DisableBAP:           *disableBAP,
			Mode:                 *signOnMode,
			RetailContent:        *signOnRetail,
			RetailKeys:           *signOnRetailKeys,
			RetailRoot:           *signOnRetailRoot,
			RetailContentBaseURL: *signOnRetailURL,
			RetailContentPath:    *signOnRetailPath,
			RetailLocalSession:   *signOnRetailLocal,
		},
		ContentManifest: manifest.Options{
			PackageDir:     *packageDir,
			File:           *manifestFile,
			SecondaryToken: *manifestToken,
		},
	})

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var servers []*http.Server
	var wg sync.WaitGroup
	errs := make(chan error, 8)

	if !*disableHTTP {
		srv := &http.Server{
			Addr:              *httpAddr,
			Handler:           handler,
			ReadHeaderTimeout: 10 * time.Second,
		}
		servers = append(servers, srv)
		wg.Add(1)
		go func() {
			defer wg.Done()
			logger.Info("listening", "scheme", "http", "addr", *httpAddr)
			if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				errs <- fmt.Errorf("http listener: %w", err)
			}
		}()
	}

	if !*disableHTTPS {
		cert, err := loadOrGenerateCertificate(*certFile, *keyFile)
		if err != nil {
			logger.Error("failed to prepare TLS certificate", "err", err)
			os.Exit(2)
		}
		srv := &http.Server{
			Addr:              *httpsAddr,
			Handler:           handler,
			ReadHeaderTimeout: 10 * time.Second,
			TLSConfig: &tls.Config{
				MinVersion: tls.VersionTLS10,
				CipherSuites: []uint16{
					tls.TLS_RSA_WITH_AES_128_CBC_SHA256,
					tls.TLS_RSA_WITH_AES_256_CBC_SHA,
					tls.TLS_RSA_WITH_AES_128_CBC_SHA,
					tls.TLS_RSA_WITH_3DES_EDE_CBC_SHA,
				},
				Certificates: []tls.Certificate{cert},
			},
		}
		servers = append(servers, srv)
		wg.Add(1)
		go func() {
			defer wg.Done()
			ln, err := listenHTTPWithOptionalCleartext(*httpsAddr, srv.TLSConfig, *httpsCleartext, logger)
			if err != nil {
				errs <- fmt.Errorf("https listener: %w", err)
				return
			}
			scheme := "https"
			if *httpsCleartext {
				scheme = "https+http"
			}
			logger.Info("listening", "scheme", scheme, "addr", *httpsAddr)
			if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
				errs <- fmt.Errorf("%s listener: %w", scheme, err)
			}
		}()
	}

	if len(servers) == 0 {
		logger.Error("both listeners are disabled")
		os.Exit(2)
	}

	if !*disableSTUN {
		for _, addr := range strings.Split(*stunAddrs, ",") {
			addr = strings.TrimSpace(addr)
			if addr == "" {
				continue
			}
			wg.Add(1)
			go func() {
				defer wg.Done()
				if err := (&stun.Server{Addr: addr}).ListenAndServe(ctx); err != nil {
					errs <- fmt.Errorf("stun listener %s: %w", addr, err)
				}
			}()
		}
	}

	for _, addr := range strings.Split(*worldUDPAddrs, ",") {
		addr = strings.TrimSpace(addr)
		if addr == "" {
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := (&stun.Server{Addr: addr, Role: "world"}).ListenAndServe(ctx); err != nil {
				errs <- fmt.Errorf("world udp listener %s: %w", addr, err)
			}
		}()
	}

	if !*disableLobby {
		for _, addr := range strings.Split(*lobbyTCPAddrs, ",") {
			addr = strings.TrimSpace(addr)
			if addr == "" {
				continue
			}
			wg.Add(1)
			go func() {
				defer wg.Done()
				if err := (&lobby.Server{
					Addr:                             addr,
					AckMode:                          *lobbyAckMode,
					PostAuthRecords:                  postAuthRecords,
					PushMode:                         *lobbyPushMode,
					PushHex:                          *lobbyPushHex,
					ReadyID:                          *lobbyReadyID,
					HoldCharacterListTask:            *lobbyHoldChar,
					CharacterListTaskCompletionLimit: *lobbyCharLimit,
				}).ListenAndServe(ctx); err != nil {
					errs <- fmt.Errorf("lobby listener %s: %w", addr, err)
				}
			}()
		}
	}

	if !*disableBAP {
		bapReplayCoordinator := bap.NewReplayCoordinator()
		for _, addr := range strings.Split(*bapTCPAddrs, ",") {
			addr = strings.TrimSpace(addr)
			if addr == "" {
				continue
			}
			wg.Add(1)
			go func() {
				defer wg.Done()
				if err := (&bap.Server{
					Addr:                                   addr,
					PushMode:                               *bapPushMode,
					PushHex:                                *bapPushHex,
					PushTrigger:                            *bapPushTrigger,
					PushStartDelay:                         *bapPushStartDelay,
					PushDelay:                              *bapPushDelay,
					PushDelays:                             *bapPushDelays,
					PushCadence:                            *bapPushCadence,
					PushRewriteSelectedAccountToken:        *bapPushRewriteSAToken,
					ZeroAResponse:                          *bap0AResponse,
					ZeroATrigger:                           *bap0ATrigger,
					ZeroADelay:                             *bap0ADelay,
					ZeroAOrder:                             *bap0AOrder,
					ReplayCapture:                          *bapReplayCapture,
					ReplayActivityCapture:                  *bapReplayActivityCapture,
					ReplayActivityConnection:               *bapReplayActivityConnection,
					ReplayActivityEndpoint:                 *bapReplayActivity,
					ReplayPeerUDPEndpoint:                  *bapReplayPeerUDP,
					ReplayActivityStateUDPEndpoint:         *bapReplayActivityStateUDP,
					ReplayForceAfterKeepalive:              *bapReplayForceKA,
					ReplayForceAfterKeepalives:             bapReplayForceAfterKeepalives,
					ReplayForceServerOnly:                  *bapReplayServerOnly,
					ReplayPrimeActivityClear:               *bapReplayPrimeAct,
					ReplayActivityPacing:                   *bapReplayPaceAct,
					ReplayActivityPacingMax:                *bapReplayPaceMax,
					ReplaySelectedAccountJoinResponseDelay: *bapReplaySAJoinDelay,
					ReplaySelectedAccountFinalStatusDelay:  *bapReplaySAFinalStatusDelay,
					ReplaySelectedAccountJoinResponseGateFile:                       *bapReplaySAJoinGate,
					ReplaySelectedAccountActivityPrepReadyFile:                      *bapReplaySAActivityPrepReadyFile,
					ReplayEndpointLaunchTailDelay:                                   *bapReplayEndpointTail,
					ReplayEndpointLaunchTailSkip:                                    *bapReplayEndpointTailSkip,
					ReplayEndpointLaunchTailLimit:                                   *bapReplayEndpointTailLim,
					ReplayLaunchSubtypeDelay:                                        *bapReplayLaunchDelay,
					ReplayPreferNoPeerChallenge:                                     *bapReplayPreferNoPeer1C,
					ReplayPreserveZeroActivityToken:                                 *bapReplayPreserveActToken,
					ReplaySuppressActivityPromotion:                                 *bapReplayNoPromoteAct,
					ReplaySuppressStatusPromotion:                                   *bapReplayNoPromoteStatus,
					ReplaySuppressLaunchPromotion:                                   *bapReplayNoPromoteLaunch,
					ReplaySuppressLaunchSkipped:                                     *bapReplayNoLaunchSkipped,
					ReplayPreservePreActivityLaunchRecords:                          *bapReplayPreservePreActivityLaunchRecords,
					ReplaySelectedAccountAllow25To23:                                *bapReplaySAAllow25To23,
					ReplaySelectedAccountAllow25Across24To15:                        *bapReplaySAAllow25Across24To15,
					ReplaySelectedAccountAllow25Across24To15AfterSeen15:             *bapReplaySAAllow25Across24To15AfterSeen15,
					ReplaySelectedAccount25CrossContinuationExchangeLimit:           *bapReplaySA25CrossContinuationExchangeLimit,
					ReplaySelectedAccountSynthetic2FStatus:                          *bapReplaySASynthetic2FStatus,
					ReplaySelectedAccountAllowPost2F:                                *bapReplaySAAllowPost2F,
					ReplaySelectedAccountAllowPost25:                                *bapReplaySAAllowPost25,
					ReplaySelectedAccountPost25PollFullContinuation:                 *bapReplaySAPost25FullContinuation,
					ReplaySelectedAccountPost25PollBurstContinuation:                *bapReplaySAPost25BurstContinuation,
					ReplaySelectedAccountPost25PollExactOnly:                        *bapReplaySAPost25ExactOnly,
					ReplaySelectedAccountPost25PollStatusOnly:                       *bapReplaySAPost25StatusOnly,
					ReplaySelectedAccountStatusOnPreservedNonStatus15Polls:          *bapReplaySAStatusOnPreservedNonStatus15Polls,
					ReplaySelectedAccountStrict06ResponseBurstMatch:                 *bapReplaySAStrict06ResponseBurstMatch,
					ReplayActivitySelectedAccountAllowPost25:                        *bapReplayActSAAllowPost25,
					ReplayActivitySelectedAccountPost25PollFullContinuation:         *bapReplayActSAPost25FullContinuation,
					ReplayActivitySelectedAccountPost25PollBurstContinuation:        *bapReplayActSAPost25BurstContinuation,
					ReplayActivitySelectedAccountPost25PollExactOnly:                *bapReplayActSAPost25ExactOnly,
					ReplayActivitySelectedAccountPost25PollStatusOnly:               *bapReplayActSAPost25StatusOnly,
					ReplayActivitySelectedAccountStatusOnPreservedNonStatus15Polls:  *bapReplayActSAStatusOnPreservedNonStatus15Polls,
					ReplayActivitySelectedAccountStrict06ResponseBurstMatch:         *bapReplayActSAStrict06ResponseBurstMatch,
					ReplayActivitySelectedAccountReleaseResponding24AfterPolls:      *bapReplayActSAReleaseResponding24AfterPolls,
					ReplayActivitySelectedAccountReleaseResponding25AfterPolls:      *bapReplayActSAReleaseResponding25AfterPolls,
					ReplayActivitySelectedAccountReleaseNoResponse24AfterPolls:      *bapReplayActSAReleaseNoResponse24AfterPolls,
					ReplaySelectedAccountReleaseNonStatus06AfterPolls:               *bapReplaySAReleaseNonStatus06AfterPolls,
					ReplayActivitySelectedAccountReleaseNonStatus06AfterPolls:       *bapReplayActSAReleaseNonStatus06AfterPolls,
					ReplaySelectedAccountReleaseNonStatus15AfterPolls:               *bapReplaySAReleaseNonStatus15AfterPolls,
					ReplayActivitySelectedAccountReleaseNonStatus15AfterPolls:       *bapReplayActSAReleaseNonStatus15AfterPolls,
					ReplaySelectedAccountReleaseNonStatus15ToLiveAfterPolls:         *bapReplaySAReleaseNonStatus15ToLiveAfterPolls,
					ReplayActivitySelectedAccountReleaseNonStatus15ToLiveAfterPolls: *bapReplayActSAReleaseNonStatus15ToLiveAfterPolls,
					ReplaySelectedAccountReleaseTerminal15AfterPolls:                *bapReplaySAReleaseTerminal15AfterPolls,
					ReplayActivitySelectedAccountReleaseTerminal15AfterPolls:        *bapReplayActSAReleaseTerminal15AfterPolls,
					ReplaySelectedAccountPreferPost30Polls:                          *bapReplaySAPreferPost30Polls,
					ReplaySelectedAccountPost30NoResponse25:                         *bapReplaySAPost30NoResponse25,
					ReplaySelectedAccountPromotePostProbe25:                         *bapReplaySAPromotePostProbe25,
					ReplaySelectedAccountPromotePostProbe15:                         *bapReplaySAPromotePostProbe15,
					ReplaySelectedAccountAllow15As30:                                *bapReplaySAAllow15As30,
					ReplaySelectedAccountAllow15As11:                                *bapReplaySAAllow15As11,
					ReplaySelectedAccountAllow0FAs30:                                *bapReplaySAAllow0FAs30,
					ReplaySelectedAccountDeferShort15At24:                           *bapReplaySADeferShort15At24,
					ReplaySelectedAccountPromotePost15Skipped24Response:             *bapReplaySAPromotePost15Skipped24,
					ReplaySelectedAccountPostTail12Delay:                            *bapReplaySAPostTail12Delay,
					ReplaySelectedAccountDropFirst25:                                *bapReplaySADropFirst25,
					ReplaySelectedAccountProbeMode:                                  *bapReplaySAProbeMode,
					ReplayActivitySelectedAccountProbeMode:                          *bapReplayActSAProbeMode,
					ReplaySelectedAccountRewriteMode:                                *bapReplaySARewrite,
					ReplaySelectedAccount30StatusRewriteMode:                        *bapReplaySA30StatusRewrite,
					ReplaySelectedAccountTerminal:                                   *bapReplayTerminalMode,
					ReplayActivitySelectedTerminal:                                  *bapReplayActTerminalMode,
					ReplayActivityAuthorityOverride:                                 strings.TrimSpace(*bapReplayActivityAuthorityOverride),
					ReplayDemoVaultGjallarhorn:                                      *bapDemoVaultGjallarhorn,
					ReplayDemoVaultGjallarhornIncidentOrdinal:                       *bapDemoVaultGjallarhornOrdinal,
					ReplayDemoVaultItemKindOverride:                                 uint16(*bapDemoVaultItemKind),
					ReplayDemoCharacterItemTargetKey:                                *bapDemoCharacterItemTargetKey,
					ReplayDemoCharacterItemSourceKind:                               uint16(*bapDemoCharacterItemSourceKind),
					ReplayDemoCharacterItemKindOverride:                             uint16(*bapDemoCharacterItemKind),
					ReplayDemoCharacterItemRewriteMode:                              *bapDemoCharacterItemRewriteMode,
					ReplayCoordinator:                                               bapReplayCoordinator,
					Tracer:                                                          bapTracer,
				}).ListenAndServe(ctx); err != nil {
					errs <- fmt.Errorf("bap listener %s: %w", addr, err)
				}
			}()
		}
	}

	select {
	case <-ctx.Done():
		logger.Info("shutdown requested")
	case err := <-errs:
		logger.Error("server failed", "err", err)
		stop()
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for _, srv := range servers {
		_ = srv.Shutdown(shutdownCtx)
	}
	wg.Wait()
}

func defaultPackageDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return home + "/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/packages"
}

func advertisedBAPEndpoint(advertise, listenAddrs string) (net.IP, uint16, error) {
	endpoint := strings.TrimSpace(advertise)
	if endpoint == "" {
		for _, addr := range strings.Split(listenAddrs, ",") {
			addr = strings.TrimSpace(addr)
			if addr != "" {
				endpoint = addr
				break
			}
		}
	}
	if endpoint == "" {
		return nil, 0, nil
	}

	host, portText, err := net.SplitHostPort(endpoint)
	if err != nil {
		return nil, 0, err
	}
	if host == "" || host == "0.0.0.0" || host == "::" || host == "[::]" {
		host = "127.0.0.1"
	}
	if strings.EqualFold(host, "localhost") {
		host = "127.0.0.1"
	}

	ip := net.ParseIP(host).To4()
	if ip == nil {
		return nil, 0, fmt.Errorf("BAP advertised host %q is not an IPv4 address", host)
	}
	port, err := strconv.ParseUint(portText, 10, 16)
	if err != nil {
		return nil, 0, err
	}
	return ip, uint16(port), nil
}

func parsePositiveIntList(text string) ([]int, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, nil
	}

	var out []int
	for _, part := range strings.Split(text, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		value, err := strconv.Atoi(part)
		if err != nil || value <= 0 {
			return nil, fmt.Errorf("expected positive integer, got %q", part)
		}
		out = append(out, value)
	}
	return out, nil
}

func loadOrGenerateCertificate(certFile, keyFile string) (tls.Certificate, error) {
	if certFile != "" || keyFile != "" {
		if certFile == "" || keyFile == "" {
			return tls.Certificate{}, fmt.Errorf("-cert and -key must be provided together")
		}
		return tls.LoadX509KeyPair(certFile, keyFile)
	}

	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return tls.Certificate{}, err
	}

	serialLimit := new(big.Int).Lsh(big.NewInt(1), 128)
	serial, err := rand.Int(rand.Reader, serialLimit)
	if err != nil {
		return tls.Certificate{}, err
	}

	tmpl := x509.Certificate{
		SerialNumber: serial,
		Subject: pkix.Name{
			CommonName: "d1-local-private-server",
		},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(365 * 24 * time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		DNSNames: []string{
			"localhost",
			"*.deadorbit.net",
			"*.signon.deadorbit.net",
			"*.demonware.net",
			"*.bungie.net",
			"*.gravityshavings.net",
			"*.signon.gravityshavings.net",
		},
		IPAddresses: []net.IP{net.ParseIP("127.0.0.1")},
	}

	der, err := x509.CreateCertificate(rand.Reader, &tmpl, &tmpl, &priv.PublicKey, priv)
	if err != nil {
		return tls.Certificate{}, err
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyBytes := x509.MarshalPKCS1PrivateKey(priv)
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: keyBytes})

	cert, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil {
		return tls.Certificate{}, err
	}
	cert.Leaf, _ = x509.ParseCertificate(der)
	return cert, nil
}

func listenHTTPWithOptionalCleartext(addr string, tlsConfig *tls.Config, allowCleartext bool, logger *slog.Logger) (net.Listener, error) {
	if !allowCleartext {
		return tls.Listen("tcp", addr, tlsConfig)
	}

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, err
	}
	return &mixedHTTPListener{
		Listener:  ln,
		tlsConfig: tlsConfig,
		logger:    logger,
	}, nil
}

type mixedHTTPListener struct {
	net.Listener
	tlsConfig *tls.Config
	logger    *slog.Logger
}

func (l *mixedHTTPListener) Accept() (net.Conn, error) {
	for {
		conn, err := l.Listener.Accept()
		if err != nil {
			return nil, err
		}
		wrapped, err := l.wrap(conn)
		if err != nil {
			l.logger.Debug("closing unreadable mixed HTTP connection", "remote", conn.RemoteAddr().String(), "err", err)
			_ = conn.Close()
			continue
		}
		return wrapped, nil
	}
}

func (l *mixedHTTPListener) wrap(conn net.Conn) (net.Conn, error) {
	reader := bufio.NewReader(conn)
	first, err := reader.Peek(1)
	if err != nil {
		return nil, err
	}

	buffered := &bufferedConn{
		Conn:   conn,
		reader: reader,
	}
	if first[0] == 0x16 {
		l.logger.Debug("accepted TLS on mixed HTTP listener", "remote", conn.RemoteAddr().String())
		return tls.Server(buffered, l.tlsConfig), nil
	}

	l.logger.Warn("accepted cleartext HTTP on HTTPS listener", "remote", conn.RemoteAddr().String())
	return buffered, nil
}

type bufferedConn struct {
	net.Conn
	reader *bufio.Reader
}

func (c *bufferedConn) Read(p []byte) (int, error) {
	return c.reader.Read(p)
}
