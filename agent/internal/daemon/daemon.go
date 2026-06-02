package daemon

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/Deepakraj889/jarvis/agent/internal/config"
	"github.com/Deepakraj889/jarvis/agent/internal/eventbus"
)

type State int

const (
	StateStopped State = iota
	StateStarting
	StateRunning
	StateStopping
	StateDegraded
)

func (s State) String() string {
	switch s {
	case StateStopped:
		return "stopped"
	case StateStarting:
		return "starting"
	case StateRunning:
		return "running"
	case StateStopping:
		return "stopping"
	case StateDegraded:
		return "degraded"
	default:
		return "unknown"
	}
}

type CellState int

const (
	CellStopped CellState = iota
	CellRunning
	CellFailed
	CellDegraded
)

type FailureType int

const (
	FailureCrash FailureType = iota
	FailureHang
	FailureOOM
	FailureDataCorruption
	FailureNetwork
)

type DegradeAction int

const (
	ActionRestart DegradeAction = iota
	ActionReduce
	ActionCripple
	ActionNotify
)

type Cell struct {
	Name         string
	State        CellState
	HealthFn     func() bool
	StartFn      func() error
	StopFn       func() error
	RestartCount int
	lastRestart  time.Time
	mu           sync.Mutex
}

type Supervisor struct {
	mu          sync.RWMutex
	cells       map[string]*Cell
	backoffBase time.Duration
	backoffMax  time.Duration
}

type WALEntry struct {
	Timestamp time.Time `json:"ts"`
	CellName  string    `json:"cell"`
	FromState CellState `json:"from"`
	ToState   CellState `json:"to"`
	Failed    bool      `json:"failed"`
}

type WAL struct {
	mu      sync.Mutex
	path    string
	entries []WALEntry
}

type Watchdog struct {
	l1Ticker *time.Ticker
	l2Ticker *time.Ticker
	l3Ticker *time.Ticker
	stopCh   chan struct{}
	wg       sync.WaitGroup
}

type ResourceGovernor struct {
	maxGoroutines int
	maxMemoryMB   int64
	degraded      atomic.Bool
}

type DegradationMatrix struct {
	mu    sync.RWMutex
	rules map[string]map[FailureType]DegradeAction
}

type Daemon struct {
	mu            sync.RWMutex
	state         State
	cfg           *config.Config
	bus           eventbus.Bus
	pidPath       string
	cancel        context.CancelFunc
	wg            sync.WaitGroup
	supervisor    *Supervisor
	watchdog      *Watchdog
	governor      *ResourceGovernor
	wal           *WAL
	degradeMatrix *DegradationMatrix
}

func New(cfg *config.Config) *Daemon {
	d := &Daemon{
		state:   StateStopped,
		cfg:     cfg,
		pidPath: cfg.StoragePath + "/jarvis.pid",
	}
	d.supervisor = newSupervisor()
	d.watchdog = newWatchdog()
	d.governor = newResourceGovernor(5000, 512)
	d.wal = newWAL(cfg.StoragePath + "/wal.jsonl")
	d.degradeMatrix = defaultDegradationMatrix()
	return d
}

func newSupervisor() *Supervisor {
	return &Supervisor{
		cells:       make(map[string]*Cell),
		backoffBase: 1 * time.Second,
		backoffMax:  30 * time.Second,
	}
}

func (s *Supervisor) Register(cell *Cell) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cells[cell.Name] = cell
}

func (s *Supervisor) StartAll() {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, cell := range s.cells {
		cell := cell
		go s.startCell(cell)
	}
}

func (s *Supervisor) startCell(cell *Cell) {
	cell.mu.Lock()
	if cell.State != CellStopped {
		cell.mu.Unlock()
		return
	}
	cell.State = CellRunning
	cell.mu.Unlock()

	if cell.StartFn != nil {
		if err := cell.StartFn(); err != nil {
			log.Printf("cell %s start failed: %v", cell.Name, err)
			cell.mu.Lock()
			cell.State = CellFailed
			cell.mu.Unlock()
		}
	}
}

