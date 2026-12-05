import { useMemo, useState } from 'react';
import { Link, useParams } from 'react-router-dom';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { ArrowLeftIcon, ArrowPathIcon } from '@heroicons/react/24/outline';
import { toast } from 'sonner';
import AdminLayout from '../../components/layout/AdminLayout';
import RichHtmlMath from '../../components/common/RichHtmlMath';
import { createBackofficeApi } from '../../api/endpoints';
import { useAuthStore } from '../../stores/useAuthStore';

export default function ReportAnalyzePage() {
  const { id, studentId } = useParams();
  const { user } = useAuthStore();
  const role = user?.role || 'admin';
  const basePath = role === 'guru' ? '/guru' : '/admin';
  const boApi = useMemo(() => createBackofficeApi(role), [role]);
  const queryClient = useQueryClient();

  const [scores, setScores] = useState({});

  const { data, isLoading } = useQuery({
    queryKey: ['report-analyze', role, id, studentId],
    queryFn: () => boApi.analyzeReport(id, studentId),
  });

  const gradeMut = useMutation({
    mutationFn: ({ answerId, manualScore }) =>
      boApi.gradeAnswer(id, { answer_id: answerId, manual_score: Number(manualScore) }),
    onSuccess: (res) => {
      toast.success(`Skor disimpan. Nilai terbaru: ${res.data?.grade}`);
      queryClient.invalidateQueries({ queryKey: ['report-analyze', role, id, studentId] });
    },
    onError: (err) => toast.error(err.response?.data?.message || 'Gagal menyimpan skor.'),
  });

  const recalcMut = useMutation({
    mutationFn: () => boApi.recalculateGrade(id, studentId),
    onSuccess: (res) => {
      toast.success(res.message || 'Nilai dihitung ulang.');
      queryClient.invalidateQueries({ queryKey: ['report-analyze', role, id, studentId] });
    },
  });

  if (isLoading) {
    return (
      <AdminLayout title="Analisis Jawaban Siswa">
        <div className="card p-10 text-center text-surface-400">Memuat analisis...</div>
      </AdminLayout>
    );
  }

  const exam = data?.exam;
  const student = data?.student;
  const grade = data?.grade;
  const answers = data?.answers || [];

  return (
    <AdminLayout title={`Analisis: ${student?.name || ''}`}>
      <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
        <Link
          to={`${basePath}/reports/${id}`}
          className="inline-flex items-center gap-1.5 text-sm font-medium text-surface-500 hover:text-surface-900"
        >
          <ArrowLeftIcon className="w-4 h-4" />
          Kembali ke Detail Laporan
        </Link>

        <button
          type="button"
          onClick={() => recalcMut.mutate()}
          disabled={recalcMut.isPending}
          className="btn btn-outline btn-sm"
        >
          <ArrowPathIcon className="w-4 h-4" />
          Hitung Ulang Nilai
        </button>
      </div>

      <div className="card p-5 mb-6 grid grid-cols-2 sm:grid-cols-4 gap-4 text-sm">
        <div>
          <span className="text-xs text-surface-500 block">Siswa</span>
          <span className="font-semibold text-surface-900">{student?.name} ({student?.nisn})</span>
        </div>
        <div>
          <span className="text-xs text-surface-500 block">Ujian</span>
          <span className="font-semibold text-surface-900">{exam?.title}</span>
        </div>
        <div>
          <span className="text-xs text-surface-500 block">Nilai Akhir</span>
          <span className="text-xl font-extrabold text-primary-700">{grade?.grade ?? 0}</span>
        </div>
        <div>
          <span className="text-xs text-surface-500 block">Menunggu Koreksi</span>
          <span className="font-bold text-warning-700">{data?.pending_grading || 0} Soal</span>
        </div>
      </div>

      <div className="space-y-4">
        {answers.map((ans) => {
          const q = ans.question;
          const isManual = q?.type === 'isian' || q?.type === 'uraian';
          const inputVal =
            scores[ans.id] !== undefined
              ? scores[ans.id]
              : ans.manual_score !== null && ans.manual_score !== undefined
              ? String(ans.manual_score)
              : '';

          return (
            <div key={ans.id} className="card p-5 space-y-3">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <div className="flex items-center gap-2">
                  <span className="px-2.5 py-0.5 rounded bg-surface-900 text-white text-xs font-bold">
                    No. {ans.question_order}
                  </span>
                  <span className="px-2 py-0.5 rounded bg-primary-50 text-primary-700 text-xs font-semibold uppercase">
                    {q?.type}
                  </span>
                </div>
                <span
                  className={`px-2.5 py-0.5 rounded-full text-xs font-bold ${
                    ans.is_correct === 'Y'
                      ? 'bg-success-100 text-success-700'
                      : 'bg-danger-50 text-danger-700'
                  }`}
                >
                  {ans.is_correct === 'Y' ? 'Benar' : 'Salah / Skor < 50'}
                </span>
              </div>

              <RichHtmlMath html={q?.question || ''} />

              <div className="grid grid-cols-1 md:grid-cols-2 gap-3 text-xs bg-surface-50 p-3 rounded-xl border border-surface-200">
                <div>
                  <span className="text-surface-500 font-semibold block mb-1">Jawaban Siswa:</span>
                  <code className="text-surface-900 break-all">{ans.answer || '(Kosong)'}</code>
                </div>
                <div>
                  <span className="text-surface-500 font-semibold block mb-1">Kunci / Rubrik:</span>
                  <code className="text-success-800 break-all">
                    {typeof q?.answer === 'string' ? q.answer : JSON.stringify(q?.answer)}
                  </code>
                </div>
              </div>

              {isManual && (
                <div className="flex flex-wrap items-center gap-3 pt-2 border-t border-surface-200">
                  <label className="text-xs font-semibold text-surface-700">
                    Skor Manual (0–100):
                  </label>
                  <input
                    type="number"
                    min={0}
                    max={100}
                    className="form-input w-28 py-1.5"
                    value={inputVal}
                    onChange={(e) => setScores({ ...scores, [ans.id]: e.target.value })}
                  />
                  <button
                    type="button"
                    disabled={gradeMut.isPending}
                    onClick={() =>
                      gradeMut.mutate({ answerId: ans.id, manualScore: inputVal || 0 })
                    }
                    className="btn btn-primary btn-sm"
                  >
                    Simpan Skor
                  </button>
                  {ans.is_graded === 'Y' && (
                    <span className="text-xs text-success-700 font-semibold">
                      Sudah dikoreksi ({ans.manual_score})
                    </span>
                  )}
                </div>
              )}
            </div>
          );
        })}
      </div>
    </AdminLayout>
  );
}
