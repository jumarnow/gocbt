import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import {
  BuildingLibraryIcon,
  ClockIcon,
  UsersIcon,
  CheckCircleIcon,
  MagnifyingGlassIcon,
  ArrowPathIcon,
  SignalIcon,
} from '@heroicons/react/24/outline';
import AdminLayout from '../../components/layout/AdminLayout';
import { superadminApi } from '../../api/endpoints';

function formatTimeRange(startIso, endIso) {
  const start = new Date(startIso);
  const end = new Date(endIso);
  if (Number.isNaN(start.getTime()) || Number.isNaN(end.getTime())) return '-';
  const opts = {
    day: '2-digit',
    month: 'short',
    hour: '2-digit',
    minute: '2-digit',
  };
  return `${start.toLocaleString('id-ID', opts)} - ${end.toLocaleTimeString('id-ID', {
    hour: '2-digit',
    minute: '2-digit',
  })}`;
}

export default function LiveExamsPage() {
  const [q, setQ] = useState('');
  const [autoRefresh, setAutoRefresh] = useState(true);

  const { data, isLoading, isFetching, isError, refetch } = useQuery({
    queryKey: ['superadmin-live-exams', q],
    queryFn: () => superadminApi.getLiveExams({ q: q.trim() || undefined }),
    refetchInterval: autoRefresh ? 5000 : false,
  });

  const summary = data?.summary || {};
  const schools = data?.schools || [];

  const kpis = [
    {
      name: 'Sekolah Sedang Ujian',
      value: summary.active_schools_count ?? 0,
      icon: BuildingLibraryIcon,
      color: 'text-primary-600',
      bg: 'bg-primary-100',
    },
    {
      name: 'Sesi Ujian Aktif',
      value: summary.active_sessions_count ?? 0,
      icon: ClockIcon,
      color: 'text-accent-600',
      bg: 'bg-accent-100',
    },
    {
      name: 'Peserta Mengerjakan',
      value: summary.in_progress_students_count ?? 0,
      sub: `${summary.online_students_count ?? 0} online saat ini`,
      icon: SignalIcon,
      color: 'text-danger-600',
      bg: 'bg-danger-100',
    },
    {
      name: 'Peserta Selesai',
      value: summary.finished_students_count ?? 0,
      sub: `dari ${summary.enrolled_students_count ?? 0} terdaftar`,
      icon: CheckCircleIcon,
      color: 'text-success-600',
      bg: 'bg-success-100',
    },
  ];

  return (
    <AdminLayout title="Ujian Sedang Berlangsung">
      <p className="text-surface-500 -mt-4 mb-6">
        Pantau sekolah yang sedang melaksanakan ujian, jumlah sesi aktif, serta peserta yang sedang mengerjakan secara langsung.
      </p>

      <div className="grid grid-cols-1 gap-6 sm:grid-cols-2 lg:grid-cols-4 mb-6">
        {kpis.map((item) => {
          const Icon = item.icon;
          return (
            <div key={item.name} className="card p-5 flex items-center gap-4">
              <div className={`${item.bg} ${item.color} w-12 h-12 rounded-xl flex items-center justify-center shrink-0`}>
                <Icon className="w-6 h-6" aria-hidden="true" />
              </div>
              <div className="min-w-0">
                <p className="text-sm font-medium text-surface-500 truncate">{item.name}</p>
                <p className="text-2xl font-bold text-surface-900 tabular-nums">{item.value}</p>
                {item.sub && <p className="text-xs text-surface-500 mt-0.5 tabular-nums">{item.sub}</p>}
              </div>
            </div>
          );
        })}
      </div>

      {/* Filter & Refresh Controls */}
      <div className="card p-4 mb-6 flex flex-col sm:flex-row gap-3 justify-between items-stretch sm:items-center">
        <div className="relative flex-1 max-w-md">
          <MagnifyingGlassIcon className="w-4 h-4 text-surface-400 absolute left-3 top-1/2 -translate-y-1/2" aria-hidden="true" />
          <input
            type="text"
            value={q}
            onChange={(e) => setQ(e.target.value)}
            placeholder="Cari sekolah, kode, paket ujian, atau nama sesi..."
            aria-label="Cari sekolah atau sesi ujian"
            className="form-input pl-9 py-2"
          />
        </div>

        <div className="flex items-center gap-3 justify-end">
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
            onClick={() => refetch()}
            disabled={isFetching}
            className="btn btn-outline btn-sm"
          >
            <ArrowPathIcon
              className={`w-4 h-4 ${isFetching ? 'animate-spin' : ''}`}
              aria-hidden="true"
            />
            Segarkan
          </button>
        </div>
      </div>

      {isError && (
        <div className="card p-4 mb-6 border-danger-200 bg-danger-50 flex items-center justify-between gap-4">
          <p className="text-sm text-danger-700 font-medium">
            Gagal memuat daftar ujian yang sedang berlangsung.
          </p>
          <button type="button" onClick={() => refetch()} className="btn btn-outline btn-sm">
            Coba Lagi
          </button>
        </div>
      )}

      {isLoading ? (
        <div className="space-y-4">
          <div className="card p-6 h-36 animate-pulse bg-surface-100" />
          <div className="card p-6 h-36 animate-pulse bg-surface-100" />
        </div>
      ) : schools.length === 0 ? (
        <div className="card p-10 text-center">
          <UsersIcon className="w-10 h-10 text-surface-300 mx-auto mb-3" aria-hidden="true" />
          <h2 className="text-base font-bold text-surface-800">
            Tidak ada ujian yang sedang berlangsung
          </h2>
          <p className="text-sm text-surface-500 mt-1">
            {q.trim()
              ? 'Tidak ditemukan sekolah atau sesi ujian yang cocok dengan pencarian Anda.'
              : 'Saat ini belum ada sekolah yang memiliki sesi ujian aktif.'}
          </p>
        </div>
      ) : (
        <div className="space-y-5">
          {schools.map((school) => (
            <section key={school.school_id} className="card overflow-hidden">
              <div className="p-4 sm:px-6 bg-surface-50 border-b border-surface-200 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
                <div>
                  <div className="flex items-center gap-2.5 flex-wrap">
                    <h2 className="text-base font-bold text-surface-900">{school.school_name}</h2>
                    {school.school_code && (
                      <span className="inline-flex px-2 py-0.5 rounded-md text-xs font-medium bg-white text-surface-600 border border-surface-200">
                        {school.school_code}
                      </span>
                    )}
                    <span className="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full text-xs font-semibold bg-danger-50 text-danger-700 border border-danger-200">
                      <span className="w-1.5 h-1.5 bg-danger-500 rounded-full animate-pulse" />
                      {school.active_sessions_count} Sesi Aktif
                    </span>
                  </div>
                </div>

                <div className="flex flex-wrap items-center gap-4 text-xs text-surface-600">
                  <span>
                    Terdaftar: <strong className="text-surface-900 tabular-nums">{school.enrolled_students_count}</strong>
                  </span>
                  <span>
                    Mengerjakan: <strong className="text-primary-700 tabular-nums">{school.in_progress_students_count}</strong>
                  </span>
                  <span>
                    Online: <strong className="text-success-700 tabular-nums">{school.online_students_count}</strong>
                  </span>
                  <span>
                    Selesai: <strong className="text-surface-900 tabular-nums">{school.finished_students_count}</strong>
                  </span>
                </div>
              </div>

              <div className="overflow-x-auto">
                <table className="w-full text-left text-sm">
                  <thead className="bg-white text-surface-600 border-b border-surface-200">
                    <tr>
                      <th className="px-4 sm:px-6 py-3 font-semibold">Sesi Ujian</th>
                      <th className="px-4 py-3 font-semibold">Paket &amp; Mapel</th>
                      <th className="px-4 py-3 font-semibold">Jadwal</th>
                      <th className="px-4 py-3 font-semibold text-right">Terdaftar</th>
                      <th className="px-4 py-3 font-semibold text-right">Mengerjakan</th>
                      <th className="px-4 py-3 font-semibold text-right">Online</th>
                      <th className="px-4 sm:px-6 py-3 font-semibold text-right">Selesai</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-surface-100">
                    {(school.sessions || []).map((sess) => (
                      <tr key={sess.id} className="hover:bg-surface-50/60">
                        <td className="px-4 sm:px-6 py-3 font-semibold text-surface-900">{sess.title}</td>
                        <td className="px-4 py-3">
                          <div className="text-surface-800 font-medium">{sess.exam_title}</div>
                          <div className="text-xs text-surface-500">{sess.lesson_title}</div>
                        </td>
                        <td className="px-4 py-3 text-xs text-surface-600 whitespace-nowrap">
                          {formatTimeRange(sess.start_time, sess.end_time)}
                        </td>
                        <td className="px-4 py-3 text-right tabular-nums text-surface-700">
                          {sess.enrolled_count}
                        </td>
                        <td className="px-4 py-3 text-right tabular-nums font-semibold text-primary-700">
                          {sess.in_progress_count}
                        </td>
                        <td className="px-4 py-3 text-right tabular-nums font-semibold text-success-700">
                          {sess.online_count}
                        </td>
                        <td className="px-4 sm:px-6 py-3 text-right tabular-nums text-surface-700">
                          {sess.finished_count}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </section>
          ))}
        </div>
      )}
    </AdminLayout>
  );
}
