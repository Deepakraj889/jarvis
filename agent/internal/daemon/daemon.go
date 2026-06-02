package daemon

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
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

type CellStatus string

const (
	StatusRegistered CellStatus = "registered"
	StatusRunning    CellStatus = "running"
	StatusFailed     CellStatus = "failed"
	StatusStopped    CellStatus = "stopped"
)

type WatchdogTier int

const (
	L1 WatchdogTier = 1
	L2 WatchdogTier = 2
	L3 WatchdogTier = 3
)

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
	Status       CellStatus
	HealthFn     func() bool
	StartFn      func() error
	StopFn       func() error
	Run          func(context.Context) error
	RestartCount int
	LastError    error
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
	ID        string    `json:"id,omitempty"`
	Timestamp time.Time `json:"ts"`
	CellName  string    `json:"cell"`
	FromState CellState `json:"from"`
	ToState   CellState `json:"to"`
	Failed    bool      `json:"failed"`
	Action    string    `json:"action,omitempty"`
}

type WAL struct {
	mu      sync.Mutex
	path    string
	entries []WALEntry
}

type Watchdog struct {
	l1Ticker   *time.Ticker
	l2Ticker   *time.Ticker
	l3Ticker   *time.Ticker
	stopCh     chan struct{}
	wg         sync.WaitGroup
	tier       WatchdogTier
	supervisor *Supervisor
	bus        eventbus.Bus
}

type ResourceMetrics struct {
	GoroutineCount int
	AllocMB        uint64
	TotalAllocMB   uint64
	Degraded       bool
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
	wss           *WebSocketServer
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
	d.wss = NewWebSocketServer(":9876")
	return d
}

func newSupervisor() *Supervisor {
	return &Supervisor{
		cells:       make(map[string]*Cell),
		backoffBase: 1 * time.Second,
		backoffMax:  30 * time.Second,
	}
}

func NewSupervisor() *Supervisor {
	return newSupervisor()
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

func (s *Supervisor) Add(name string, runFn func(context.Context) error) *Cell {
	s.mu.Lock()
	defer s.mu.Unlock()

	cell := &Cell{
		Name:   name,
		Run:    runFn,
		Status: StatusRegistered,
	}
	s.cells[name] = cell
	return cell
}

func (s *Supervisor) Start(ctx context.Context, name string) error {
	s.mu.RLock()
	cell, ok := s.cells[name]
	s.mu.RUnlock()

	if !ok {
		return fmt.Errorf("cell %s not found", name)
	}

	cell.mu.Lock()
	if cell.Status == StatusRunning {
		cell.mu.Unlock()
		return nil
	}
	cell.Status = StatusRunning
	cell.LastError = nil
	if cell.Run == nil {
		cell.mu.Unlock()
		return fmt.Errorf("cell %s has no run function", name)
	}
	cell.mu.Unlock()

	go func() {
		for {
			err := cell.Run(ctx)
			if err == nil {
				cell.mu.Lock()
				cell.Status = StatusStopped
				cell.mu.Unlock()
				return
			}

			cell.mu.Lock()
			cell.RestartCount++
			cell.LastError = err
			cell.State = CellFailed
			cell.Status = StatusFailed

			if cell.RestartCount > 5 && time.Since(cell.lastRestart) < time.Minute {
				cell.mu.Unlock()
				log.Printf("cell %s permanently failed after %d restarts in 1 minute", name, cell.RestartCount)
				return
			}
			cell.mu.Unlock()

			backoff := s.backoffBase * (1 << min(cell.RestartCount-1, 5))
			if backoff > s.backoffMax {
				backoff = s.backoffMax
			}

			log.Printf("cell %s failed, restarting in %v (attempt %d)", name, backoff, cell.RestartCount)

			select {
			case <-time.After(backoff):
			case <-ctx.Done():
				return
			}

			cell.mu.Lock()
			cell.Status = StatusRunning
			cell.lastRestart = time.Now()
			cell.mu.Unlock()
		}
	}()

	return nil
}

func (s *Supervisor) Stop(name string) {
	s.mu.RLock()
	cell, ok := s.cells[name]
	s.mu.RUnlock()

	if !ok {
		return
	}

	cell.mu.Lock()
	defer cell.mu.Unlock()
	cell.Status = StatusStopped
	cell.State = CellStopped
	if cell.StopFn != nil {
		cell.StopFn()
	}
}

func (s *Supervisor) GetCell(name string) *Cell {
	s.mu.RLock()
	defer s.mu.RUnlock()
	cell, ok := s.cells[name]
	if !ok {
		return nil
	}
	return cell
}

func (s *Supervisor) ListCells() []*Cell {
	s.mu.RLock()
	defer s.mu.RUnlock()
	cells := make([]*Cell, 0, len(s.cells))
	for _, cell := range s.cells {
		cells = append(cells, cell)
	}
	return cells
}

func (s *Supervisor) HealthyCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	count := 0
	for _, cell := range s.cells {
		cell.mu.Lock()
		if cell.Status == StatusRunning || (cell.Status == "" && cell.State == CellRunning) {
			count++
		}
		cell.mu.Unlock()
	}
	return count
}

