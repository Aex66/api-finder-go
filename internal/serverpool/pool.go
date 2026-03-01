package serverpool

import (
	"sort"
	"sync"
	"time"

	"api-finder-go/internal/roblox"
)

// Server es un servidor en el pool con datos para ordenar y expirar.
type Server struct {
	ID         string
	Playing    int
	MaxPlayers int
	LastSeen   time.Time
}

// Pool mantiene servidores disponibles ordenados por jugadores (desc), no full, con TTL.
type Pool struct {
	mu            sync.RWMutex
	servers       []*Server
	byID          map[string]*Server
	fullThreshold float64 // 1.0 = 100% full; consideramos "full" si playing >= maxPlayers*fullThreshold
	staleAfter    time.Duration
}

// New crea un pool. fullThreshold en [0,1]: si playing >= maxPlayers*fullThreshold se considera lleno (no se añade).
// staleAfter: servidores no vistos en este tiempo se eliminan.
func New(fullThreshold float64, staleAfter time.Duration) *Pool {
	if fullThreshold <= 0 || fullThreshold > 1 {
		fullThreshold = 0.99
	}
	if staleAfter <= 0 {
		staleAfter = 3 * time.Minute
	}
	return &Pool{
		servers:       make([]*Server, 0, 1024),
		byID:          make(map[string]*Server),
		fullThreshold: fullThreshold,
		staleAfter:    staleAfter,
	}
}

// isFull devuelve true si el servidor se considera lleno (no lo añadimos al pool).
func (p *Pool) isFull(playing, maxPlayers int) bool {
	if maxPlayers <= 0 {
		return true
	}
	return float64(playing) >= p.fullThreshold*float64(maxPlayers)
}

// Merge incorpora entradas de la API: actualiza por ID o añade si no está. Ordena por Playing desc.
func (p *Pool) Merge(entries []roblox.ServerEntry) {
	p.mu.Lock()
	defer p.mu.Unlock()
	now := time.Now()
	for _, e := range entries {
		if e.ID == "" || p.isFull(e.Playing, e.MaxPlayers) {
			continue
		}
		if s, ok := p.byID[e.ID]; ok {
			s.Playing = e.Playing
			s.MaxPlayers = e.MaxPlayers
			s.LastSeen = now
			continue
		}
		s := &Server{ID: e.ID, Playing: e.Playing, MaxPlayers: e.MaxPlayers, LastSeen: now}
		p.byID[e.ID] = s
		p.servers = append(p.servers, s)
	}
	sort.Slice(p.servers, func(i, j int) bool {
		return p.servers[i].Playing > p.servers[j].Playing
	})
}

// Get devuelve el job id del mejor servidor (más jugadores, no full) y lo quita del pool.
// lastSeen es cuándo se vio por última vez ese servidor (para debug).
// ok false si el pool está vacío.
func (p *Pool) Get() (jobID string, lastSeen time.Time, ok bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.servers) == 0 {
		return "", time.Time{}, false
	}
	s := p.servers[0]
	p.servers = p.servers[1:]
	delete(p.byID, s.ID)
	return s.ID, s.LastSeen, true
}

// Len devuelve cuántos servidores hay en el pool.
func (p *Pool) Len() int {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return len(p.servers)
}

// StaleAfter devuelve el TTL de los servidores (no vistos durante este tiempo se eliminan).
func (p *Pool) StaleAfter() time.Duration {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.staleAfter
}

// PruneStale elimina servidores no vistos desde hace más de staleAfter.
func (p *Pool) PruneStale() {
	p.mu.Lock()
	defer p.mu.Unlock()
	cutoff := time.Now().Add(-p.staleAfter)
	newSlice := p.servers[:0]
	for _, s := range p.servers {
		if s.LastSeen.After(cutoff) {
			newSlice = append(newSlice, s)
		} else {
			delete(p.byID, s.ID)
		}
	}
	p.servers = newSlice
}
