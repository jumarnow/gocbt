import { useEffect, useMemo, useState } from 'react';
import { useSearchParams } from 'react-router-dom';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  MagnifyingGlassIcon,
  ArrowPathIcon,
  LockOpenIcon,
  CheckCircleIcon,
  DevicePhoneMobileIcon,
} from '@heroicons/react/24/outline';
import { toast } from 'sonner';
import AdminLayout from '../../components/layout/AdminLayout';
import Pagination from '../../components/common/Pagination';
import { createBackofficeApi } from '../../api/endpoints';
import { useAuthStore } from '../../stores/useAuthStore';

function formatMs(ms) {
  const s = Math.max(0, Math.floor((ms || 0) / 1000));
  const h = Math.floor(s / 3600);
  const m = Math.floor((s % 3600) / 60);
  const sec = s % 60;
  return `${String(h).padStart(2, '0')}:${String(m).padStart(2, '0')}:${String(sec).padStart(2, '0')}`;
}

const STATUS_BADGE = {
  online: 'bg-success-100 text-success-700',
  offline: 'bg-surface-200 text-surface-700',
  belum_mulai: 'bg-surface-100 text-surface-500',
  diblokir: 'bg-danger-100 text-danger-700',
  selesai: 'bg-primary-100 text-primary-700',
};

const STATUS_LABEL = {
  online: 'Online',
  offline: 'Offline',
  belum_mulai: 'Belum Mulai',
  diblokir: 'Diblokir',
  selesai: 'Selesai',
};

