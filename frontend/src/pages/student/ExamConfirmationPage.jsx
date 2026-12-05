import { useState } from 'react';
import { Link, useNavigate, useParams } from 'react-router-dom';
import { useQuery, useMutation } from '@tanstack/react-query';
import { ArrowLeftIcon, KeyIcon, ShieldExclamationIcon } from '@heroicons/react/24/outline';
import { toast } from 'sonner';
import { studentApi } from '../../api/student.api';

export default function ExamConfirmationPage() {
  const { id } = useParams();
  const navigate = useNavigate();
  const [token, setToken] = useState('');
  const [errorMsg, setErrorMsg] = useState('');

  const { data, isLoading } = useQuery({
    queryKey: ['student-confirm', id],
    queryFn: () => studentApi.getConfirmation(id),
  });

  const startMutation = useMutation({
    mutationFn: () => studentApi.startExam(id, token.trim().toUpperCase()),
    onSuccess: () => {
      toast.success('Token valid! Memuat lembar ujian...');
      navigate(`/student/exams/${id}/work`, { replace: true });
    },
    onError: (err) => {
      const msg =
        err.response?.data?.errors?.token ||
        err.response?.data?.message ||
        'Gagal memverifikasi token.';
      setErrorMsg(msg);
      if (err.response?.data?.code === 'EXAM_ENDED') {
        navigate(`/student/exams/${id}/result`, { replace: true });
      }
    },
  });

  if (isLoading) {
    return (
      <div className="min-h-screen bg-surface-50 flex items-center justify-center text-surface-500">
        Memuat detail ujian...
      </div>
    );
  }

  const exam = data?.exam;
  const session = data?.exam_session;
  const grade = data?.grade;

  return (
    <div className="min-h-screen bg-surface-50 flex items-center justify-center p-4">
      <div className="max-w-lg w-full">
        <div className="mb-5">
          <Link
            to="/student/dashboard"
            className="inline-flex items-center text-sm font-medium text-surface-500 hover:text-surface-900"
          >
            <ArrowLeftIcon className="w-4 h-4 mr-1.5" />
            Kembali ke Dashboard
          </Link>
        </div>

        <div className="card p-7 space-y-6">
          <div className="text-center">
            <div className="w-16 h-16 bg-primary-100 text-primary-600 rounded-full flex items-center justify-center mx-auto mb-4">
              <KeyIcon className="w-8 h-8" />
            </div>
            <h1 className="text-2xl font-bold text-surface-900">Verifikasi Token Ujian</h1>
            <p className="text-sm text-surface-500 mt-1">{exam?.title}</p>
          </div>

          <div className="rounded-xl bg-surface-50 border border-surface-200 p-4 text-sm space-y-2">
            <div className="flex justify-between">
              <span className="text-surface-500">Mata Pelajaran</span>
              <span className="font-semibold text-surface-900">{exam?.lesson?.title}</span>
            </div>
            <div className="flex justify-between">
              <span className="text-surface-500">Sesi</span>
              <span className="font-semibold text-surface-900">{session?.title}</span>
            </div>
            <div className="flex justify-between">
              <span className="text-surface-500">Jumlah Soal</span>
              <span className="font-semibold text-surface-900">{data?.questions_count || 0} Soal</span>
            </div>
            <div className="flex justify-between">
              <span className="text-surface-500">Durasi</span>
              <span className="font-semibold text-surface-900">{exam?.duration} Menit</span>
            </div>
          </div>

          {(data?.enable_auto_block || data?.enable_min_time_submit) && (
            <div className="rounded-xl bg-warning-50 border border-warning-200 p-3.5 text-xs text-warning-900 flex gap-2.5">
              <ShieldExclamationIcon className="w-5 h-5 text-warning-600 shrink-0" />
              <div className="space-y-1">
                {data?.enable_auto_block && (
                  <p>Dilarang berpindah tab/jendela selama ujian. Sistem akan memblokir akses otomatis.</p>
                )}
                {data?.enable_min_time_submit && data?.min_time_submit > 0 && (
                  <p>Tombol selesai baru aktif setelah minimal {data.min_time_submit} menit pengerjaan.</p>
                )}
              </div>
            </div>
          )}

          {grade?.is_blocked ? (
            <div className="p-4 rounded-xl bg-danger-50 border border-danger-200 text-sm text-danger-700 text-center font-medium">
              Ujian Anda sedang diblokir. Hubungi Admin atau Pengawas untuk membuka blokir.
            </div>
          ) : (
            <form
              onSubmit={(e) => {
                e.preventDefault();
                setErrorMsg('');
                startMutation.mutate();
              }}
              className="space-y-4"
            >
              <div>
                <label className="block text-sm font-medium text-surface-700 mb-1.5">
                  Token Ujian (6 Karakter)
                </label>
                <input
                  type="text"
                  maxLength={6}
                  value={token}
                  onChange={(e) => setToken(e.target.value.toUpperCase())}
                  placeholder="XXXXXX"
                  required
                  autoComplete="off"
                  className="form-input py-3 text-center text-2xl font-mono font-bold tracking-[0.35em] uppercase"
                />
                {errorMsg && <p className="mt-2 text-sm text-danger-600 font-medium">{errorMsg}</p>}
              </div>

              <button
                type="submit"
                disabled={startMutation.isPending}
                className="btn btn-primary w-full py-3"
              >
                {startMutation.isPending
                  ? 'Memverifikasi...'
                  : grade?.start_time
                  ? 'Lanjutkan Ujian'
                  : 'Mulai Ujian'}
              </button>
            </form>
          )}
        </div>
      </div>
    </div>
  );
}
