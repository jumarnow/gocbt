import { Link, useParams } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import { ArrowLeftIcon, CheckBadgeIcon, ClockIcon } from '@heroicons/react/24/outline';
import StudentLayout from '../../components/layout/StudentLayout';
import { studentApi } from '../../api/student.api';

export default function ExamResultPage() {
  const { id } = useParams();

  const { data, isLoading } = useQuery({
    queryKey: ['student-result', id],
    queryFn: () => studentApi.getResult(id),
  });

  if (isLoading) {
    return (
      <StudentLayout>
        <div className="card p-10 text-center text-surface-400">Memuat hasil ujian...</div>
      </StudentLayout>
    );
  }

  const exam = data?.exam;
  const session = data?.exam_session;
  const grade = data?.grade;
  const showScore = exam?.show_answer === 'Y';
  const breakdown = data?.type_breakdown || [];

  return (
    <StudentLayout>
      <div className="mb-5">
        <Link
          to="/student/dashboard"
          className="inline-flex items-center text-sm font-medium text-surface-500 hover:text-surface-900"
        >
          <ArrowLeftIcon className="w-4 h-4 mr-1.5" />
          Kembali ke Dashboard
        </Link>
      </div>

      <div className="max-w-3xl mx-auto space-y-6">
        <div className="card p-8 text-center space-y-4">
          <div className="w-16 h-16 rounded-full bg-success-100 text-success-600 flex items-center justify-center mx-auto">
            <CheckBadgeIcon className="w-9 h-9" />
          </div>
          <h1 className="text-2xl font-bold text-surface-900">Ujian Selesai!</h1>
          <p className="text-sm text-surface-500">
            {exam?.title} • {exam?.lesson?.title} ({session?.title})
          </p>

          {showScore ? (
            <div className="pt-4 grid grid-cols-1 sm:grid-cols-2 gap-4 max-w-md mx-auto">
              <div className="p-4 rounded-xl bg-primary-50 border border-primary-200">
                <span className="text-xs font-medium text-primary-700 block">Nilai Akhir</span>
                <span className="text-3xl font-extrabold text-primary-800">{grade?.grade ?? 0}</span>
              </div>
              <div className="p-4 rounded-xl bg-success-50 border border-success-200">
                <span className="text-xs font-medium text-success-700 block">Jawaban Benar</span>
                <span className="text-3xl font-extrabold text-success-800">
                  {grade?.total_correct ?? 0}
                </span>
              </div>
            </div>
          ) : (
            <div className="p-4 rounded-xl bg-surface-50 border border-surface-200 text-sm text-surface-600">
              Jawaban Anda telah tersimpan. Nilai akhir dikelola dan akan diumumkan oleh panitia/guru.
            </div>
          )}

          {data?.has_pending_manual_scoring && (
            <div className="inline-flex items-center gap-2 px-4 py-2 rounded-xl bg-warning-50 border border-warning-200 text-xs font-medium text-warning-800">
              <ClockIcon className="w-4 h-4" />
              {data.manual_pending_count} soal isian/uraian menunggu koreksi manual guru.
            </div>
          )}
        </div>

        {showScore && breakdown.length > 0 && (
          <div className="card overflow-hidden">
            <div className="px-6 py-4 border-b border-surface-200">
              <h2 className="text-base font-bold text-surface-900">Rincian Nilai per Tipe Soal</h2>
            </div>
            <div className="overflow-x-auto">
              <table className="w-full text-left text-sm">
                <thead className="bg-surface-50 text-surface-600 border-b border-surface-200">
                  <tr>
                    <th className="px-4 py-3 font-semibold">Tipe Soal</th>
                    <th className="px-4 py-3 font-semibold">Jumlah</th>
                    <th className="px-4 py-3 font-semibold">Benar</th>
                    <th className="px-4 py-3 font-semibold">Bobot</th>
                    <th className="px-4 py-3 font-semibold">Rata-rata</th>
                    <th className="px-4 py-3 font-semibold text-right">Skor Berbobot</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-surface-100">
                  {breakdown.map((b) => (
                    <tr key={b.type}>
                      <td className="px-4 py-3 font-semibold text-surface-900">{b.label}</td>
                      <td className="px-4 py-3">{b.total_questions}</td>
                      <td className="px-4 py-3">{b.correct_count}</td>
                      <td className="px-4 py-3">{b.weight}%</td>
                      <td className="px-4 py-3">{b.avg_score}</td>
                      <td className="px-4 py-3 text-right font-bold text-primary-700">
                        {b.weighted_score}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>
        )}
      </div>
    </StudentLayout>
  );
}
