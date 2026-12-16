import { useState } from 'react';
import { Link } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import {
  BuildingLibraryIcon,
  CheckBadgeIcon,
  ShieldCheckIcon,
  UsersIcon,
  PlusIcon,
  CpuChipIcon,
  CircleStackIcon,
  ArrowPathIcon,
  SignalIcon,
} from '@heroicons/react/24/outline';
import AdminLayout from '../../components/layout/AdminLayout';
import { superadminApi } from '../../api/endpoints';

function formatDate(iso) {
  if (!iso) return 'Unlimited';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return '-';
  return d.toLocaleDateString('id-ID', {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
  });
}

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

function formatUptime(totalSeconds) {
  if (totalSeconds == null || totalSeconds < 0) return '-';
  const sec = Math.floor(totalSeconds);
  const days = Math.floor(sec / 86400);
  const hours = Math.floor((sec % 86400) / 3600);
  const mins = Math.floor((sec % 3600) / 60);
  const remSec = sec % 60;
  if (days > 0) return `${days}h ${hours}j ${mins}m`;
  if (hours > 0) return `${hours}j ${mins}m ${remSec}d`;
  if (mins > 0) return `${mins}m ${remSec}d`;
  return `${remSec}d`;
}

function usageBarColor(pct) {
  if (pct >= 90) return 'bg-danger-600';
  if (pct >= 70) return 'bg-warning-500';
  return 'bg-primary-600';
}

function SchoolStatusBadge({ school }) {
  if (!school.is_active) {
    return (
      <span className="inline-flex px-2.5 py-0.5 rounded-full text-xs font-semibold bg-surface-100 text-surface-700 border border-surface-300">
        Nonaktif
      </span>
    );
  }
  if (school.is_expired) {
    return (
      <span className="inline-flex px-2.5 py-0.5 rounded-full text-xs font-semibold bg-danger-50 text-danger-700 border border-danger-200">
        Kedaluwarsa
      </span>
    );
  }
  return (
    <span className="inline-flex px-2.5 py-0.5 rounded-full text-xs font-semibold bg-success-50 text-success-700 border border-success-200">
      Aktif
    </span>
  );
}

