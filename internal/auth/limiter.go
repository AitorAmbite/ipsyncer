package auth

import (
	"sync"
	"time"
)

const (
	attemptLimit = 5
	window       = 15 * time.Minute
)

type attemptWindow struct {
	end   time.Time
	count int
}

type Limiter struct {
	mu    sync.Mutex
	peers map[string]*attemptWindow
	sweep time.Time
}

func NewLimiter() *Limiter {
	return &Limiter{peers: make(map[string]*attemptWindow)}
}

// Start reserves an attempt before password hashing so concurrent requests also
// respect the limit. Call finish with true only for invalid credentials.
func (l *Limiter) Start(peer string, now time.Time) (finish func(bool), retry time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !now.Before(l.sweep) {
		for key, entry := range l.peers {
			if !now.Before(entry.end) {
				delete(l.peers, key)
			}
		}
		l.sweep = now.Add(window)
	}
	entry := l.peers[peer]
	if entry == nil || !now.Before(entry.end) {
		entry = &attemptWindow{end: now.Add(window)}
		l.peers[peer] = entry
	}
	if entry.count >= attemptLimit {
		return nil, entry.end.Sub(now)
	}
	entry.count++
	return func(failed bool) {
		if !failed {
			l.mu.Lock()
			entry.count--
			if entry.count == 0 && l.peers[peer] == entry {
				delete(l.peers, peer)
			}
			l.mu.Unlock()
		}
	}, 0
}
