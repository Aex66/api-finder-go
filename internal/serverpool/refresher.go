package serverpool

import (
	"log"
	"sync"
	"time"

	"api-finder-go/internal/roblox"
)

// Refresher lanza workers que piden servidores a Roblox (y opcionalmente a scrapers) y los fusionan en el pool.
type Refresher struct {
	pool         *Pool
	client       *roblox.Client
	scraperURLs  []string // URLs de scrapers (ej. Railway); si no está vacío, se consultan en paralelo
	workers      int
	interval     time.Duration
	pruneEvery   time.Duration
	stop         chan struct{}
	wg           sync.WaitGroup
	mu           sync.Mutex
	lastRefresh  time.Time
}

// NewRefresher crea un refresher. workers = número de gorutinas que fetchean; interval = pausa entre fetches por worker.
// scraperURLs: si no es nil ni vacío, en cada ciclo también se consultan estos endpoints y se hace merge al pool.
func NewRefresher(pool *Pool, client *roblox.Client, scraperURLs []string, workers int, interval, pruneEvery time.Duration) *Refresher {
	if workers < 1 {
		workers = 1
	}
	if interval <= 0 {
		interval = 30 * time.Second
	}
	if pruneEvery <= 0 {
		pruneEvery = 90 * time.Second
	}
	return &Refresher{
		pool:        pool,
		client:      client,
		scraperURLs: scraperURLs,
		workers:     workers,
		interval:    interval,
		pruneEvery:  pruneEvery,
		stop:        make(chan struct{}),
	}
}

// Start inicia los workers y la gorutina de prune. No bloquea.
func (r *Refresher) Start() {
	for i := 0; i < r.workers; i++ {
		r.wg.Add(1)
		go r.runWorker(i)
	}
	r.wg.Add(1)
	go r.runPrune()
	log.Printf("[getserver] refresher started: %d workers, interval %v, prune %v", r.workers, r.interval, r.pruneEvery)
}

// Stop detiene todos los workers y la gorutina de prune.
func (r *Refresher) Stop() {
	close(r.stop)
	r.wg.Wait()
}

func (r *Refresher) runWorker(id int) {
	defer r.wg.Done()
	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()
	// Primer fetch inmediato
	r.fetchOnce(id)
	for {
		select {
		case <-r.stop:
			return
		case <-ticker.C:
			r.fetchOnce(id)
		}
	}
}

func (r *Refresher) fetchOnce(workerID int) {
	// 1) API de Roblox directa
	err := r.client.FetchAll(func(entries []roblox.ServerEntry) bool {
		r.pool.Merge(entries)
		return true
	})
	if err != nil {
		log.Printf("[getserver] worker %d fetch error: %v", workerID, err)
	}
	// 2) Scrapers (en paralelo entre sí); combinan hasta 150*N servidores sin tocar la API de Roblox
	if len(r.scraperURLs) > 0 {
		scraperEntries := roblox.FetchScrapersWithLog(r.scraperURLs, func(url string, err error) {
			log.Printf("[getserver] worker %d scraper %s: %v", workerID, url, err)
		})
		if len(scraperEntries) > 0 {
			r.pool.Merge(scraperEntries)
		}
	}
	r.mu.Lock()
	r.lastRefresh = time.Now()
	r.mu.Unlock()
	log.Printf("[getserver] worker %d merged servers, pool size: %d", workerID, r.pool.Len())
}

func (r *Refresher) runPrune() {
	defer r.wg.Done()
	ticker := time.NewTicker(r.pruneEvery)
	defer ticker.Stop()
	for {
		select {
		case <-r.stop:
			return
		case <-ticker.C:
			before := r.pool.Len()
			r.pool.PruneStale()
			after := r.pool.Len()
			if before != after {
				log.Printf("[getserver] pruned stale servers: %d -> %d", before, after)
			}
		}
	}
}

// RefresherStats contiene datos para el endpoint /stats.
type RefresherStats struct {
	LastRefresh     time.Time
	Interval        time.Duration
	Workers         int
	PruneEvery      time.Duration
	NextRefreshIn   time.Duration // aproximado: tiempo hasta el próximo refresh de un worker
}

// Stats devuelve el estado actual del refresher para estadísticas.
func (r *Refresher) Stats() RefresherStats {
	r.mu.Lock()
	last := r.lastRefresh
	r.mu.Unlock()
	nextIn := time.Duration(0)
	if !last.IsZero() {
		elapsed := time.Since(last)
		if elapsed < r.interval {
			nextIn = r.interval - elapsed
		}
	}
	return RefresherStats{
		LastRefresh:   last,
		Interval:      r.interval,
		Workers:       r.workers,
		PruneEvery:    r.pruneEvery,
		NextRefreshIn: nextIn,
	}
}
