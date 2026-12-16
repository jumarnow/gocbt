package service

import (
	"context"
	"math"
	"os"
	"runtime"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/load"
	"github.com/shirou/gopsutil/v4/mem"
	"github.com/shirou/gopsutil/v4/process"
)

type CPUMetrics struct {
	UsagePercent  float64  `json:"usage_percent"`
	CoresLogical  int      `json:"cores_logical"`
	CoresPhysical int      `json:"cores_physical"`
	Load1         *float64 `json:"load_1"`
	Load5         *float64 `json:"load_5"`
	Load15        *float64 `json:"load_15"`
}

type MemoryMetrics struct {
	TotalBytes     uint64  `json:"total_bytes"`
	UsedBytes      uint64  `json:"used_bytes"`
	AvailableBytes uint64  `json:"available_bytes"`
	UsedPercent    float64 `json:"used_percent"`
}

type ProcessMetrics struct {
	PID            int32   `json:"pid"`
	CPUPercent     float64 `json:"cpu_percent"`
	RSSBytes       uint64  `json:"rss_bytes"`
	HeapAllocBytes uint64  `json:"heap_alloc_bytes"`
	HeapSysBytes   uint64  `json:"heap_sys_bytes"`
	Goroutines     int     `json:"goroutines"`
	UptimeSeconds  int64   `json:"uptime_seconds"`
	GoVersion      string  `json:"go_version"`
	OS             string  `json:"os"`
	Arch           string  `json:"arch"`
}

type DBPoolMetrics struct {
	TotalConns    int32 `json:"total_conns"`
	AcquiredConns int32 `json:"acquired_conns"`
	IdleConns     int32 `json:"idle_conns"`
	MaxConns      int32 `json:"max_conns"`
}

type SystemMetrics struct {
	CPU         CPUMetrics     `json:"cpu"`
	Memory      MemoryMetrics  `json:"memory"`
	Process     ProcessMetrics `json:"process"`
	Database    *DBPoolMetrics `json:"database,omitempty"`
	CollectedAt time.Time      `json:"collected_at"`
}

type SystemMetricsService struct {
	pool          *pgxpool.Pool
	startedAt     time.Time
	proc          *process.Process
	mu            sync.Mutex
	cached        *SystemMetrics
	lastCollected time.Time
}

func NewSystemMetricsService(pool *pgxpool.Pool) *SystemMetricsService {
	proc, _ := process.NewProcess(int32(os.Getpid()))
	// Seed initial CPU baselines so subsequent non-blocking calls return meaningful deltas.
	_, _ = cpu.Percent(0, false)
	if proc != nil {
		_, _ = proc.CPUPercent()
	}

	return &SystemMetricsService{
		pool:      pool,
		startedAt: time.Now(),
		proc:      proc,
	}
}

func (s *SystemMetricsService) Collect(ctx context.Context) (*SystemMetrics, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.cached != nil && time.Since(s.lastCollected) < 2*time.Second {
		return s.cached, nil
	}

	var cpuPct float64
	if pcts, err := cpu.PercentWithContext(ctx, 0, false); err == nil && len(pcts) > 0 {
		cpuPct = round1(pcts[0])
	}

	physCores, err := cpu.CountsWithContext(ctx, false)
	if err != nil || physCores <= 0 {
		physCores = runtime.NumCPU()
	}

	var load1, load5, load15 *float64
	if avg, err := load.AvgWithContext(ctx); err == nil && avg != nil {
		l1 := round2(avg.Load1)
		l5 := round2(avg.Load5)
		l15 := round2(avg.Load15)
		load1, load5, load15 = &l1, &l5, &l15
	}

	var memMetrics MemoryMetrics
	if vm, err := mem.VirtualMemoryWithContext(ctx); err == nil && vm != nil {
		memMetrics = MemoryMetrics{
			TotalBytes:     vm.Total,
			UsedBytes:      vm.Used,
			AvailableBytes: vm.Available,
			UsedPercent:    round1(vm.UsedPercent),
		}
	}

	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)

	var procCPU float64
	var procRSS uint64
	if s.proc != nil {
		if pCPU, err := s.proc.CPUPercentWithContext(ctx); err == nil {
			procCPU = round1(pCPU)
		}
		if mi, err := s.proc.MemoryInfoWithContext(ctx); err == nil && mi != nil {
			procRSS = mi.RSS
		}
	}

	var dbMetrics *DBPoolMetrics
	if s.pool != nil {
		st := s.pool.Stat()
		dbMetrics = &DBPoolMetrics{
			TotalConns:    st.TotalConns(),
			AcquiredConns: st.AcquiredConns(),
			IdleConns:     st.IdleConns(),
			MaxConns:      st.MaxConns(),
		}
	}

	now := time.Now()
	snapshot := &SystemMetrics{
		CPU: CPUMetrics{
			UsagePercent:  cpuPct,
			CoresLogical:  runtime.NumCPU(),
			CoresPhysical: physCores,
			Load1:         load1,
			Load5:         load5,
			Load15:        load15,
		},
		Memory: memMetrics,
		Process: ProcessMetrics{
			PID:            int32(os.Getpid()),
			CPUPercent:     procCPU,
			RSSBytes:       procRSS,
			HeapAllocBytes: ms.HeapAlloc,
			HeapSysBytes:   ms.HeapSys,
			Goroutines:     runtime.NumGoroutine(),
			UptimeSeconds:  int64(now.Sub(s.startedAt).Seconds()),
			GoVersion:      runtime.Version(),
			OS:             runtime.GOOS,
			Arch:           runtime.GOARCH,
		},
		Database:    dbMetrics,
		CollectedAt: now,
	}

	s.cached = snapshot
	s.lastCollected = now
	return snapshot, nil
}

func round1(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		return 0
	}
	return math.Round(v*10) / 10
}

func round2(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		return 0
	}
	return math.Round(v*100) / 100
}
