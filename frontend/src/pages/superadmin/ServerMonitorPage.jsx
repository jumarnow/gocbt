import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import {
  CpuChipIcon,
  CircleStackIcon,
  GlobeAltIcon,
  ServerStackIcon,
  ArrowPathIcon,
  MagnifyingGlassIcon,
  ChevronUpIcon,
  ChevronDownIcon,
  ChevronUpDownIcon,
  XMarkIcon,
} from '@heroicons/react/24/outline';
import AdminLayout from '../../components/layout/AdminLayout';
import { superadminApi } from '../../api/endpoints';

function formatBytes(bytes) {
  if (bytes == null || Number.isNaN(Number(bytes))) return '-';
  const num = Number(bytes);
  if (num < 1024) return `${num} B`;
  const kb = num / 1024;
  if (kb < 1024) return `${kb.toFixed(1)} KB`;
  const mb = kb / 1024;
  if (mb < 1024) return `${mb.toFixed(1)} MB`;
  const gb = mb / 1024;
  return `${gb.toFixed(2)} GB`;
}

function formatRate(bytesPerSec) {
  if (bytesPerSec == null || Number.isNaN(Number(bytesPerSec))) return '-';
  return `${formatBytes(bytesPerSec)}/det`;
}

function formatUptime(totalSeconds) {
  if (totalSeconds == null || totalSeconds < 0) return '-';
  const sec = Math.floor(totalSeconds);
  const days = Math.floor(sec / 86400);
  const hours = Math.floor((sec % 86400) / 3600);
  const mins = Math.floor((sec % 3600) / 60);
  const remSec = sec % 60;
  if (days > 0) return `${days} hr ${hours} jam`;
  if (hours > 0) return `${hours} jam ${mins} mnt`;
  if (mins > 0) return `${mins} mnt ${remSec} dtk`;
  return `${remSec} dtk`;
}

function usageBarColor(pct) {
  if (pct >= 90) return 'bg-danger-600';
  if (pct >= 70) return 'bg-warning-500';
  return 'bg-primary-600';
}

function formatStatusBadge(rawStatus) {
  const s = String(rawStatus || '-').toLowerCase();
  if (s.includes('running') || s === 'r') {
    return (
      <span className="inline-flex px-2 py-0.5 rounded-full text-xs font-semibold bg-success-50 text-success-700 border border-success-200">
        Running
      </span>
    );
  }
  if (s.includes('sleep') || s === 's') {
    return (
      <span className="inline-flex px-2 py-0.5 rounded-full text-xs font-semibold bg-surface-100 text-surface-700 border border-surface-200">
        Sleep
      </span>
    );
  }
  if (s.includes('idle') || s === 'i') {
    return (
      <span className="inline-flex px-2 py-0.5 rounded-full text-xs font-semibold bg-primary-50 text-primary-700 border border-primary-200">
        Idle
      </span>
    );
  }
  if (s.includes('zombie') || s === 'z' || s.includes('stop') || s === 't') {
    return (
      <span className="inline-flex px-2 py-0.5 rounded-full text-xs font-semibold bg-warning-50 text-warning-700 border border-warning-200">
        {rawStatus}
      </span>
    );
  }
  return (
    <span className="inline-flex px-2 py-0.5 rounded-full text-xs font-medium bg-surface-100 text-surface-700 border border-surface-200">
      {rawStatus || '-'}
    </span>
  );
}

function SortIcon({ active, order }) {
  if (!active) {
    return <ChevronUpDownIcon className="w-4 h-4 text-surface-400 shrink-0" aria-hidden="true" />;
  }
  return order === 'asc' ? (
    <ChevronUpIcon className="w-4 h-4 text-primary-600 shrink-0" aria-hidden="true" />
  ) : (
    <ChevronDownIcon className="w-4 h-4 text-primary-600 shrink-0" aria-hidden="true" />
  );
}

