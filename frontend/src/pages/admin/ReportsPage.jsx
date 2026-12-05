import { useMemo, useState } from 'react';
import { Link } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import { ChartBarIcon } from '@heroicons/react/24/outline';
import AdminLayout from '../../components/layout/AdminLayout';
import Pagination from '../../components/common/Pagination';
import { createBackofficeApi } from '../../api/endpoints';
import { useAuthStore } from '../../stores/useAuthStore';

export default function ReportsPage() {
  const { user } = useAuthStore();
  const role = user?.role || 'admin';
  const basePath = role === 'guru' ? '/guru' : '/admin';
  const boApi = useMemo(() => createBackofficeApi(role), [role]);

  const [lesson, setLesson] = useState('');
  const [classroom, setClassroom] = useState('');
  const [status, setStatus] = useState('');
  const [page, setPage] = useState(1);

  const { data, isLoading } = useQuery({
    queryKey: ['reports', role, lesson, classroom, status, page],
    queryFn: () =>
      boApi.listReports({
        lesson: lesson || undefined,
        classroom: classroom || undefined,
        status: status || undefined,
        page,
      }),
  });

  const exams = data?.exams || [];
  const lessons = data?.unique_lessons || [];
  const classrooms = data?.unique_classrooms || [];
  const meta = data?.meta;

  return (
    <AdminLayout title="Laporan Hasil Ujian">
      <div className="card overflow-hidden">
        <div className="p-4 border-b border-surface-200 flex flex-wrap gap-3 items-center">
          <select
            value={lesson}
            onChange={(e) => {
              setLesson(e.target.value);
              setPage(1);
            }}
            className="form-select w-48 py-2"
          >
            <option value="">Semua Mata Pelajaran</option>
            {lessons.map((l) => (
              <option key={l.id} value={l.title}>
                {l.title}
              </option>
            ))}
          </select>

          <select
            value={classroom}
            onChange={(e) => {
              setClassroom(e.target.value);
              setPage(1);
            }}
            className="form-select w-44 py-2"
          >
            <option value="">Semua Kelas</option>
            {classrooms.map((c) => (
              <option key={c.id} value={c.title}>
                {c.title}
              </option>
            ))}
          </select>

          <select
            value={status}
            onChange={(e) => {
              setStatus(e.target.value);
              setPage(1);
            }}
            className="form-select w-40 py-2"
          >
            <option value="">Semua Status</option>
            <option value="berlangsung">Berlangsung</option>
            <option value="selesai">Selesai</option>
          </select>
        </div>

        <div className="overflow-x-auto">
          <table className="w-full text-left text-sm">
            <thead className="bg-surface-50 text-surface-600 border-b border-surface-200">
              <tr>
                <th className="px-4 py-3 font-semibold">Judul Ujian</th>
                <th className="px-4 py-3 font-semibold">Mapel</th>
                <th className="px-4 py-3 font-semibold">Kelas</th>
                <th className="px-4 py-3 font-semibold">Peserta</th>
                <th className="px-4 py-3 font-semibold">Status</th>
                <th className="px-4 py-3 font-semibold text-right w-36">Aksi</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-surface-100">
              {isLoading ? (
                <tr>
                  <td colSpan={6} className="px-4 py-8 text-center text-surface-400">
                    Memuat laporan...
                  </td>
                </tr>
              ) : exams.length === 0 ? (
                <tr>
                  <td colSpan={6} className="px-4 py-8 text-center text-surface-400">
                    Belum ada data laporan ujian.
                  </td>
                </tr>
              ) : (
                exams.map((ex) => (
                  <tr key={ex.id} className="hover:bg-surface-50/60">
                    <td className="px-4 py-3 font-semibold text-surface-900">{ex.title}</td>
                    <td className="px-4 py-3 text-surface-700">{ex.lesson?.title || '-'}</td>
                    <td className="px-4 py-3">
                      <div className="flex flex-wrap gap-1">
                        {(ex.classrooms || []).map((c) => (
                          <span
                            key={c.id}
                            className="px-2 py-0.5 rounded-full text-xs bg-surface-100 text-surface-700"
                          >
                            {c.title}
                          </span>
                        ))}
                      </div>
                    </td>
                    <td className="px-4 py-3">{ex.grades_count} Siswa</td>
                    <td className="px-4 py-3">
                      <span
                        className={`px-2.5 py-0.5 rounded-full text-xs font-semibold ${
                          ex.status === 'berlangsung'
                            ? 'bg-success-100 text-success-700'
                            : 'bg-surface-100 text-surface-600'
                        }`}
                      >
                        {ex.status === 'berlangsung' ? 'Berlangsung' : 'Selesai'}
                      </span>
                    </td>
                    <td className="px-4 py-3 text-right">
                      <Link to={`${basePath}/reports/${ex.id}`} className="btn btn-primary btn-sm">
                        <ChartBarIcon className="w-4 h-4" />
                        Lihat Nilai
                      </Link>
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