func newWatchdog() *Watchdog {
	return &Watchdog{
		l1Ticker: time.NewTicker(30 * time.Second),
		l2Ticker: time.NewTicker(60 * time.Second),
		l3Ticker: time.NewTicker(5 * time.Minute),
		stopCh:   make(chan struct{}),
	}
}

func NewWatchdog(supervisor *Supervisor, bus eventbus.Bus) *Watchdog {
	return &Watchdog{
		l1Ticker:   time.NewTicker(30 * time.Second),
		l2Ticker:   time.NewTicker(60 * time.Second),
		l3Ticker:   time.NewTicker(5 * time.Minute),
		stopCh:     make(chan struct{}),
		tier:       L1,
		supervisor: supervisor,
		bus:        bus,
	}
}

type WatchdogReport struct {
	Tier           WatchdogTier
	Healthy        bool
	Issues         []string
	CellsHealthy   int
	CellsTotal     int
	DLQDepth       int
	GoroutineCount int
}

func (w *Watchdog) Check() *WatchdogReport {
	report := &WatchdogReport{
		Tier: w.tier,
	}

	// L1 checks
	report.GoroutineCount = runtime.NumGoroutine()
	if w.bus != nil {
		report.DLQDepth = w.bus.DLQDepth()
	}
	if report.DLQDepth > 1000 {
		report.Issues = append(report.Issues, "DLQ depth exceeds 1000")
	}

	// L2 checks
	if w.supervisor != nil {
		cells := w.supervisor.ListCells()
		report.CellsTotal = len(cells)
		healthy := 0
		for _, cell := range cells {
			cell.mu.Lock()
			if cell.Status == StatusRunning || (cell.Status == "" && cell.State == CellRunning) {
				healthy++
			}
			cell.mu.Unlock()
		}
		report.CellsHealthy = healthy
		if healthy < len(cells) {
			report.Issues = append(report.Issues, fmt.Sprintf("only %d/%d cells healthy", healthy, len(cells)))
		}
	}

	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)
	memMB := memStats.Alloc / 1024 / 1024
	if memMB > 400 {
		report.Issues = append(report.Issues, fmt.Sprintf("memory usage %dMB exceeds threshold", memMB))
	}

	report.Healthy = len(report.Issues) == 0
	return report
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

func NewResourceGovernor() *ResourceGovernor {
	return &ResourceGovernor{
		maxGoroutines: 5000,
		maxMemoryMB:   512,
	}
}

func (g *ResourceGovernor) Check() *ResourceMetrics {
	gNum := runtime.NumGoroutine()
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)
	memMB := uint64(memStats.Alloc / 1024 / 1024)
	totalAllocMB := uint64(memStats.TotalAlloc / 1024 / 1024)

	metrics := &ResourceMetrics{
		GoroutineCount: gNum,
		AllocMB:        memMB,
		TotalAllocMB:   totalAllocMB,
		Degraded:       g.degraded.Load(),
	}

	if gNum > g.maxGoroutines {
		g.degraded.Store(true)
		metrics.Degraded = true
		log.Printf("[resource] goroutine count %d exceeds limit %d, degraded", gNum, g.maxGoroutines)
		return metrics
	}
	if int64(memMB) > g.maxMemoryMB {
		g.degraded.Store(true)
		metrics.Degraded = true
		log.Printf("[resource] memory %dMB exceeds limit %dMB, degraded", memMB, g.maxMemoryMB)
		return metrics
	}
	g.degraded.Store(false)
	return metrics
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