export default function SuperAdminDashboardPage() {
  const [autoRefresh, setAutoRefresh] = useState(true);

  const { data, isLoading, isError, refetch } = useQuery({
    queryKey: ['superadmin-dashboard'],
    queryFn: superadminApi.getDashboard,
  });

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

  const stats = [
    {
      name: 'Total Sekolah',
      value: data?.total_schools ?? 0,
      icon: BuildingLibraryIcon,
      color: 'text-primary-600',
      bg: 'bg-primary-100',
      to: '/superadmin/schools',
    },
    {
      name: 'Sekolah Aktif',
      value: data?.active_schools ?? 0,
      icon: CheckBadgeIcon,
      color: 'text-success-600',
      bg: 'bg-success-100',
      to: '/superadmin/schools',
    },
    {
      name: 'Admin Sekolah',
      value: data?.total_school_admins ?? 0,
      icon: ShieldCheckIcon,
      color: 'text-accent-600',
      bg: 'bg-accent-100',
      to: '/superadmin/school-admins',
    },
    {
      name: 'Total Peserta',
      value: data?.total_students ?? 0,
      icon: UsersIcon,
      color: 'text-warning-600',
      bg: 'bg-warning-100',
      to: '/superadmin/schools',
    },
  ];

  const schools = data?.schools || [];
  const liveSummary = data?.live_summary || {};
  const liveSchools = data?.live_schools || [];
  const cpuPct = Math.min(100, Math.max(0, Number(metrics?.cpu?.usage_percent ?? 0)));
  const memPct = Math.min(100, Math.max(0, Number(metrics?.memory?.used_percent ?? 0)));

  return (
    <AdminLayout title="Dashboard Back-Office">
      <p className="text-surface-500 -mt-4 mb-6">
        Kelola daftar sekolah, administrator sekolah, batas siswa, masa aktif langganan, dan kondisi resource server.
      </p>

      {isError && (
        <div className="card p-4 mb-6 border-danger-200 bg-danger-50 flex items-center justify-between gap-4">
          <p className="text-sm text-danger-700 font-medium">
            Gagal memuat ringkasan back-office.
          </p>
          <button type="button" onClick={() => refetch()} className="btn btn-outline btn-sm">
            Coba Lagi
          </button>
        </div>
      )}

      <div className="grid grid-cols-1 gap-6 sm:grid-cols-2 lg:grid-cols-4 mb-8">
        {stats.map((stat) => {
          const Icon = stat.icon;
          return (
            <Link key={stat.name} to={stat.to} className="card p-6 flex items-center gap-4">
              <div className={`${stat.bg} ${stat.color} w-12 h-12 rounded-xl flex items-center justify-center shrink-0`}>
                <Icon className="w-6 h-6" aria-hidden="true" />
              </div>
              <div>
                <p className="text-sm font-medium text-surface-500">{stat.name}</p>
                <p className="text-2xl font-bold text-surface-900 tabular-nums">{stat.value}</p>
              </div>
            </Link>
          );
        })}
      </div>

      {/* System CPU & RAM Monitor */}
      <section className="card p-6 mb-8" aria-labelledby="system-monitor-heading">
        <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pb-4 mb-5 border-b border-surface-200">
          <div>
            <h2 id="system-monitor-heading" className="text-lg font-bold text-surface-900">
              Monitor Server (CPU &amp; RAM)
            </h2>
            <p className="text-xs text-surface-500 mt-0.5">
              Penggunaan resource host, proses backend Go, dan koneksi PostgreSQL secara langsung.
            </p>
          </div>
          <div className="flex items-center gap-3">
            <label className="inline-flex items-center gap-2 text-xs font-medium text-surface-700">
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
              onClick={() => refetchMetrics()}
              disabled={metricsFetching}
              className="btn btn-outline btn-sm"
            >
              <ArrowPathIcon
                className={`w-4 h-4 ${metricsFetching ? 'animate-spin' : ''}`}
                aria-hidden="true"
              />
              Segarkan
            </button>
          </div>
        </div>

        {metricsError ? (
          <div className="rounded-xl border border-danger-200 bg-danger-50 p-4 flex items-center justify-between gap-3">
            <p className="text-sm text-danger-700 font-medium">
              Gagal mengambil metrik CPU dan RAM server.
            </p>
            <button type="button" onClick={() => refetchMetrics()} className="btn btn-outline btn-sm">
              Coba Lagi
            </button>
          </div>
        ) : metricsLoading && !metrics ? (
          <div className="grid grid-cols-1 md:grid-cols-2 gap-6 animate-pulse">
            <div className="h-32 rounded-xl bg-surface-100" />
            <div className="h-32 rounded-xl bg-surface-100" />
          </div>
        ) : (
          <div className="space-y-5">
            <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
              {/* CPU Usage Card */}
              <div className="rounded-xl border border-surface-200 bg-surface-50/70 p-4 space-y-3">
                <div className="flex items-center justify-between">
                  <div className="flex items-center gap-2.5">
                    <div className="w-9 h-9 rounded-lg bg-primary-100 text-primary-700 flex items-center justify-center">
                      <CpuChipIcon className="w-5 h-5" aria-hidden="true" />
                    </div>
                    <div>
                      <p className="text-sm font-bold text-surface-900">Penggunaan CPU</p>
                      <p className="text-xs text-surface-500">
                        {metrics?.cpu?.cores_logical ?? '-'} logical core ({metrics?.cpu?.cores_physical ?? '-'} fisik)
                      </p>
                    </div>
                  </div>
                  <span className="text-xl font-bold text-surface-900 tabular-nums">
                    {cpuPct.toFixed(1)}%
                  </span>
                </div>

                <div
                  className="h-2.5 w-full rounded-full bg-surface-200 overflow-hidden"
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

                <div className="flex flex-wrap items-center justify-between gap-2 text-xs text-surface-600 pt-1">
                  <span>
                    Load Avg:{' '}
                    <strong className="text-surface-800 tabular-nums">
                      {metrics?.cpu?.load_1 != null
                        ? `${metrics.cpu.load_1} / ${metrics.cpu.load_5} / ${metrics.cpu.load_15}`
                        : '-'}
                    </strong>
                  </span>
                  <span>
                    Proses CBT:{' '}
                    <strong className="text-surface-800 tabular-nums">
                      {Number(metrics?.process?.cpu_percent ?? 0).toFixed(1)}%
                    </strong>
                  </span>
                </div>
              </div>

              {/* RAM Usage Card */}
              <div className="rounded-xl border border-surface-200 bg-surface-50/70 p-4 space-y-3">
                <div className="flex items-center justify-between">
                  <div className="flex items-center gap-2.5">
                    <div className="w-9 h-9 rounded-lg bg-accent-100 text-accent-700 flex items-center justify-center">
                      <CircleStackIcon className="w-5 h-5" aria-hidden="true" />
                    </div>
                    <div>
                      <p className="text-sm font-bold text-surface-900">Penggunaan RAM</p>
                      <p className="text-xs text-surface-500 tabular-nums">
                        {formatBytes(metrics?.memory?.used_bytes)} / {formatBytes(metrics?.memory?.total_bytes)}
                      </p>
                    </div>
                  </div>
                  <span className="text-xl font-bold text-surface-900 tabular-nums">
                    {memPct.toFixed(1)}%
                  </span>
                </div>

                <div
                  className="h-2.5 w-full rounded-full bg-surface-200 overflow-hidden"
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

                <div className="flex flex-wrap items-center justify-between gap-2 text-xs text-surface-600 pt-1">
                  <span>
                    Tersedia:{' '}
                    <strong className="text-surface-800 tabular-nums">
                      {formatBytes(metrics?.memory?.available_bytes)}
                    </strong>
                  </span>
                  <span>
                    RSS / Heap:{' '}
                    <strong className="text-surface-800 tabular-nums">
                      {formatBytes(metrics?.process?.rss_bytes)} / {formatBytes(metrics?.process?.heap_alloc_bytes)}
                    </strong>
                  </span>
                </div>
              </div>
            </div>

            {/* Runtime & DB Pool Strip */}
            <div className="grid grid-cols-2 sm:grid-cols-4 gap-3 pt-1 text-xs">
              <div className="rounded-lg border border-surface-200 px-3 py-2.5 bg-white">
                <p className="text-surface-500">Sistem / Runtime</p>
                <p className="font-semibold text-surface-900 mt-0.5 truncate">
                  {metrics?.process?.os || '-'} / {metrics?.process?.arch || '-'} ({metrics?.process?.go_version || '-'})
                </p>
              </div>
              <div className="rounded-lg border border-surface-200 px-3 py-2.5 bg-white">
                <p className="text-surface-500">Uptime Server</p>
                <p className="font-semibold text-surface-900 mt-0.5 tabular-nums">
                  {formatUptime(metrics?.process?.uptime_seconds)}
                </p>
              </div>
              <div className="rounded-lg border border-surface-200 px-3 py-2.5 bg-white">
                <p className="text-surface-500">Goroutines</p>
                <p className="font-semibold text-surface-900 mt-0.5 tabular-nums">
                  {metrics?.process?.goroutines ?? 0} aktif (PID {metrics?.process?.pid ?? '-'})
                </p>
              </div>
              <div className="rounded-lg border border-surface-200 px-3 py-2.5 bg-white">
                <p className="text-surface-500">Pool PostgreSQL</p>
                <p className="font-semibold text-surface-900 mt-0.5 tabular-nums">
                  {metrics?.database
                    ? `${metrics.database.acquired_conns} aktif / ${metrics.database.total_conns} total (maks ${metrics.database.max_conns})`
                    : '-'}
                </p>
              </div>
            </div>
          </div>
        )}
      </section>

      {/* Live Exams Overview */}
      <section className="card p-6 mb-8" aria-labelledby="live-exams-overview-heading">
        <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pb-4 mb-4 border-b border-surface-200">
          <div className="flex items-center gap-2.5">
            <div className="w-9 h-9 rounded-lg bg-danger-100 text-danger-700 flex items-center justify-center shrink-0">
              <SignalIcon className="w-5 h-5" aria-hidden="true" />
            </div>
            <div>
              <h2 id="live-exams-overview-heading" className="text-lg font-bold text-surface-900">
                Ujian Sedang Berlangsung
              </h2>
              <p className="text-xs text-surface-500">
                <span className="font-semibold text-surface-800 tabular-nums">
                  {liveSummary.active_schools_count ?? 0} sekolah
                </span>{' '}
                menjalankan{' '}
                <span className="font-semibold text-surface-800 tabular-nums">
                  {liveSummary.active_sessions_count ?? 0} sesi aktif
                </span>{' '}
                dengan{' '}
                <span className="font-semibold text-primary-700 tabular-nums">
                  {liveSummary.in_progress_students_count ?? 0} peserta mengerjakan
                </span>{' '}
                ({liveSummary.online_students_count ?? 0} online).
              </p>
            </div>
          </div>
          <Link to="/superadmin/live-exams" className="btn btn-outline btn-sm self-start sm:self-auto">
            Buka Pantauan Live
          </Link>
        </div>

        {liveSchools.length === 0 ? (
          <p className="text-sm text-surface-500 py-4 text-center">
            Saat ini belum ada sekolah yang memiliki sesi ujian aktif.
          </p>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-left text-sm">
              <thead className="bg-surface-50 text-surface-600 border-b border-surface-200">
                <tr>
                  <th className="px-4 py-2.5 font-semibold">Sekolah</th>
                  <th className="px-4 py-2.5 font-semibold text-right">Sesi Aktif</th>
                  <th className="px-4 py-2.5 font-semibold text-right">Terdaftar</th>
                  <th className="px-4 py-2.5 font-semibold text-right">Mengerjakan</th>
                  <th className="px-4 py-2.5 font-semibold text-right">Online</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-surface-100">
                {liveSchools.slice(0, 5).map((sc) => (
                  <tr key={sc.school_id} className="hover:bg-surface-50/60">
                    <td className="px-4 py-2.5">
                      <span className="font-semibold text-surface-900">{sc.school_name}</span>
                      {sc.school_code && (
                        <span className="ml-2 text-xs text-surface-500">({sc.school_code})</span>
                      )}
                    </td>
                    <td className="px-4 py-2.5 text-right tabular-nums font-semibold text-danger-700">
                      {sc.active_sessions_count}
                    </td>
                    <td className="px-4 py-2.5 text-right tabular-nums text-surface-700">
                      {sc.enrolled_students_count}
                    </td>
                    <td className="px-4 py-2.5 text-right tabular-nums font-semibold text-primary-700">
                      {sc.in_progress_students_count}
                    </td>
                    <td className="px-4 py-2.5 text-right tabular-nums font-semibold text-success-700">
                      {sc.online_students_count}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </section>

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        <div className="card p-6 lg:col-span-2">
          <div className="flex items-center justify-between mb-4">
            <h2 className="text-lg font-bold text-surface-900">Ringkasan Sekolah Terdaftar</h2>
            <Link to="/superadmin/schools" className="text-xs font-semibold text-primary-600 hover:underline">
              Lihat Semua Sekolah
            </Link>
          </div>
          <div className="overflow-x-auto">
            <table className="w-full text-left text-sm">
              <thead className="bg-surface-50 text-surface-600 border-b border-surface-200">
                <tr>
                  <th className="px-4 py-3 font-semibold">Sekolah</th>
                  <th className="px-4 py-3 font-semibold">Admin</th>
                  <th className="px-4 py-3 font-semibold">Kuota Siswa</th>
                  <th className="px-4 py-3 font-semibold">Masa Aktif</th>
                  <th className="px-4 py-3 font-semibold">Status</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-surface-100">
                {isLoading ? (
                  <tr>
                    <td colSpan={5} className="px-4 py-8 text-center text-surface-400">
                      Memuat data sekolah...
                    </td>
                  </tr>
                ) : schools.length === 0 ? (
                  <tr>
                    <td colSpan={5} className="px-4 py-8 text-center text-surface-400">
                      Belum ada sekolah terdaftar.
                    </td>
                  </tr>
                ) : (
                  schools.map((sc) => (
                    <tr key={sc.id} className="hover:bg-surface-50/60">
                      <td className="px-4 py-3">
                        <div className="font-semibold text-surface-900">{sc.name}</div>
                        {sc.code && (
                          <div className="text-xs text-surface-500">Kode: {sc.code}</div>
                        )}
                      </td>
                      <td className="px-4 py-3 tabular-nums text-surface-700">{sc.admins_count ?? 0}</td>
                      <td className="px-4 py-3 tabular-nums text-surface-700">
                        {sc.students_count ?? 0} / {sc.max_students ?? 'Unlimited'}
                      </td>
                      <td className="px-4 py-3 text-surface-600">{formatDate(sc.expired_at)}</td>
                      <td className="px-4 py-3">
                        <SchoolStatusBadge school={sc} />
                      </td>
                    </tr>
                  ))
                )}
              </tbody>
            </table>
          </div>
        </div>

        <div className="card p-6 space-y-4">
          <h2 className="text-lg font-bold text-surface-900">Aksi Cepat</h2>
          <div className="space-y-2.5">
            <Link to="/superadmin/schools" className="btn btn-primary w-full justify-start">
              <PlusIcon className="w-4 h-4" />
              Kelola &amp; Tambah Sekolah
            </Link>
            <Link to="/superadmin/school-admins" className="btn btn-outline w-full justify-start">
              <PlusIcon className="w-4 h-4" />
              Kelola Admin Sekolah
            </Link>
            <Link to="/superadmin/live-exams" className="btn btn-outline w-full justify-start">
              <SignalIcon className="w-4 h-4" />
              Pantau Ujian Berlangsung
            </Link>
          </div>
          <div className="pt-3 border-t border-surface-200 text-xs text-surface-500 space-y-1.5">
            <div>
              Sekolah Nonaktif: <strong className="text-surface-800">{data?.inactive_schools ?? 0}</strong>
            </div>
            <div>
              Sekolah Kedaluwarsa: <strong className="text-danger-700">{data?.expired_schools ?? 0}</strong>
            </div>
            <div>
              Total Akun Guru: <strong className="text-surface-800">{data?.total_teachers ?? 0}</strong>
            </div>
          </div>
        </div>
      </div>
    </AdminLayout>
  );
}
