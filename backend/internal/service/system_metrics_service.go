package service

import (
	"context"
	"math"
	"os"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/load"
	"github.com/shirou/gopsutil/v4/mem"
	gnet "github.com/shirou/gopsutil/v4/net"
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

type NetworkMetrics struct {
	BytesRecv     uint64  `json:"bytes_recv"`
	BytesSent     uint64  `json:"bytes_sent"`
	RxBytesPerSec float64 `json:"rx_bytes_per_sec"`
	TxBytesPerSec float64 `json:"tx_bytes_per_sec"`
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
	Network     NetworkMetrics `json:"network"`
	Process     ProcessMetrics `json:"process"`
	Database    *DBPoolMetrics `json:"database,omitempty"`
	CollectedAt time.Time      `json:"collected_at"`
}

type ProcessInfo struct {
	PID            int32   `json:"pid"`
	Name           string  `json:"name"`
	Username       string  `json:"username"`
	Status         string  `json:"status"`
	CPUPercent     float64 `json:"cpu_percent"`
	RSSBytes       uint64  `json:"rss_bytes"`
	VMSBytes       uint64  `json:"vms_bytes"`
	MemoryPercent  float64 `json:"memory_percent"`
	NetConnections int     `json:"net_connections"`
	NetEstablished int     `json:"net_established"`
}

type ProcessListResponse struct {
	Total       int           `json:"total"`
	Filtered    int           `json:"filtered"`
	Returned    int           `json:"returned"`
	Sort        string        `json:"sort"`
	Order       string        `json:"order"`
	Query       string        `json:"query"`
	Processes   []ProcessInfo `json:"processes"`
	CollectedAt time.Time     `json:"collected_at"`
}

type cachedProcess struct {
	proc       *process.Process
	createTime int64
}

type SystemMetricsService struct {
	pool          *pgxpool.Pool
	startedAt     time.Time
	proc          *process.Process
	mu            sync.Mutex
	cached        *SystemMetrics
	lastCollected time.Time
	hasPrevNet    bool
	prevNetRecv   uint64
	prevNetSent   uint64
	prevNetAt     time.Time

	procMu            sync.Mutex
	procCache         map[int32]*cachedProcess
	procSnapshot      []ProcessInfo
	procLastCollected time.Time
}

func NewSystemMetricsService(pool *pgxpool.Pool) *SystemMetricsService {
	proc, _ := process.NewProcess(int32(os.Getpid()))
	// Seed initial CPU baselines so subsequent non-blocking calls return meaningful deltas.
	_, _ = cpu.Percent(0, false)
	if proc != nil {
		_, _ = proc.CPUPercent()
	}

	svc := &SystemMetricsService{
		pool:      pool,
		startedAt: time.Now(),
		proc:      proc,
		procCache: make(map[int32]*cachedProcess),
	}

	if rx, tx, ok := readHostNetworkBytes(context.Background()); ok {
		svc.hasPrevNet = true
		svc.prevNetRecv = rx
		svc.prevNetSent = tx
		svc.prevNetAt = time.Now()
	}

	return svc
}

func readHostNetworkBytes(ctx context.Context) (uint64, uint64, bool) {
	counters, err := gnet.IOCountersWithContext(ctx, false)
	if err != nil || len(counters) == 0 {
		return 0, 0, false
	}
	var recv, sent uint64
	for _, c := range counters {
		recv += c.BytesRecv
		sent += c.BytesSent
	}
	return recv, sent, true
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
	var netMetrics NetworkMetrics
	if rx, tx, ok := readHostNetworkBytes(ctx); ok {
		netMetrics.BytesRecv = rx
		netMetrics.BytesSent = tx
		if s.hasPrevNet {
			if elapsed := now.Sub(s.prevNetAt).Seconds(); elapsed > 0 {
				if rx >= s.prevNetRecv {
					netMetrics.RxBytesPerSec = round1(float64(rx-s.prevNetRecv) / elapsed)
				}
				if tx >= s.prevNetSent {
					netMetrics.TxBytesPerSec = round1(float64(tx-s.prevNetSent) / elapsed)
				}
			}
		}
		s.hasPrevNet = true
		s.prevNetRecv = rx
		s.prevNetSent = tx
		s.prevNetAt = now
	}

	snapshot := &SystemMetrics{
		CPU: CPUMetrics{
			UsagePercent:  cpuPct,
			CoresLogical:  runtime.NumCPU(),
			CoresPhysical: physCores,
			Load1:         load1,
			Load5:         load5,
			Load15:        load15,
		},
		Memory:  memMetrics,
		Network: netMetrics,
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

// CollectProcesses returns running OS processes enriched with CPU, RAM, and socket counts,
// filtered and sorted according to the requested column and direction.
func (s *SystemMetricsService) CollectProcesses(
	ctx context.Context,
	sortBy, sortDir, query string,
	limit int,
) (*ProcessListResponse, error) {
	normalizedSort := strings.ToLower(strings.TrimSpace(sortBy))
	switch normalizedSort {
	case "name", "ram", "cpu", "network":
	default:
		normalizedSort = "cpu"
	}

	normalizedDir := strings.ToLower(strings.TrimSpace(sortDir))
	if normalizedDir != "asc" && normalizedDir != "desc" {
		if normalizedSort == "name" {
			normalizedDir = "asc"
		} else {
			normalizedDir = "desc"
		}
	}

	if limit < 0 {
		limit = 50
	} else if limit == 0 || limit > 500 {
		limit = 500
	}

	trimmedQuery := strings.TrimSpace(query)

	snapshot, collectedAt, err := s.getProcessSnapshot(ctx)
	if err != nil {
		return nil, err
	}

	filtered := make([]ProcessInfo, 0, len(snapshot))
	lowerQ := strings.ToLower(trimmedQuery)
	for _, p := range snapshot {
		if lowerQ != "" {
			pidStr := strconv.FormatInt(int64(p.PID), 10)
			if !strings.Contains(strings.ToLower(p.Name), lowerQ) &&
				!strings.Contains(strings.ToLower(p.Username), lowerQ) &&
				!strings.Contains(pidStr, lowerQ) {
				continue
			}
		}
		filtered = append(filtered, p)
	}

	sort.Slice(filtered, func(i, j int) bool {
		a, b := filtered[i], filtered[j]
		cmp := compareProcesses(a, b, normalizedSort)
		if normalizedDir == "desc" {
			return cmp > 0
		}
		return cmp < 0
	})

	returned := filtered
	if len(returned) > limit {
		returned = returned[:limit]
	}

	return &ProcessListResponse{
		Total:       len(snapshot),
		Filtered:    len(filtered),
		Returned:    len(returned),
		Sort:        normalizedSort,
		Order:       normalizedDir,
		Query:       trimmedQuery,
		Processes:   returned,
		CollectedAt: collectedAt,
	}, nil
}

func (s *SystemMetricsService) getProcessSnapshot(ctx context.Context) ([]ProcessInfo, time.Time, error) {
	s.procMu.Lock()
	defer s.procMu.Unlock()

	if s.procSnapshot != nil && time.Since(s.procLastCollected) < 2*time.Second {
		return s.procSnapshot, s.procLastCollected, nil
	}

	procs, err := process.ProcessesWithContext(ctx)
	if err != nil {
		return nil, time.Time{}, err
	}

	type connCount struct {
		total       int
		established int
	}
	connMap := make(map[int32]connCount)
	if conns, err := gnet.ConnectionsWithoutUidsWithContext(ctx, "all"); err == nil {
		for _, c := range conns {
			if c.Pid <= 0 {
				continue
			}
			entry := connMap[c.Pid]
			entry.total++
			if strings.EqualFold(c.Status, "ESTABLISHED") {
				entry.established++
			}
			connMap[c.Pid] = entry
		}
	}

	nextCache := make(map[int32]*cachedProcess, len(procs))
	items := make([]ProcessInfo, 0, len(procs))

	for _, p := range procs {
		createTime, _ := p.CreateTimeWithContext(ctx)
		procObj := p
		if prev, ok := s.procCache[p.Pid]; ok && (createTime == 0 || prev.createTime == createTime) {
			procObj = prev.proc
		}
		nextCache[p.Pid] = &cachedProcess{
			proc:       procObj,
			createTime: createTime,
		}

		name, err := procObj.NameWithContext(ctx)
		if err != nil || strings.TrimSpace(name) == "" {
			continue
		}

		cpuPct, _ := procObj.CPUPercentWithContext(ctx)
		var rss, vms uint64
		if memInfo, err := procObj.MemoryInfoWithContext(ctx); err == nil && memInfo != nil {
			rss = memInfo.RSS
			vms = memInfo.VMS
		}
		memPct, _ := procObj.MemoryPercentWithContext(ctx)
		username, _ := procObj.UsernameWithContext(ctx)
		statuses, _ := procObj.StatusWithContext(ctx)
		statusStr := strings.Join(statuses, ",")
		if statusStr == "" {
			statusStr = "-"
		}

		cc := connMap[p.Pid]
		items = append(items, ProcessInfo{
			PID:            p.Pid,
			Name:           name,
			Username:       username,
			Status:         statusStr,
			CPUPercent:     round1(cpuPct),
			RSSBytes:       rss,
			VMSBytes:       vms,
			MemoryPercent:  round2(float64(memPct)),
			NetConnections: cc.total,
			NetEstablished: cc.established,
		})
	}

	now := time.Now()
	s.procCache = nextCache
	s.procSnapshot = items
	s.procLastCollected = now
	return items, now, nil
}

func compareProcesses(a, b ProcessInfo, sortBy string) int {
	switch sortBy {
	case "name":
		an := strings.ToLower(a.Name)
		bn := strings.ToLower(b.Name)
		if an < bn {
			return -1
		}
		if an > bn {
			return 1
		}
	case "ram":
		if a.RSSBytes < b.RSSBytes {
			return -1
		}
		if a.RSSBytes > b.RSSBytes {
			return 1
		}
		if a.MemoryPercent < b.MemoryPercent {
			return -1
		}
		if a.MemoryPercent > b.MemoryPercent {
			return 1
		}
	case "network":
		if a.NetConnections < b.NetConnections {
			return -1
		}
		if a.NetConnections > b.NetConnections {
			return 1
		}
		if a.NetEstablished < b.NetEstablished {
			return -1
		}
		if a.NetEstablished > b.NetEstablished {
			return 1
		}
		if a.CPUPercent < b.CPUPercent {
			return -1
		}
		if a.CPUPercent > b.CPUPercent {
			return 1
		}
	default: // "cpu"
		if a.CPUPercent < b.CPUPercent {
			return -1
		}
		if a.CPUPercent > b.CPUPercent {
			return 1
		}
		if a.RSSBytes < b.RSSBytes {
			return -1
		}
		if a.RSSBytes > b.RSSBytes {
			return 1
		}
	}

	if a.PID < b.PID {
		return -1
	}
	if a.PID > b.PID {
		return 1
	}
	return 0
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