export default function LiveMonitoringPage() {
  const [searchParams] = useSearchParams();
  const { user } = useAuthStore();
  const role = user?.role || 'admin';
  const boApi = useMemo(() => createBackofficeApi(role), [role]);
  const queryClient = useQueryClient();

  const [sessionId, setSessionId] = useState(searchParams.get('session') || '');
  const [search, setSearch] = useState('');
  const [statusFilter, setStatusFilter] = useState('');
  const [page, setPage] = useState(1);
  const [autoPoll, setAutoPoll] = useState(true);

  const { data: sessions = [] } = useQuery({
    queryKey: ['monitoring-sessions', role],
    queryFn: boApi.listMonitoringSessions,
  });

  useEffect(() => {
    if (!sessionId && sessions.length > 0) {
      setSessionId(String(sessions[0].id));
    }
  }, [sessionId, sessions]);

  const { data, isLoading, refetch } = useQuery({
    queryKey: ['monitoring-detail', role, sessionId, search, statusFilter, page],
    queryFn: () =>
      boApi.getSessionMonitoring(sessionId, {
        search,
        status: statusFilter,
        page,
        per_page: 20,
      }),
    enabled: Boolean(sessionId),
    refetchInterval: autoPoll ? 5000 : false,
  });

  const unblockMut = useMutation({
    mutationFn: (gradeId) => boApi.unblockStudent(gradeId),
    onSuccess: (res) => {
      toast.success(res.message || 'Blokir dibuka.');
      queryClient.invalidateQueries({ queryKey: ['monitoring-detail'] });
    },
    onError: (err) => toast.error(err.response?.data?.message || 'Gagal membuka blokir.'),
  });

  const finalizeMut = useMutation({
    mutationFn: (gradeId) => boApi.finalizeStudent(gradeId),
    onSuccess: (res) => {
      toast.success(res.message || 'Ujian siswa difinalisasi.');
      queryClient.invalidateQueries({ queryKey: ['monitoring-detail'] });
    },
    onError: (err) => toast.error(err.response?.data?.message || 'Gagal finalisasi.'),
  });

  const resetLoginMut = useMutation({
    mutationFn: (studentId) => boApi.resetStudentLogin(studentId),
    onSuccess: (res) => {
      toast.success(res.message || 'Sesi login direset.');
      queryClient.invalidateQueries({ queryKey: ['monitoring-detail'] });
    },
    onError: (err) => toast.error(err.response?.data?.message || 'Gagal reset sesi login.'),
  });

  const stats = data?.stats || { total: 0, online: 0, offline: 0, violations: 0, finished: 0 };
  const participants = data?.participants || [];
  const meta = data?.meta;

  return (
    <AdminLayout title="Live Monitoring Ujian">
      <div className="flex flex-wrap items-center justify-between gap-3 mb-6">
        <select
          value={sessionId}
          onChange={(e) => {
            setSessionId(e.target.value);
            setPage(1);
          }}
          className="form-select max-w-md"
        >
          <option value="">-- Pilih Sesi Ujian --</option>
          {sessions.map((s) => (
            <option key={s.id} value={s.id}>
              {s.title} — {s.exam?.title} (Token: {s.token})
            </option>
          ))}
        </select>

        <div className="flex items-center gap-3">
          <label className="inline-flex items-center gap-2 text-sm text-surface-700 cursor-pointer">
            <input type="checkbox" checked={autoPoll} onChange={(e) => setAutoPoll(e.target.checked)} />
            Auto Refresh (5s)
          </label>
          <button type="button" onClick={() => refetch()} className="btn btn-outline btn-sm">
            <ArrowPathIcon className="w-4 h-4" />
            Refresh
          </button>
        </div>
      </div>

      {/* Stats */}
      <div className="grid grid-cols-2 lg:grid-cols-4 gap-4 mb-6">
        <div className="card p-4">
          <span className="text-xs text-surface-500">Total Peserta</span>
          <p className="text-2xl font-bold text-surface-900">{stats.total}</p>
        </div>
        <div className="card p-4">
          <span className="text-xs text-success-600 font-semibold">Online Aktif</span>
          <p className="text-2xl font-bold text-success-700">{stats.online}</p>
        </div>
        <div className="card p-4">
          <span className="text-xs text-surface-500">Offline / Selesai</span>
          <p className="text-2xl font-bold text-surface-700">
            {stats.offline} / <span className="text-primary-600">{stats.finished}</span>
          </p>
        </div>
        <div className="card p-4">
          <span className="text-xs text-danger-600 font-semibold">Akumulasi Pelanggaran</span>
          <p className="text-2xl font-bold text-danger-600">{stats.violations}</p>
        </div>
      </div>

      <div className="card overflow-hidden">
        <div className="p-4 border-b border-surface-200 flex flex-wrap gap-3 justify-between items-center">
          <div className="relative flex-1 min-w-[200px] max-w-xs">
            <MagnifyingGlassIcon className="w-4 h-4 text-surface-400 absolute left-3 top-1/2 -translate-y-1/2" />
            <input
              type="text"
              value={search}
              onChange={(e) => {
                setSearch(e.target.value);
                setPage(1);
              }}
              placeholder="Cari nama atau NISN..."
              className="form-input pl-9 py-2"
            />
          </div>

          <select
            value={statusFilter}
            onChange={(e) => {
              setStatusFilter(e.target.value);
              setPage(1);
            }}
            className="form-select w-44 py-2"
          >
            <option value="">Semua Status</option>
            <option value="online">Online</option>
            <option value="offline">Offline</option>
            <option value="belum_mulai">Belum Mulai</option>
            <option value="diblokir">Diblokir</option>
            <option value="selesai">Selesai</option>
          </select>
        </div>

        <div className="overflow-x-auto">
          <table className="w-full text-left text-sm">
            <thead className="bg-surface-50 text-surface-600 border-b border-surface-200">
              <tr>
                <th className="px-4 py-3 font-semibold">Peserta</th>
                <th className="px-4 py-3 font-semibold">Status</th>
                <th className="px-4 py-3 font-semibold">Progress</th>
                <th className="px-4 py-3 font-semibold">Sisa Waktu</th>
                <th className="px-4 py-3 font-semibold">Pelanggaran</th>
                <th className="px-4 py-3 font-semibold text-right">Kontrol</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-surface-100">
              {isLoading ? (
                <tr>
                  <td colSpan={6} className="px-4 py-8 text-center text-surface-400">
                    Memuat monitoring...
                  </td>
                </tr>
              ) : participants.length === 0 ? (
                <tr>
                  <td colSpan={6} className="px-4 py-8 text-center text-surface-400">
                    Tidak ada peserta pada filter ini.
                  </td>
                </tr>
              ) : (
                participants.map((p) => (
                  <tr key={p.student_id} className="hover:bg-surface-50/60">
                    <td className="px-4 py-3">
                      <div className="font-semibold text-surface-900">{p.name}</div>
                      <div className="text-xs text-surface-500">
                        {p.nisn} • {p.classroom}
                      </div>
                    </td>
                    <td className="px-4 py-3">
                      <span className={`px-2.5 py-0.5 rounded-full text-xs font-semibold ${STATUS_BADGE[p.status]}`}>
                        {STATUS_LABEL[p.status] || p.status}
                      </span>
                    </td>
                    <td className="px-4 py-3 text-xs">
                      <div className="font-semibold text-surface-800">
                        {p.answered_count} / {p.total_questions} Soal
                      </div>
                    </td>
                    <td className="px-4 py-3 font-mono text-xs text-surface-700">
                      {p.status === 'selesai' ? 'Selesai' : formatMs(p.remaining_ms)}
                    </td>
                    <td className="px-4 py-3">
                      {p.leave_count > 0 ? (
                        <span className="px-2 py-0.5 rounded bg-danger-50 text-danger-700 font-bold text-xs">
                          {p.leave_count}x keluar
                        </span>
                      ) : (
                        <span className="text-xs text-surface-400">0</span>
                      )}
                    </td>
                    <td className="px-4 py-3 text-right space-x-1">
                      {p.is_blocked && p.grade_id && (
                        <button
                          type="button"
                          onClick={() => unblockMut.mutate(p.grade_id)}
                          className="btn btn-outline btn-sm px-2 text-success-700"
                          title="Buka Blokir"
                        >
                          <LockOpenIcon className="w-4 h-4" />
                        </button>
                      )}
                      {p.grade_id && p.status !== 'selesai' && p.status !== 'belum_mulai' && (
                        <button
                          type="button"
                          onClick={() => {
                            if (confirm(`Paksa selesaikan ujian ${p.name}?`)) {
                              finalizeMut.mutate(p.grade_id);
                            }
                          }}
                          className="btn btn-outline btn-sm px-2 text-primary-700"
                          title="Force Finalize"
                        >
                          <CheckCircleIcon className="w-4 h-4" />
                        </button>
                      )}
                      {p.has_login_session && (
                        <button
                          type="button"
                          onClick={() => {
                            if (confirm(`Reset sesi login perangkat ${p.name}?`)) {
                              resetLoginMut.mutate(p.student_id);
                            }
                          }}
                          className="btn btn-outline btn-sm px-2 text-warning-700"
                          title="Reset Login Perangkat"
                        >
                          <DevicePhoneMobileIcon className="w-4 h-4" />
                        </button>
                      )}
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>

        <Pagination meta={meta} onPageChange={setPage} />
      </div>
    </AdminLayout>
  );
}
