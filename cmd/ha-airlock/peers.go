// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"context"
	"log/slog"
	"net"
	"net/netip"
	"slices"
	"time"
)

// peerListener hands on the connections of the given peers and closes every
// other as it is accepted: nothing such a peer sends is read, and it holds
// neither a goroutine nor memory of the server.
type peerListener struct {
	net.Listener
	allowed []netip.Addr
	refused func(peer netip.Addr)
}

// Accept returns the next connection of an allowed peer.
func (l *peerListener) Accept() (net.Conn, error) {
	for {
		conn, err := l.Listener.Accept()
		if err != nil {
			return nil, err //nolint:wrapcheck // the server reads the listener's own error
		}
		peer, ok := isPeer(conn.RemoteAddr().String(), l.allowed)
		if ok {
			return conn, nil
		}
		// Said before it is closed: whoever sees the end finds the line.
		l.refused(peer)
		_ = conn.Close()
	}
}

// isPeer reads a connection's remote address and says whether it is one of
// the given ones.
func isPeer(remote string, allowed []netip.Addr) (netip.Addr, bool) {
	addrPort, err := netip.ParseAddrPort(remote)
	if err != nil {
		return netip.Addr{}, false
	}
	peer := addrPort.Addr().Unmap()
	return peer, slices.Contains(allowed, peer)
}

// refusedPeer is what the budget of the lines on refused peers is kept for:
// one for all of them.
var refusedPeer = answered{path: "sidebar connection"}

// logRefusedPeers writes a line for a connection to the sidebar listener that
// was refused, within the bound of the public listener's lines. It names the
// peer's address and nothing else: nothing was read.
func logRefusedPeers(ctx context.Context, now func() time.Time, logger *slog.Logger) func(netip.Addr) {
	budget := &lineBudget{now: now, spent: map[answered]*lineWindow{}}
	return func(peer netip.Addr) {
		write, last, dropped := budget.take(refusedPeer)
		if dropped > 0 {
			logger.WarnContext(ctx, "refused sidebar connections were not logged", slog.Int("count", dropped))
		}
		if !write {
			return
		}
		logger.WarnContext(ctx, "sidebar connection from a peer that is not the Supervisor", slog.String("peer", peer.String()))
		if last {
			logger.WarnContext(ctx, "further refused sidebar connections are not logged for now", slog.Duration("within", publicLogWindow))
		}
	}
}
