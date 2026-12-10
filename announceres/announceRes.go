// Package announceres holds the struct for the data returned by the http/udp tracker.
package announceres

import (
	"net"
	"time"
)

type AnnounceRes struct {
	Leechers uint32
	Seeders  uint32
	Interval time.Duration
	Peers    []net.TCPAddr
}
