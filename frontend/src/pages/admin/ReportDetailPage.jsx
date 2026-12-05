import { useMemo, useState } from 'react';
import { Link, useParams } from 'react-router-dom';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  ArrowLeftIcon,
  ArrowDownTrayIcon,
  MagnifyingGlassCircleIcon,
  LockOpenIcon,
  CheckCircleIcon,
} from '@heroicons/react/24/outline';
import { toast } from 'sonner';
import AdminLayout from '../../components/layout/AdminLayout';
import Pagination from '../../components/common/Pagination';
import { createBackofficeApi } from '../../api/endpoints';
import { useAuthStore } from '../../stores/useAuthStore';

export default function ReportDetailPage() {
  const { id } = useParams();
  const { user } = useAuthStore();
  const role = user?.role || 'admin';
  const basePath = role === 'guru' ? '/guru' : '/admin';
  const boApi = useMemo(() => createBackofficeApi(role), [role]);
  const queryClient = useQueryClient();

  const [classroomId, setClassroomId] = useState('');
  const [page, setPage] = useState(1);

  const { data, isLoading } = useQuery({
    queryKey: ['report-detail', role, id, classroomId, page],
    queryFn: () =>
      boApi.getReportDetail(id, {
        classroom_id: classroomId || undefined,
        page,
        per_page: 20,
      }),
  });

  const unblockMut = useMutation({
    mutationFn: (gradeId) => boApi.unblockStudent(gradeId),
    onSuccess: (res) => {
      toast.success(res.message || 'Blokir direset.');
      queryClient.invalidateQueries({ queryKey: ['report-detail', role, id] });
    },
    onError: (err) => toast.error(err.response?.data?.message || 'Gagal membuka blokir.'),
  });

  const finalizeMut = useMutation({
    mutationFn: (gradeId) => boApi.finalizeStudent(gradeId),
    onSuccess: (res) => {
      toast.success(res.message || 'Ujian difinalisasi.');
      queryClient.invalidateQueries({ queryKey: ['report-detail', role, id] });
    },
    onError: (err) => toast.error(err.response?.data?.message || 'Gagal finalisasi.'),
  });

  const handleExport = async () => {
    try {
      const blob = await boApi.exportReportExcel({
        exam_id: id,
        classroom_id: classroomId || undefined,
      });
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = `Laporan-${exam?.title || 'Ujian'}.xlsx`;
      a.click();
      URL.revokeObjectURL(url);
    } catch {
      toast.error('Gagal mengekspor Excel.');
    }
  };

  const exam = data?.exam;
  const grades = data?.grades || [];
  const stats = data?.stats || { total: 0, avg: '-', highest: '-', lowest: '-' };
  const meta = data?.meta;

  return (
    <AdminLayout title={exam ? `Laporan: ${exam.title}` : 'Detail Laporan Ujian'}>
      <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
        <Link
          to={`${basePath}/reports`}
          className="inline-flex items-center gap-1.5 text-sm font-medium text-surface-500 hover:text-surface-900"
        >
          <ArrowLeftIcon className="w-4 h-4" />
          Kembali ke Laporan
        </Link>

        <div className="flex items-center gap-2">
          <select
            value={classroomId}
            onChange={(e) => {
              setClassroomId(e.target.value);
              setPage(1);
            }}
            className="form-select w-44 py-2"
          >
            <option value="">Semua Kelas</option>
            {(exam?.classrooms || []).map((c) => (
              <option key={c.id} value={c.id}>
                {c.title}
              </option>
            ))}
          </select>

          <button type="button" onClick={handleExport} className="btn btn-success btn-sm">
            <ArrowDownTrayIcon className="w-4 h-4" />
            Export Excel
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
          <span className="text-xs text-surface-500">Rata-rata Nilai</span>
          <p className="text-2xl font-bold text-primary-700">{stats.avg}</p>
        </div>
        <div className="card p-4">
          <span className="text-xs text-surface-500">Nilai Tertinggi</span>
          <p className="text-2xl font-bold text-success-600">{stats.highest}</p>
        </div>
        <div className="card p-4">
          <span className="text-xs text-surface-500">Nilai Terendah</span>
          <p className="text-2xl font-bold text-danger-600">{stats.lowest}</p>
        </div>
      </div>

      <div className="card overflow-hidden">
        <div className="overflow-x-auto">
          <table className="w-full text-left text-sm">
            <thead className="bg-surface-50 text-surface-600 border-b border-surface-200">
              <tr>
                <th className="px-4 py-3 font-semibold">Siswa</th>
                <th className="px-4 py-3 font-semibold">Kelas & Sesi</th>
                <th className="px-4 py-3 font-semibold">Benar</th>
                <th className="px-4 py-3 font-semibold">Nilai</th>
                <th className="px-4 py-3 font-semibold">Status</th>
                <th className="px-4 py-3 font-semibold text-right">Aksi</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-surface-100">
              {isLoading ? (
                <tr>
                  <td colSpan={6} className="px-4 py-8 text-center text-surface-400">
                    Memuat data nilai...
                  </td>
                </tr>
              ) : grades.length === 0 ? (
                <tr>
                  <td colSpan={6} className="px-4 py-8 text-center text-surface-400">
                    Belum ada nilai peserta.
                  </td>
                </tr>
              ) : (
                grades.map((g) => (
                  <tr key={g.id} className="hover:bg-surface-50/60">
                    <td className="px-4 py-3">
                      <div className="font-semibold text-surface-900">{g.student?.name}</div>
                      <div className="text-xs font-mono text-surface-500">{g.student?.nisn}</div>
                    </td>
                    <td className="px-4 py-3 text-xs text-surface-600">
                      <div className="font-semibold">{g.student?.classroom?.title}</div>
                      <div>{g.exam_session?.title}</div>
                    </td>
                    <td className="px-4 py-3">{g.total_correct}</td>
                    <td className="px-4 py-3 font-bold text-primary-700">{g.grade}</td>
                    <td className="px-4 py-3 space-y-1">
                      {g.is_blocked ? (
                        <span className="inline-flex px-2 py-0.5 rounded-full text-xs font-semibold bg-danger-100 text-danger-700">
                          Diblokir ({g.leave_count}x)
                        </span>
                      ) : g.end_time ? (
                        <span className="inline-flex px-2 py-0.5 rounded-full text-xs font-semibold bg-success-100 text-success-700">
                          Selesai
                        </span>
                      ) : g.start_time ? (
                        <span className="inline-flex px-2 py-0.5 rounded-full text-xs font-semibold bg-warning-100 text-warning-800">
                          Mengerjakan
                        </span>
                      ) : (
                        <span className="inline-flex px-2 py-0.5 rounded-full text-xs bg-surface-100 text-surface-600">
                          Belum Mulai
                        </span>
                      )}
                      {g.pending_manual > 0 && (
                        <div className="text-[11px] font-semibold text-warning-700">
                          {g.pending_manual} belum dikoreksi
                        </div>
                      )}
                    </td>
                    <td className="px-4 py-3 text-right space-x-1">
                      <Link
                        to={`${basePath}/reports/${id}/analyze/${g.student_id}`}
                        className="btn btn-outline btn-sm px-2.5"
                        title="Analisis & Koreksi"
                      >
                        <MagnifyingGlassCircleIcon className="w-4 h-4 text-primary-600" />
                      </Link>
                      {g.is_blocked && (
                        <button
                          type="button"
                          onClick={() => unblockMut.mutate(g.id)}
                          className="btn btn-outline btn-sm px-2.5 text-success-700"
                          title="Buka Blokir"
                        >
                          <LockOpenIcon className="w-4 h-4" />
                        </button>
                      )}
                      {!g.end_time && (
                        <button
                          type="button"
                          onClick={() => {
                            if (confirm(`Finalisasi ujian ${g.student?.name}?`)) {
                              finalizeMut.mutate(g.id);
                            }
                          }}
                          className="btn btn-outline btn-sm px-2.5 text-accent-700"
                          title="Finalisasi"
                        >
                          <CheckCircleIcon className="w-4 h-4" />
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
