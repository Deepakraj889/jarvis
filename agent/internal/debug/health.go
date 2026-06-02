package debug

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/Deepakraj889/jarvis/agent/internal/immune"
)

type HealthMonitor struct {
	mu              sync.RWMutex
	surveillance    *immune.Surveillance
	sentinel        *immune.Sentinel
	inflammation    *immune.InflammationResponse
	storageHealth   bool
	backupStatus    string
	endpointLatency time.Duration
	endpointSuccess float64
	lastCheck       time.Time
	checkCount      int
	crisis          *CrisisViewer
}

func NewHealthMonitor(surv *immune.Surveillance, sentinel *immune.Sentinel, infl *immune.InflammationResponse) *HealthMonitor {
	hm := &HealthMonitor{
		surveillance:    surv,
		sentinel:        sentinel,
		inflammation:    infl,
		storageHealth:   true,
		backupStatus:    "unknown",
		endpointLatency: 0,
		endpointSuccess: 1.0,
	}
	hm.crisis = NewCrisisViewer(func(level CrisisLevel, message string) {
		if level >= CrisisAlert {
			hm.mu.Lock()
			hm.backupStatus = "crisis: " + message
			hm.mu.Unlock()
		}
	})
	return hm
}

type HealthReport struct {
	Timestamp         time.Time `json:"timestamp"`
	GenePoolHealth    string    `json:"gene_pool_health"`
	ImmuneStatus      string    `json:"immune_status"`
	StorageOK         bool      `json:"storage_ok"`
	BackupStatus      string    `json:"backup_status"`
	EndpointLatency   string    `json:"endpoint_latency"`
	EndpointSuccess   float64   `json:"endpoint_success"`
	InflammationLevel string    `json:"inflammation_level"`
	SentinelFrozen    bool      `json:"sentinel_frozen"`
}

func (hm *HealthMonitor) Check() HealthReport {
	hm.mu.Lock()
	defer hm.mu.Unlock()

	hm.checkCount++
	hm.lastCheck = time.Now()

	report := HealthReport{
		Timestamp: time.Now(),
	}

	if hm.surveillance != nil {
		survHealth := hm.surveillance.Check()
		avgFit := survHealth.AvgFitness
		switch {
		case avgFit > 0.6:
			report.GenePoolHealth = "healthy"
		case avgFit > 0.3:
			report.GenePoolHealth = "degraded"
			hm.crisis.Report(CrisisWarning, "gene pool degraded")
		default:
			report.GenePoolHealth = "critical"
			hm.crisis.Report(CrisisAlert, "gene pool critical")
		}
	} else {
		report.GenePoolHealth = "unknown"
	}

	if hm.sentinel != nil {
		sentinelStatus := hm.sentinel.Check()
		if sentinelStatus.Healthy {
			report.ImmuneStatus = "healthy"
		} else {
			report.ImmuneStatus = "degraded"
			hm.crisis.Report(CrisisWarning, "immune system degraded")
		}
	} else {
		report.ImmuneStatus = "unknown"
	}

	report.StorageOK = hm.storageHealth
	if !hm.storageHealth {
		hm.crisis.Report(CrisisAlert, "storage health failed")
	}
	report.BackupStatus = hm.backupStatus

	if hm.endpointLatency > 0 {
		report.EndpointLatency = hm.endpointLatency.Round(time.Millisecond).String()
	}
	report.EndpointSuccess = hm.endpointSuccess

	if hm.endpointSuccess < 0.5 {
		hm.crisis.Report(CrisisWarning, "endpoint success rate low")
	}

	if hm.inflammation != nil {
		report.InflammationLevel = hm.inflammation.Level().String()
	}
	if hm.sentinel != nil {
		report.SentinelFrozen = hm.sentinel.IsFrozen()
		if report.SentinelFrozen {
			hm.crisis.Report(CrisisAlert, "sentinel frozen")
		}
	}

	return report
}

func (hm *HealthMonitor) RecordEndpointLatency(latency time.Duration, success bool) {
	hm.mu.Lock()
	defer hm.mu.Unlock()

	hm.endpointLatency = latency
	const alpha = 0.3
	if success {
		hm.endpointSuccess = hm.endpointSuccess + alpha*(1.0-hm.endpointSuccess)
	} else {
		hm.endpointSuccess = hm.endpointSuccess + alpha*(0.0-hm.endpointSuccess)
	}
}

func (hm *HealthMonitor) SetStorageHealth(ok bool) {
	hm.mu.Lock()
	defer hm.mu.Unlock()
	hm.storageHealth = ok
}

func (hm *HealthMonitor) SetBackupStatus(status string) {
	hm.mu.Lock()
	defer hm.mu.Unlock()
	hm.backupStatus = status
}

func (hm *HealthMonitor) Summary() string {
	report := hm.Check()

	var sb strings.Builder
	sb.WriteString("=== Jarvis Health Report ===\n")
	sb.WriteString(fmt.Sprintf("Time: %s\n", report.Timestamp.Format(time.RFC3339)))
	sb.WriteString(fmt.Sprintf("Gene Pool: %s\n", report.GenePoolHealth))
	sb.WriteString(fmt.Sprintf("Immune: %s\n", report.ImmuneStatus))
	sb.WriteString(fmt.Sprintf("Storage: %v\n", report.StorageOK))
	sb.WriteString(fmt.Sprintf("Backup: %s\n", report.BackupStatus))
	sb.WriteString(fmt.Sprintf("Endpoint: %s (%.0f%%)\n", report.EndpointLatency, report.EndpointSuccess*100))
	sb.WriteString(fmt.Sprintf("Inflammation: %s\n", report.InflammationLevel))
	sb.WriteString(fmt.Sprintf("Sentinel: %s\n", map[bool]string{true: "frozen", false: "active"}[report.SentinelFrozen]))
	return sb.String()
}

func (hm *HealthMonitor) CheckCount() int {
	hm.mu.RLock()
	defer hm.mu.RUnlock()
	return hm.checkCount
}

func (hm *HealthMonitor) CrisisViewer() *CrisisViewer {
	return hm.crisis
}

func (hm *HealthMonitor) CrisisSummary() string {
	if hm.crisis == nil {
		return "no crisis viewer"
	}
	return hm.crisis.Summary()
}