const SORT_LABELS = {
  cpu: 'Penggunaan CPU',
  ram: 'Penggunaan RAM',
  network: 'Penggunaan Network',
  name: 'Nama Proses',
};

export default function ServerMonitorPage() {
  const [autoRefresh, setAutoRefresh] = useState(true);
  const [q, setQ] = useState('');
  const [sortBy, setSortBy] = useState('cpu');
  const [sortOrder, setSortOrder] = useState('desc');
  const [limit, setLimit] = useState(50);

  const {
    data: metrics,
    isLoading: metricsLoading,
    isFetching: metricsFetching,
    isError: metricsError,
    refetch: refetchMetrics,
  } = useQuery({
    queryKey: ['superadmin-system-metrics'],
    queryFn: superadminApi.getSystemMetrics,
    refetchInterval: autoRefresh ? 5000 : false,
  });

  const {
    data: procData,
    isLoading: procLoading,
    isFetching: procFetching,
    isError: procError,
    refetch: refetchProcs,
  } = useQuery({
    queryKey: ['superadmin-processes', sortBy, sortOrder, q, limit],
    queryFn: () =>
      superadminApi.getProcesses({
        sort: sortBy,
        order: sortOrder,
        q: q.trim() || undefined,
        limit,
      }),
    refetchInterval: autoRefresh ? 5000 : false,
  });

  const handleSortColumn = (col) => {
    if (sortBy === col) {
      setSortOrder((prev) => (prev === 'asc' ? 'desc' : 'asc'));
    } else {
      setSortBy(col);
      setSortOrder(col === 'name' ? 'asc' : 'desc');
    }
  };

  const handleSelectSort = (col) => {
    setSortBy(col);
    setSortOrder(col === 'name' ? 'asc' : 'desc');
  };

  const handleRefreshAll = () => {
    refetchMetrics();
    refetchProcs();
  };

  const isRefreshing = metricsFetching || procFetching;
  const cpuPct = Math.min(100, Math.max(0, Number(metrics?.cpu?.usage_percent ?? 0)));
  const memPct = Math.min(100, Math.max(0, Number(metrics?.memory?.used_percent ?? 0)));
  const processes = procData?.processes || [];
  const lastUpdated = procData?.collected_at || metrics?.collected_at;

  return (
    <AdminLayout title="Server Monitor">
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 -mt-3 mb-6">
        <div>
          <p className="text-surface-500 text-sm">
            Pantau CPU, RAM, trafik jaringan host, pool PostgreSQL, serta daftar proses yang sedang berjalan.
          </p>
          {lastUpdated && (
            <p className="text-xs text-surface-400 mt-1 tabular-nums">
              Pembaruan terakhir: {new Date(lastUpdated).toLocaleTimeString('id-ID')}
            </p>
          )}
        </div>

        <div className="flex items-center gap-3 self-start sm:self-auto">
          <label className="inline-flex items-center gap-2 text-xs font-medium text-surface-700 cursor-pointer">
            <input
              type="checkbox"
              checked={autoRefresh}
              onChange={(e) => setAutoRefresh(e.target.checked)}
              className="rounded border-surface-300 text-primary-600"
            />
            Auto-refresh (5 detik)
          </label>
          <button
            type="button"
            onClick={handleRefreshAll}
            disabled={isRefreshing}
            className="btn btn-outline btn-sm"
          >
            <ArrowPathIcon
              className={`w-4 h-4 ${isRefreshing ? 'animate-spin' : ''}`}
              aria-hidden="true"
            />
            Segarkan
          </button>
        </div>
      </div>

      {/* Host Resource Cards */}
      {metricsError ? (
        <div className="card p-4 mb-6 border-danger-200 bg-danger-50 flex items-center justify-between gap-4">
          <p className="text-sm text-danger-700 font-medium">
            Gagal membaca metrik CPU, RAM, dan jaringan server.
          </p>
          <button type="button" onClick={() => refetchMetrics()} className="btn btn-outline btn-sm">
            Coba Lagi
          </button>
        </div>
      ) : metricsLoading && !metrics ? (
        <div className="grid grid-cols-1 md:grid-cols-2 2xl:grid-cols-4 gap-5 mb-6 animate-pulse">
          <div className="card h-36 bg-surface-100" />
          <div className="card h-36 bg-surface-100" />
          <div className="card h-36 bg-surface-100" />
          <div className="card h-36 bg-surface-100" />
        </div>
      ) : (
        <div className="grid grid-cols-1 md:grid-cols-2 2xl:grid-cols-4 gap-5 mb-6">
          {/* CPU Usage Card */}
          <div className="card p-5 flex flex-col justify-between gap-3">
            <div className="flex items-start justify-between gap-3">
              <div className="flex items-center gap-3 min-w-0">
                <div className="w-10 h-10 rounded-xl bg-primary-100 text-primary-700 flex items-center justify-center shrink-0">
                  <CpuChipIcon className="w-5 h-5" aria-hidden="true" />
                </div>
                <div>
                  <p className="text-sm font-bold text-surface-900">CPU Host</p>
                  <p className="text-xs text-surface-500">
                    {metrics?.cpu?.cores_logical ?? '-'} logical ({metrics?.cpu?.cores_physical ?? '-'} fisik)
                  </p>
                </div>
              </div>
              <span className="text-2xl font-bold text-surface-900 tabular-nums shrink-0">
                {cpuPct.toFixed(1)}%
              </span>
            </div>

            <div
              className="h-2 w-full rounded-full bg-surface-200 overflow-hidden"
              role="progressbar"
              aria-valuenow={Math.round(cpuPct)}
              aria-valuemin={0}
              aria-valuemax={100}
              aria-label="Persentase penggunaan CPU"
            >
              <div
                className={`h-full rounded-full transition-all duration-300 ${usageBarColor(cpuPct)}`}
                style={{ width: `${cpuPct}%` }}
              />
            </div>

            <div className="flex items-center justify-between gap-2 text-xs text-surface-600">
              <span className="whitespace-nowrap">
                Load:{' '}
                <strong className="text-surface-800 tabular-nums">
                  {metrics?.cpu?.load_1 != null
                    ? `${metrics.cpu.load_1} / ${metrics.cpu.load_5}`
                    : '-'}
                </strong>
              </span>
              <span className="whitespace-nowrap">
                Proses CBT:{' '}
                <strong className="text-surface-800 tabular-nums">
                  {Number(metrics?.process?.cpu_percent ?? 0).toFixed(1)}%
                </strong>
              </span>
            </div>
          </div>

          {/* RAM Usage Card */}
          <div className="card p-5 flex flex-col justify-between gap-3">
            <div className="flex items-start justify-between gap-3">
              <div className="flex items-center gap-3 min-w-0">
                <div className="w-10 h-10 rounded-xl bg-accent-100 text-accent-700 flex items-center justify-center shrink-0">
                  <CircleStackIcon className="w-5 h-5" aria-hidden="true" />
                </div>
                <div>
                  <p className="text-sm font-bold text-surface-900">RAM Host</p>
                  <p className="text-xs text-surface-500 tabular-nums whitespace-nowrap">
                    {formatBytes(metrics?.memory?.used_bytes)} / {formatBytes(metrics?.memory?.total_bytes)}
                  </p>
                </div>
              </div>
              <span className="text-2xl font-bold text-surface-900 tabular-nums shrink-0">
                {memPct.toFixed(1)}%
              </span>
            </div>

            <div
              className="h-2 w-full rounded-full bg-surface-200 overflow-hidden"
              role="progressbar"
              aria-valuenow={Math.round(memPct)}
              aria-valuemin={0}
              aria-valuemax={100}
              aria-label="Persentase penggunaan RAM"
            >
              <div
                className={`h-full rounded-full transition-all duration-300 ${usageBarColor(memPct)}`}
                style={{ width: `${memPct}%` }}
              />
            </div>

            <div className="flex items-center justify-between gap-2 text-xs text-surface-600">
              <span className="whitespace-nowrap">
                Tersedia:{' '}
                <strong className="text-surface-800 tabular-nums">
                  {formatBytes(metrics?.memory?.available_bytes)}
                </strong>
              </span>
              <span className="whitespace-nowrap">
                RSS CBT:{' '}
                <strong className="text-surface-800 tabular-nums">
                  {formatBytes(metrics?.process?.rss_bytes)}
                </strong>
              </span>
            </div>
          </div>

          {/* Network I/O Card */}
          <div className="card p-5 flex flex-col justify-between gap-3">
            <div className="flex items-center gap-3">
              <div className="w-10 h-10 rounded-xl bg-success-100 text-success-700 flex items-center justify-center shrink-0">
                <GlobeAltIcon className="w-5 h-5" aria-hidden="true" />
              </div>
              <div>
                <p className="text-sm font-bold text-surface-900">Network I/O Host</p>
                <p className="text-xs text-surface-500">Trafik jaringan real-time</p>
              </div>
            </div>

            <div className="grid grid-cols-2 gap-2.5 text-xs">
              <div className="rounded-lg bg-surface-50 border border-surface-200 px-3 py-2">
                <span className="text-surface-500 block">Download (RX)</span>
                <strong className="text-sm font-bold text-surface-900 tabular-nums whitespace-nowrap">
                  {formatRate(metrics?.network?.rx_bytes_per_sec)}
                </strong>
              </div>
              <div className="rounded-lg bg-surface-50 border border-surface-200 px-3 py-2">
                <span className="text-surface-500 block">Upload (TX)</span>
                <strong className="text-sm font-bold text-surface-900 tabular-nums whitespace-nowrap">
                  {formatRate(metrics?.network?.tx_bytes_per_sec)}
                </strong>
              </div>
            </div>

            <div className="flex items-center justify-between gap-2 text-xs text-surface-600">
              <span className="whitespace-nowrap">
                Total RX:{' '}
                <strong className="text-surface-800 tabular-nums">
                  {formatBytes(metrics?.network?.bytes_recv)}
                </strong>
              </span>
              <span className="whitespace-nowrap">
                Total TX:{' '}
                <strong className="text-surface-800 tabular-nums">
                  {formatBytes(metrics?.network?.bytes_sent)}
                </strong>
              </span>
            </div>
          </div>

          {/* Runtime & PostgreSQL Pool Card */}
          <div className="card p-5 flex flex-col justify-between gap-3">
            <div className="flex items-center gap-3">
              <div className="w-10 h-10 rounded-xl bg-warning-100 text-warning-700 flex items-center justify-center shrink-0">
                <ServerStackIcon className="w-5 h-5" aria-hidden="true" />
              </div>
              <div>
                <p className="text-sm font-bold text-surface-900">Runtime &amp; DB Pool</p>
                <p className="text-xs text-surface-500 whitespace-nowrap">
                  {metrics?.process?.os || '-'} / {metrics?.process?.arch || '-'} (PID {metrics?.process?.pid ?? '-'})
                </p>
              </div>
            </div>

            <div className="grid grid-cols-2 gap-2.5 text-xs">
              <div className="rounded-lg bg-surface-50 border border-surface-200 px-3 py-2">
                <span className="text-surface-500 block">Uptime</span>
                <strong className="text-sm font-bold text-surface-900 tabular-nums whitespace-nowrap">
                  {formatUptime(metrics?.process?.uptime_seconds)}
                </strong>
              </div>
              <div className="rounded-lg bg-surface-50 border border-surface-200 px-3 py-2">
                <span className="text-surface-500 block">Pool DB</span>
                <strong className="text-sm font-bold text-surface-900 tabular-nums whitespace-nowrap">
                  {metrics?.database
                    ? `${metrics.database.acquired_conns}/${metrics.database.total_conns} (max ${metrics.database.max_conns})`
                    : '-'}
                </strong>
              </div>
            </div>

            <div className="flex items-center justify-between gap-2 text-xs text-surface-600">
              <span className="whitespace-nowrap">
                Goroutines:{' '}
                <strong className="text-surface-800 tabular-nums">
                  {metrics?.process?.goroutines ?? 0}
                </strong>
              </span>
              <span className="whitespace-nowrap">{metrics?.process?.go_version || '-'}</span>
            </div>
          </div>
        </div>
      )}

      {/* Running Processes Section */}
      <section className="card overflow-hidden" aria-labelledby="processes-heading">
        <div className="px-5 py-4 border-b border-surface-200 flex flex-col sm:flex-row sm:items-center justify-between gap-2">
          <div>
            <h2 id="processes-heading" className="text-lg font-bold text-surface-900">
              Proses Sedang Berjalan
            </h2>
            <p className="text-xs text-surface-500 mt-0.5">
              Kolom Network menampilkan jumlah soket terbuka dan koneksi ESTABLISHED per PID.
            </p>
          </div>

          <div className="inline-flex items-center gap-1.5 self-start sm:self-auto px-3 py-1 rounded-full bg-surface-100 text-xs text-surface-600 whitespace-nowrap">
            <span>Menampilkan</span>
            <strong className="text-surface-900 tabular-nums">{procData?.returned ?? 0}</strong>
            <span>dari</span>
            <strong className="text-surface-900 tabular-nums">{procData?.filtered ?? 0}</strong>
            <span>proses</span>
            {procData?.total != null && procData.filtered !== procData.total && (
              <span className="text-surface-500 tabular-nums">(total {procData.total})</span>
            )}
          </div>
        </div>

        {/* Clean Single-Row Filter & Sort Toolbar */}
        <div className="px-5 py-3.5 bg-surface-50/70 border-b border-surface-200 flex flex-col lg:flex-row lg:items-center gap-3">
          <div className="relative flex-1 min-w-0">
            <MagnifyingGlassIcon
              className="w-4 h-4 text-surface-400 absolute left-3.5 top-1/2 -translate-y-1/2 pointer-events-none"
              aria-hidden="true"
            />
            <input
              type="text"
              value={q}
              onChange={(e) => setQ(e.target.value)}
              placeholder="Cari nama proses, PID, atau user..."
              aria-label="Cari proses berdasarkan nama, PID, atau user"
              className="form-input h-10 py-0 pl-10 pr-9 text-sm"
            />
            {q && (
              <button
                type="button"
                onClick={() => setQ('')}
                aria-label="Hapus kata kunci pencarian"
                className="absolute right-2.5 top-1/2 -translate-y-1/2 p-1 rounded-md text-surface-400 hover:text-surface-700 hover:bg-surface-100"
              >
                <XMarkIcon className="w-4 h-4" aria-hidden="true" />
              </button>
            )}
          </div>

          <div className="flex flex-wrap sm:flex-nowrap items-center gap-2 shrink-0">
            <label htmlFor="process-sort-select" className="sr-only">
              Urutkan berdasarkan
            </label>
            <select
              id="process-sort-select"
              value={sortBy}
              onChange={(e) => handleSelectSort(e.target.value)}
              aria-label="Urutkan proses berdasarkan"
              className="form-select h-10 py-0 pl-3 pr-8 text-sm w-full sm:w-auto"
            >
              <option value="cpu">Urut: CPU Usage</option>
              <option value="ram">Urut: RAM Usage</option>
              <option value="network">Urut: Network Usage</option>
              <option value="name">Urut: Nama Proses</option>
            </select>

            <button
              type="button"
              onClick={() => setSortOrder((prev) => (prev === 'asc' ? 'desc' : 'asc'))}
              className="inline-flex items-center justify-center gap-1.5 h-10 px-3.5 rounded-[10px] border border-surface-200 bg-white text-sm font-medium text-surface-700 hover:bg-surface-50 hover:border-surface-300 transition-colors whitespace-nowrap"
              title={`Arah urutan (${SORT_LABELS[sortBy]})`}
              aria-label={`Ubah arah urutan (saat ini ${sortOrder === 'asc' ? 'naik' : 'turun'})`}
            >
              {sortOrder === 'asc' ? (
                <>
                  <ChevronUpIcon className="w-4 h-4 text-primary-600" aria-hidden="true" />
                  <span>{sortBy === 'name' ? 'A - Z' : 'Terendah'}</span>
                </>
              ) : (
                <>
                  <ChevronDownIcon className="w-4 h-4 text-primary-600" aria-hidden="true" />
                  <span>{sortBy === 'name' ? 'Z - A' : 'Tertinggi'}</span>
                </>
              )}
            </button>

            <label htmlFor="process-limit-select" className="sr-only">
              Jumlah baris ditampilkan
            </label>
            <select
              id="process-limit-select"
              value={limit}
              onChange={(e) => setLimit(Number(e.target.value))}
              aria-label="Jumlah baris proses ditampilkan"
              className="form-select h-10 py-0 pl-3 pr-8 text-sm w-full sm:w-auto"
            >
              <option value={25}>25 baris</option>
              <option value={50}>50 baris</option>
              <option value={100}>100 baris</option>
              <option value={0}>Semua (maks 500)</option>
            </select>
          </div>
        </div>

        {procError ? (
          <div className="p-6 flex items-center justify-between gap-4 bg-danger-50">
            <p className="text-sm text-danger-700 font-medium">
              Gagal memuat daftar proses yang sedang berjalan.
            </p>
            <button type="button" onClick={() => refetchProcs()} className="btn btn-outline btn-sm">
              Coba Lagi
            </button>
          </div>
        ) : procLoading && processes.length === 0 ? (
          <div className="p-6 space-y-3 animate-pulse">
            <div className="h-9 bg-surface-100 rounded" />
            <div className="h-9 bg-surface-100 rounded" />
            <div className="h-9 bg-surface-100 rounded" />
            <div className="h-9 bg-surface-100 rounded" />
          </div>
        ) : processes.length === 0 ? (
          <div className="p-10 text-center text-sm text-surface-500">
            Tidak ada proses yang cocok dengan kata kunci pencarian.
          </div>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-left text-sm">
              <thead className="bg-surface-50 text-surface-600 border-b border-surface-200">
                <tr>
                  <th className="px-4 sm:px-6 py-3 font-semibold whitespace-nowrap">PID</th>
                  <th
                    className="px-4 py-3 font-semibold whitespace-nowrap"
                    aria-sort={sortBy === 'name' ? (sortOrder === 'asc' ? 'ascending' : 'descending') : 'none'}
                  >
                    <button
                      type="button"
                      onClick={() => handleSortColumn('name')}
                      className="inline-flex items-center gap-1 hover:text-surface-900 focus:outline-none focus:text-primary-700"
                    >
                      <span>Nama Proses</span>
                      <SortIcon active={sortBy === 'name'} order={sortOrder} />
                    </button>
                  </th>
                  <th className="px-4 py-3 font-semibold whitespace-nowrap">User</th>
                  <th className="px-4 py-3 font-semibold whitespace-nowrap">Status</th>
                  <th
                    className="px-4 py-3 font-semibold text-right whitespace-nowrap"
                    aria-sort={sortBy === 'ram' ? (sortOrder === 'asc' ? 'ascending' : 'descending') : 'none'}
                  >
                    <button
                      type="button"
                      onClick={() => handleSortColumn('ram')}
                      className="inline-flex items-center justify-end gap-1 ml-auto hover:text-surface-900 focus:outline-none focus:text-primary-700"
                    >
                      <span>RAM Usage</span>
                      <SortIcon active={sortBy === 'ram'} order={sortOrder} />
                    </button>
                  </th>
                  <th
                    className="px-4 py-3 font-semibold text-right whitespace-nowrap"
                    aria-sort={sortBy === 'cpu' ? (sortOrder === 'asc' ? 'ascending' : 'descending') : 'none'}
                  >
                    <button
                      type="button"
                      onClick={() => handleSortColumn('cpu')}
                      className="inline-flex items-center justify-end gap-1 ml-auto hover:text-surface-900 focus:outline-none focus:text-primary-700"
                    >
                      <span>CPU Usage</span>
                      <SortIcon active={sortBy === 'cpu'} order={sortOrder} />
                    </button>
                  </th>
                  <th
                    className="px-4 sm:px-6 py-3 font-semibold text-right whitespace-nowrap"
                    aria-sort={sortBy === 'network' ? (sortOrder === 'asc' ? 'ascending' : 'descending') : 'none'}
                  >
                    <button
                      type="button"
                      onClick={() => handleSortColumn('network')}
                      className="inline-flex items-center justify-end gap-1 ml-auto hover:text-surface-900 focus:outline-none focus:text-primary-700"
                    >
                      <span>Network Usage</span>
                      <SortIcon active={sortBy === 'network'} order={sortOrder} />
                    </button>
                  </th>
                </tr>
              </thead>
              <tbody className="divide-y divide-surface-100">
                {processes.map((proc) => (
                  <tr key={proc.pid} className="hover:bg-surface-50/70">
                    <td className="px-4 sm:px-6 py-2.5 text-xs font-mono text-surface-600 tabular-nums whitespace-nowrap">
                      {proc.pid}
                    </td>
                    <td className="px-4 py-2.5 font-semibold text-surface-900 max-w-[240px] truncate" title={proc.name}>
                      {proc.name}
                    </td>
                    <td className="px-4 py-2.5 text-xs text-surface-600 max-w-[140px] truncate" title={proc.username || '-'}>
                      {proc.username || '-'}
                    </td>
                    <td className="px-4 py-2.5 whitespace-nowrap">
                      {formatStatusBadge(proc.status)}
                    </td>
                    <td className="px-4 py-2.5 text-right tabular-nums whitespace-nowrap">
                      <span className="font-semibold text-surface-900">
                        {formatBytes(proc.rss_bytes)}
                      </span>
                      <span className="text-xs text-surface-500 ml-1.5">
                        ({Number(proc.memory_percent ?? 0).toFixed(2)}%)
                      </span>
                    </td>
                    <td className="px-4 py-2.5 text-right tabular-nums whitespace-nowrap">
                      <span
                        className={`font-semibold ${
                          proc.cpu_percent >= 50
                            ? 'text-danger-700'
                            : proc.cpu_percent >= 15
                            ? 'text-warning-700'
                            : 'text-surface-900'
                        }`}
                      >
                        {Number(proc.cpu_percent ?? 0).toFixed(1)}%
                      </span>
                    </td>
                    <td className="px-4 sm:px-6 py-2.5 text-right tabular-nums whitespace-nowrap">
                      {proc.net_connections > 0 ? (
                        <div className="inline-flex items-center gap-1.5">
                          <span className="font-semibold text-primary-700">
                            {proc.net_connections} soket
                          </span>
                          {proc.net_established > 0 && (
                            <span className="text-xs px-1.5 py-0.5 rounded bg-success-50 text-success-700 border border-success-200">
                              {proc.net_established} aktif
                            </span>
                          )}
                        </div>
                      ) : (
                        <span className="text-xs text-surface-400">0 soket</span>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </section>
    </AdminLayout>
  );
}