func NewWAL(path string) *WAL {
	return newWAL(path)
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

var walIDCounter uint64

func (w *WAL) Append(cellName, action string) {
	id := fmt.Sprintf("%d", atomic.AddUint64(&walIDCounter, 1))
	entry := WALEntry{
		ID:        id,
		CellName:  cellName,
		Action:    action,
		Timestamp: time.Now(),
	}
	w.Log(entry)
}

func (w *WAL) ReadAll() []WALEntry {
	w.mu.Lock()
	defer w.mu.Unlock()
	result := make([]WALEntry, len(w.entries))
	copy(result, w.entries)
	return result
}

func (w *WAL) Len() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return len(w.entries)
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

func NewDegradationMatrix() *DegradationMatrix {
	return &DegradationMatrix{
		rules: make(map[string]map[FailureType]DegradeAction),
	}
}

func (dm *DegradationMatrix) Register(component, failureType, action string) {
	ft := parseFailureType(failureType)
	da := parseDegradeAction(action)
	dm.Set(component, ft, da)
}

func (dm *DegradationMatrix) GetAction(component, failureType string) string {
	ft := parseFailureType(failureType)
	da := dm.Get(component, ft)
	return degradeActionString(da)
}

func parseFailureType(s string) FailureType {
	switch s {
	case "crash":
		return FailureCrash
	case "hang":
		return FailureHang
	case "oom":
		return FailureOOM
	case "data_corruption":
		return FailureDataCorruption
	case "network":
		return FailureNetwork
	default:
		return FailureCrash
	}
}

func parseDegradeAction(s string) DegradeAction {
	switch s {
	case "restart":
		return ActionRestart
	case "reduce":
		return ActionReduce
	case "cripple":
		return ActionCripple
	case "notify":
		return ActionNotify
	default:
		return ActionRestart
	}
}

func degradeActionString(a DegradeAction) string {
	switch a {
	case ActionRestart:
		return "restart"
	case ActionReduce:
		return "reduce"
	case ActionCripple:
		return "cripple"
	case ActionNotify:
		return "notify"
	default:
		return "restart"
	}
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
	d.startHealthEndpoint()
	d.wss.Start()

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
	d.wss.Stop()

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

func (d *Daemon) BroadcastState() {
	d.mu.RLock()
	mode := d.state.String()
	d.mu.RUnlock()

	msg := StateMessage{
		Type:      "state_update",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		State: AgentState{
			Mode:      mode,
			Thinking:  false,
			Speaking:  false,
			Intensity: 0.5,
		},
	}
	d.wss.Broadcast(msg)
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

func (d *Daemon) startHealthEndpoint() {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		d.mu.RLock()
		state := d.state.String()
		d.mu.RUnlock()

		cells := d.supervisor.ListCells()
		healthyCount := 0
		for _, cell := range cells {
			cell.mu.Lock()
			if cell.Status == StatusRunning || (cell.Status == "" && cell.State == CellRunning) {
				healthyCount++
			}
			cell.mu.Unlock()
		}

		metrics := d.governor.Check()

		resp := map[string]interface{}{
			"state":         state,
			"cells_healthy": healthyCount,
			"cells_total":   len(cells),
			"goroutines":    metrics.GoroutineCount,
			"memory_mb":     metrics.AllocMB,
			"degraded":      metrics.Degraded,
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	})

	go func() {
		log.Println("health endpoint listening on :9735")
		if err := http.ListenAndServe(":9735", mux); err != nil {
			log.Printf("health endpoint stopped: %v", err)
		}
	}()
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