func (s *Supervisor) StopAll() {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, cell := range s.cells {
		cell := cell
		cell.mu.Lock()
		cell.State = CellStopped
		cell.mu.Unlock()
		if cell.StopFn != nil {
			cell.StopFn()
		}
	}
}

func (s *Supervisor) AutoRestart(name string) {
	cell, ok := s.cells[name]
	if !ok {
		return
	}

	cell.mu.Lock()
	if cell.State != CellFailed {
		cell.mu.Unlock()
		return
	}
	backoff := s.backoffBase * (1 << min(cell.RestartCount, 5))
	if backoff > s.backoffMax {
		backoff = s.backoffMax
	}
	cell.mu.Unlock()

	time.Sleep(backoff)

	cell.mu.Lock()
	cell.RestartCount++
	cell.State = CellRunning
	cell.lastRestart = time.Now()
	cell.mu.Unlock()

	if cell.StartFn != nil {
		if err := cell.StartFn(); err != nil {
			log.Printf("auto-restart cell %s failed (attempt %d): %v", name, cell.RestartCount, err)
			cell.mu.Lock()
			cell.State = CellFailed
			cell.mu.Unlock()
			return
		}
	}
	log.Printf("cell %s auto-restarted (attempt %d, backoff %v)", name, cell.RestartCount, backoff)
}

func (s *Supervisor) HealthCheck() map[string]bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	results := make(map[string]bool)
	for name, cell := range s.cells {
		cell.mu.Lock()
		if cell.State == CellRunning && cell.HealthFn != nil {
			results[name] = cell.HealthFn()
		} else {
			results[name] = cell.State == CellRunning
		}
		cell.mu.Unlock()
	}
	return results
}

func (s *Supervisor) ListFailed() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var failed []string
	for name, cell := range s.cells {
		cell.mu.Lock()
		if cell.State == CellFailed {
			failed = append(failed, name)
		}
		cell.mu.Unlock()
	}
	return failed
}

func newWatchdog() *Watchdog {
	return &Watchdog{
		l1Ticker: time.NewTicker(30 * time.Second),
		l2Ticker: time.NewTicker(60 * time.Second),
		l3Ticker: time.NewTicker(5 * time.Minute),
		stopCh:   make(chan struct{}),
	}
}

func (w *Watchdog) Start(d *Daemon) {
	w.wg.Add(3)
	go w.l1Loop(d)
	go w.l2Loop(d)
	go w.l3Loop(d)
}

func (w *Watchdog) Stop() {
	close(w.stopCh)
	w.wg.Wait()
}

func (w *Watchdog) l1Loop(d *Daemon) {
	defer w.wg.Done()
	defer w.l1Ticker.Stop()
	for {
		select {
		case <-w.l1Ticker.C:
			d.mu.RLock()
			bus := d.bus
			d.mu.RUnlock()
			if bus != nil {
				dlq := bus.DLQDepth()
				if dlq > 1000 {
					log.Printf("[L1] DLQ depth at %d, entering degraded state", dlq)
					d.mu.Lock()
					if d.state == StateRunning {
						d.state = StateDegraded
					}
					d.mu.Unlock()
				}
			}
		case <-w.stopCh:
			return
		}
	}
}

func (w *Watchdog) l2Loop(d *Daemon) {
	defer w.wg.Done()
	defer w.l2Ticker.Stop()
	for {
		select {
		case <-w.l2Ticker.C:
			results := d.supervisor.HealthCheck()
			for name, ok := range results {
				if !ok {
					log.Printf("[L2] cell %s unhealthy", name)
				}
			}
		case <-w.stopCh:
			return
		}
	}
}

func (w *Watchdog) l3Loop(d *Daemon) {
	defer w.wg.Done()
	defer w.l3Ticker.Stop()
	for {
		select {
		case <-w.l3Ticker.C:
			log.Println("[L3] starting full health audit")
			results := d.supervisor.HealthCheck()
			failed := d.supervisor.ListFailed()
			for name, ok := range results {
				if !ok {
					log.Printf("[L3] cell %s unhealthy, scheduling auto-restart", name)
				}
			}
			for _, name := range failed {
				go d.supervisor.AutoRestart(name)
			}
		case <-w.stopCh:
			return
		}
	}
}

