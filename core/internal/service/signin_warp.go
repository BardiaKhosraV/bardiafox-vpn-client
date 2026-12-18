package service

import (
	"context"
	"net/http"
	"sync/atomic"

	"github.com/armanlife/arman-vpn-client/core/internal/logx"
	"github.com/armanlife/arman-vpn-client/core/internal/warp"
)

// signInWarp is set while the app asked for its sign-in (the form or the
// browser page) to reach Mozilla through WARP, whatever network.warp_enabled
// says: on a TV the user wants WARP for signing in, and the setting is the
// app's own. warpRoute and configureAPIRelay treat it like a wanted WARP.
var signInWarp atomic.Bool

// signInWarpStarted is whether this sign-in is what brought WARP up, so
// releasing it takes WARP down again only then.
var signInWarpStarted atomic.Bool

// acquireSignInWarp brings WARP up for a sign-in and routes the control
// plane (and with it the sign-in proxy) through it. False when WARP did not
// come up (not in this build, no tunnel in time): the sign-in then goes
// directly, as it did before.
func (d *Daemon) acquireSignInWarp(ctx context.Context) bool {
	if !warp.Available() {
		logx.Warn("sign-in through WARP asked for, but the WARP engine is not part of this build")
		return false
	}
	signInWarp.Store(true)
	n := d.config().Network
	if warpActive.Load() {
		// Already carrying the connections: the route is in place.
		return true
	}
	if !d.useWarp(ctx, n) {
		signInWarp.Store(false)
		return false
	}
	signInWarpStarted.Store(true)
	logx.Info("WARP: the sign-in goes through WARP")
	return true
}

// releaseSignInWarp ends acquireSignInWarp: the sign-in is over. WARP goes
// down again unless something else wants it.
func (d *Daemon) releaseSignInWarp() {
	if !signInWarp.Swap(false) {
		return
	}
	n := d.config().Network
	if signInWarpStarted.Swap(false) && !warpWanted(n) && !warpOnly(n) {
		dropWarp(n)
		return
	}
	if err := configureAPIRelay(n); err != nil {
		logx.Warn("WARP: leaving the sign-in route failed err=%s", logx.Err(err))
	}
}

// handleSignInWarpOpen routes the form sign-in through WARP.
func (s *dashboardServer) handleSignInWarpOpen(w http.ResponseWriter, r *http.Request) {
	if !s.d.hasLocalToken(r) {
		writeError(w, http.StatusForbidden, "only the app on this device can use the sign-in route")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"warp": s.d.acquireSignInWarp(r.Context())})
}

// handleSignInWarpClose ends it.
func (s *dashboardServer) handleSignInWarpClose(w http.ResponseWriter, r *http.Request) {
	if !s.d.hasLocalToken(r) {
		writeError(w, http.StatusForbidden, "only the app on this device can use the sign-in route")
		return
	}
	s.d.releaseSignInWarp()
	writeJSON(w, http.StatusOK, map[string]bool{"closed": true})
}
