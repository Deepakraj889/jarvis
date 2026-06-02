package sensors

import (
	"bufio"
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"
)

type IMAPConfig struct {
	Host          string
	Port          int
	Username      string
	Password      string
	CheckInterval time.Duration
}

type IMAPSensor struct {
	config IMAPConfig
	mu     sync.Mutex
	cancel context.CancelFunc
	done   chan struct{}
}

func NewIMAPSensor(cfg IMAPConfig) *IMAPSensor {
	if cfg.CheckInterval == 0 {
		cfg.CheckInterval = 60 * time.Second
	}
	if cfg.Port == 0 {
		cfg.Port = 993
	}
	return &IMAPSensor{
		config: cfg,
		done:   make(chan struct{}),
	}
}

func (s *IMAPSensor) Start(ctx context.Context, eventCh chan<- SensorEvent) {
	ctx, cancel := context.WithCancel(ctx)
	s.mu.Lock()
	s.cancel = cancel
	s.mu.Unlock()

	defer close(s.done)

	ticker := time.NewTicker(s.config.CheckInterval)
	defer ticker.Stop()

	s.checkMail(ctx, eventCh)

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.checkMail(ctx, eventCh)
		}
	}
}

func (s *IMAPSensor) Stop() {
	s.mu.Lock()
	if s.cancel != nil {
		s.cancel()
	}
	s.mu.Unlock()
	<-s.done
}

func (s *IMAPSensor) checkMail(ctx context.Context, eventCh chan<- SensorEvent) {
	addr := net.JoinHostPort(s.config.Host, fmt.Sprintf("%d", s.config.Port))

	var conn net.Conn
	var err error
	if s.config.Port == 993 {
		conn, err = tls.Dial("tcp", addr, &tls.Config{ServerName: s.config.Host})
	} else {
		conn, err = net.DialTimeout("tcp", addr, 10*time.Second)
	}
	if err != nil {
		return
	}
	defer conn.Close()

	conn.SetDeadline(time.Now().Add(15 * time.Second))
	reader := bufio.NewReader(conn)

	line, _ := reader.ReadString('\n')

	if !strings.Contains(line, "OK") {
		return
	}

	fmt.Fprintf(conn, "a1 LOGIN %s %s\r\n", s.config.Username, s.config.Password)
	line, _ = reader.ReadString('\n')
	if !strings.Contains(line, "OK") {
		return
	}

	fmt.Fprintf(conn, "a2 SELECT INBOX\r\n")
	for {
		line, err = reader.ReadString('\n')
		if err != nil {
			return
		}
		if strings.HasPrefix(line, "a2 OK") || strings.HasPrefix(line, "*") && strings.Contains(line, "EXISTS") {
			break
		}
	}

	fmt.Fprintf(conn, "a3 SEARCH UNSEEN\r\n")
	var searchResp string
	for {
		line, err = reader.ReadString('\n')
		if err != nil {
			return
		}
		searchResp += line
		if strings.HasPrefix(line, "a3 OK") {
			break
		}
	}

	if strings.Contains(searchResp, "SEARCH") {
		parts := strings.Fields(searchResp)
		for i, p := range parts {
			if p == "SEARCH" {
				for _, uid := range parts[i+1:] {
					if strings.HasPrefix(uid, "a3") {
						break
					}
					select {
					case <-ctx.Done():
						return
					case eventCh <- SensorEvent{
						Source:    "imap",
						Type:      "new_mail",
						Timestamp: time.Now(),
						Data: map[string]interface{}{
							"uid":  uid,
							"host": s.config.Host,
						},
					}:
					}
				}
				break
			}
		}
	}

	fmt.Fprintf(conn, "a4 LOGOUT\r\n")
}