func newResourceGovernor(maxGoroutines int, maxMemoryMB int64) *ResourceGovernor {
	return &ResourceGovernor{
		maxGoroutines: maxGoroutines,
		maxMemoryMB:   maxMemoryMB,
	}
}

func (g *ResourceGovernor) Check() {
	gNum := runtime.NumGoroutine()
	if gNum > g.maxGoroutines {
		g.degraded.Store(true)
		log.Printf("[resource] goroutine count %d exceeds limit %d, degraded", gNum, g.maxGoroutines)
		return
	}
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)
	memMB := int64(memStats.Alloc) / 1024 / 1024
	if memMB > g.maxMemoryMB {
		g.degraded.Store(true)
		log.Printf("[resource] memory %dMB exceeds limit %dMB, degraded", memMB, g.maxMemoryMB)
		return
	}
	g.degraded.Store(false)
}

func (g *ResourceGovernor) IsDegraded() bool {
	return g.degraded.Load()
}

func newWAL(path string) *WAL {
	w := &WAL{path: path}
	data, err := os.ReadFile(path)
	if err != nil {
		return w
	}
	lines := splitLines(string(data))
	for _, line := range lines {
		line = trimSpace(line)
		if line == "" {
			continue
		}
		var entry WALEntry
		if json.Unmarshal([]byte(line), &entry) == nil {
			w.entries = append(w.entries, entry)
		}
	}
	return w
}

func (w *WAL) Log(entry WALEntry) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.entries = append(w.entries, entry)
	data, _ := json.Marshal(entry)
	os.MkdirAll(dir(w.path), 0700)
	f, err := os.OpenFile(w.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return
	}
	defer f.Close()
	f.Write(data)
	f.WriteString("\n")
}

func (w *WAL) Replay(applyFn func(WALEntry)) {
	w.mu.Lock()
	defer w.mu.Unlock()
	for _, entry := range w.entries {
		applyFn(entry)
	}
}

func (w *WAL) Clear() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.entries = nil
	os.Remove(w.path)
}

func defaultDegradationMatrix() *DegradationMatrix {
	dm := &DegradationMatrix{
		rules: make(map[string]map[FailureType]DegradeAction),
	}
	dm.Set("eventbus", FailureCrash, ActionRestart)
	dm.Set("eventbus", FailureHang, ActionRestart)
	dm.Set("llm", FailureNetwork, ActionReduce)
	dm.Set("llm", FailureCrash, ActionRestart)
	dm.Set("memory", FailureDataCorruption, ActionCripple)
	dm.Set("memory", FailureOOM, ActionReduce)
	dm.Set("drive", FailureCrash, ActionRestart)
	dm.Set("evolution", FailureCrash, ActionRestart)
	dm.Set("communication", FailureCrash, ActionRestart)
	dm.Set("security", FailureCrash, ActionNotify)
	dm.Set("security", FailureDataCorruption, ActionCripple)
	return dm
}

func (dm *DegradationMatrix) Set(component string, ft FailureType, action DegradeAction) {
	dm.mu.Lock()
	defer dm.mu.Unlock()
	if dm.rules[component] == nil {
		dm.rules[component] = make(map[FailureType]DegradeAction)
	}
	dm.rules[component][ft] = action
}

func (dm *DegradationMatrix) Get(component string, ft FailureType) DegradeAction {
	dm.mu.RLock()
	defer dm.mu.RUnlock()
	if m, ok := dm.rules[component]; ok {
		if a, ok := m[ft]; ok {
			return a
		}
	}
	return ActionRestart
}

