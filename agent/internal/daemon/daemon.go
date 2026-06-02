package daemon

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync"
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

type Daemon struct {
	mu      sync.RWMutex
	state   State
	cfg     *config.Config
	bus     eventbus.Bus
	pidPath string
	cancel  context.CancelFunc
	wg      sync.WaitGroup
}

func New(cfg *config.Config) *Daemon {
	return &Daemon{
		state:   StateStopped,
		cfg:     cfg,
		pidPath: cfg.StoragePath + "/jarvis.pid",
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

	ctx, cancel := context.WithCancel(context.Background())
	d.cancel = cancel

	d.wg.Add(1)
	go d.run(ctx)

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

	if d.cancel != nil {
		d.cancel()
	}

	d.wg.Wait()

	if d.bus != nil {
		d.bus.Close()
	}

	d.removePID()

	d.mu.Lock()
	d.state = StateStopped
	d.mu.Unlock()

	log.Println("Jarvis daemon stopped")
	return nil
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

func (d *Daemon) run(ctx context.Context) {
	defer d.wg.Done()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)

	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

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

		case <-ticker.C:
			d.healthCheck()

		case <-ctx.Done():
			return
		}
	}
}

func (d *Daemon) healthCheck() {
	d.mu.RLock()
	bus := d.bus
	d.mu.RUnlock()

	if bus != nil {
		dlqDepth := bus.DLQDepth()
		if dlqDepth > 1000 {
			log.Printf("warning: DLQ depth at %d, may indicate subscriber issues", dlqDepth)
			d.mu.Lock()
			if d.state == StateRunning {
				d.state = StateDegraded
			}
			d.mu.Unlock()
		} else {
			d.mu.Lock()
			if d.state == StateDegraded {
				d.state = StateRunning
			}
			d.mu.Unlock()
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
