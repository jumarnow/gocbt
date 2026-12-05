import { Link } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import {
  ClockIcon,
  AcademicCapIcon,
  CheckCircleIcon,
  LockClosedIcon,
  PlayIcon,
} from '@heroicons/react/24/outline';
import StudentLayout from '../../components/layout/StudentLayout';
import { studentApi } from '../../api/student.api';

function formatDateTime(iso) {
  if (!iso) return '-';
  return new Date(iso).toLocaleString('id-ID', {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  });
}

export default function StudentDashboardPage() {
  const { data: items = [], isLoading } = useQuery({
    queryKey: ['student-dashboard'],
    queryFn: studentApi.getDashboard,
  });

  return (
    <StudentLayout>
      <div className="mb-6">
        <h1 className="text-2xl font-bold text-surface-900">Daftar Ujian Anda</h1>
        <p className="text-sm text-surface-500 mt-1">
          Pilih sesi ujian yang aktif di bawah ini untuk memulai atau melihat hasil.
        </p>
      </div>

      {isLoading ? (
        <div className="card p-10 text-center text-surface-400">Memuat jadwal ujian...</div>
      ) : items.length === 0 ? (
        <div className="card p-10 text-center text-surface-500">
          Belum ada ujian yang dijadwalkan untuk akun Anda.
        </div>
      ) : (
        <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
          {items.map((item) => {
            const { exam_group, exam, exam_session, grade, manual_pending_count } = item;
            const now = Date.now();
            const start = new Date(exam_session.start_time).getTime();
            const end = new Date(exam_session.end_time).getTime();

            const isBlocked = Boolean(grade.is_blocked);
            const isEnded = Boolean(grade.end_time);
            const isInProgress = Boolean(grade.start_time) && !isEnded;
            const isWindowOpen = now >= start && now <= end;
            const isExpiredWindow = now > end;

            return (
              <div key={exam_group.id} className="card overflow-hidden flex flex-col">
                <div className="p-5 flex-1 space-y-3">
                  <div className="flex items-start justify-between gap-3">
                    <div>
                      <span className="inline-flex px-2.5 py-0.5 rounded-full text-xs font-semibold bg-primary-50 text-primary-700 border border-primary-200">
                        {exam.lesson?.title || 'Ujian'}
                      </span>
                      <h2 className="text-lg font-bold text-surface-900 mt-2">{exam.title}</h2>
                      <p className="text-xs text-surface-500">{exam_session.title}</p>
                    </div>

                    {isBlocked ? (
                      <span className="inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-xs font-bold bg-danger-100 text-danger-700">
                        <LockClosedIcon className="w-3.5 h-3.5" /> Diblokir
                      </span>
                    ) : isEnded ? (
                      <span className="inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-xs font-bold bg-success-100 text-success-700">
                        <CheckCircleIcon className="w-3.5 h-3.5" /> Selesai
                      </span>
                    ) : isInProgress ? (
                      <span className="inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-xs font-bold bg-warning-100 text-warning-800">
                        Sedang Dikerjakan
                      </span>
                    ) : isWindowOpen ? (
                      <span className="inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-xs font-bold bg-accent-100 text-accent-700">
                        Tersedia
                      </span>
                    ) : (
                      <span className="inline-flex px-2.5 py-1 rounded-full text-xs font-semibold bg-surface-100 text-surface-600">
                        {isExpiredWindow ? 'Sesi Berakhir' : 'Belum Dibuka'}
                      </span>
                    )}
                  </div>

                  <div className="grid grid-cols-2 gap-2 text-xs text-surface-600 bg-surface-50 p-3 rounded-xl border border-surface-200/70">
                    <div>
                      <span className="text-surface-400 block">Mulai</span>
                      <span className="font-semibold text-surface-800">
                        {formatDateTime(exam_session.start_time)}
                      </span>
                    </div>
                    <div>
                      <span className="text-surface-400 block">Selesai</span>
                      <span className="font-semibold text-surface-800">
                        {formatDateTime(exam_session.end_time)}
                      </span>
                    </div>
                    <div className="col-span-2 flex items-center gap-1.5 pt-1 border-t border-surface-200/60">
                      <ClockIcon className="w-4 h-4 text-surface-400" />
                      <span>
                        Durasi: <strong>{exam.duration} Menit</strong>
                      </span>
                    </div>
                  </div>

                  {isEnded && exam.show_answer === 'Y' && grade.grade !== null && (
                    <div className="p-3 rounded-xl bg-success-50 border border-success-200 flex items-center justify-between text-sm">
                      <span className="text-success-800 font-medium">Nilai Akhir</span>
                      <span className="text-xl font-extrabold text-success-700">{grade.grade}</span>
                    </div>
                  )}

                  {isEnded && manual_pending_count > 0 && (
                    <p className="text-xs text-warning-700 bg-warning-50 px-3 py-1.5 rounded-lg">
                      {manual_pending_count} soal isian/uraian sedang menunggu koreksi guru.
                    </p>
                  )}

                  {isBlocked && (
                    <p className="text-xs text-danger-700 bg-danger-50 px-3 py-2 rounded-lg">
                      Ujian Anda diblokir karena terdeteksi meninggalkan halaman. Silakan lapor ke Admin/Pengawas.
                    </p>
                  )}
                </div>

                <div className="px-5 py-3.5 bg-surface-50 border-t border-surface-200 flex justify-end">
                  {isBlocked ? (
                    <span className="text-xs font-semibold text-danger-600">Menunggu Buka Blokir</span>
                  ) : isEnded ? (
                    <Link to={`/student/exams/${exam_group.id}/result`} className="btn btn-outline btn-sm">
                      Lihat Hasil
                    </Link>
                  ) : isInProgress ? (
                    <Link to={`/student/exams/${exam_group.id}/confirm`} className="btn btn-primary btn-sm">
                      <PlayIcon className="w-4 h-4" />
                      Lanjutkan Ujian
                    </Link>
                  ) : isWindowOpen ? (
                    <Link to={`/student/exams/${exam_group.id}/confirm`} className="btn btn-accent btn-sm">
                      <AcademicCapIcon className="w-4 h-4" />
                      Kerjakan Ujian
                    </Link>
                  ) : (
                    <span className="text-xs font-medium text-surface-400">
                      {isExpiredWindow ? 'Waktu sesi telah habis' : 'Belum memasuki jadwal'}
                    </span>
                  )}
                </div>
              </div>
            );
          })}
        </div>
      )}
    </StudentLayout>
  );
}