func (d *Daemon) Start() error {
	d.mu.Lock()
	if d.state != StateStopped {
		d.mu.Unlock()
		return fmt.Errorf("daemon already %s", d.state)
	}
	d.state = StateStarting
	d.mu.Unlock()

	busCfg := eventbus.DefaultConfig()
	d.bus = eventbus.New(busCfg)

	d.wal.Replay(func(entry WALEntry) {
		log.Printf("[WAL] replay: cell=%s from=%d to=%d failed=%v", entry.CellName, entry.FromState, entry.ToState, entry.Failed)
	})

	ctx, cancel := context.WithCancel(context.Background())
	d.cancel = cancel

	d.wg.Add(1)
	go d.run(ctx)

	d.supervisor.StartAll()
	d.watchdog.Start(d)

	if err := d.writePID(); err != nil {
		log.Printf("warning: failed to write PID: %v", err)
	}

	d.mu.Lock()
	d.state = StateRunning
	d.mu.Unlock()

	log.Println("Jarvis daemon started")
	return nil
}

func (d *Daemon) Stop() error {
	d.mu.Lock()
	if d.state != StateRunning && d.state != StateDegraded {
		d.mu.Unlock()
		return fmt.Errorf("daemon is not running (state: %s)", d.state)
	}
	d.state = StateStopping
	d.mu.Unlock()

	d.watchdog.Stop()
	d.supervisor.StopAll()

	if d.cancel != nil {
		d.cancel()
	}

	d.wg.Wait()

	if d.bus != nil {
		d.bus.Close()
	}

	d.removePID()

	d.wal.Clear()

	d.mu.Lock()
	d.state = StateStopped
	d.mu.Unlock()

	log.Println("Jarvis daemon stopped")
	return nil
}

func (d *Daemon) Restart() error {
	if err := d.Stop(); err != nil {
		return fmt.Errorf("stop during restart: %w", err)
	}
	return d.Start()
}

func (d *Daemon) Status() State {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.state
}

func (d *Daemon) Bus() eventbus.Bus {
	return d.bus
}

func (d *Daemon) Config() *config.Config {
	return d.cfg
}

func (d *Daemon) Supervisor() *Supervisor {
	return d.supervisor
}

func (d *Daemon) Governor() *ResourceGovernor {
	return d.governor
}

func (d *Daemon) WAL() *WAL {
	return d.wal
}

func (d *Daemon) run(ctx context.Context) {
	defer d.wg.Done()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)

	resourceTicker := time.NewTicker(15 * time.Second)
	defer resourceTicker.Stop()

	for {
		select {
		case sig := <-sigCh:
			log.Printf("received signal %v, shutting down", sig)
			go func() {
				if err := d.Stop(); err != nil {
					log.Printf("error during shutdown: %v", err)
				}
			}()
			return

		case <-resourceTicker.C:
			d.governor.Check()
			if d.governor.IsDegraded() {
				d.mu.Lock()
				if d.state == StateRunning {
					d.state = StateDegraded
				}
				d.mu.Unlock()
			}

		case <-ctx.Done():
			return
		}
	}
}

func (d *Daemon) writePID() error {
	pid := os.Getpid()
	return os.WriteFile(d.pidPath, []byte(fmt.Sprintf("%d", pid)), 0644)
}

func (d *Daemon) removePID() {
	os.Remove(d.pidPath)
}

func splitLines(s string) []string {
	var lines []string
	current := ""
	for _, ch := range s {
		if ch == '\n' {
			lines = append(lines, current)
			current = ""
		} else {
			current += string(ch)
		}
	}
	if current != "" {
		lines = append(lines, current)
	}
	return lines
}

func trimSpace(s string) string {
	start := 0
	end := len(s) - 1
	for start <= end && (s[start] == ' ' || s[start] == '\t' || s[start] == '\r') {
		start++
	}
	for end >= start && (s[end] == ' ' || s[end] == '\t' || s[end] == '\r') {
		end--
	}
	if start > end {
		return ""
	}
	return s[start : end+1]
}

func dir(path string) string {
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '/' || path[i] == '\\' {
			return path[:i]
		}
	}
	return ""
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
