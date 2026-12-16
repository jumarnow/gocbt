import { useEffect, useRef, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { useMutation, useQuery } from '@tanstack/react-query';
import { KeyIcon, ShieldExclamationIcon } from '@heroicons/react/24/outline';
import { toast } from 'sonner';
import Modal from '../common/Modal';
import { studentApi } from '../../api/student.api';
import { isFullscreenActive } from '../../utils/fullscreen';

export default function ExamTokenModal({ examGroupId, open, onClose }) {
  const navigate = useNavigate();
  const inputRef = useRef(null);
  const [token, setToken] = useState('');
  const [errorMsg, setErrorMsg] = useState('');

  useEffect(() => {
    if (open) {
      setToken('');
      setErrorMsg('');
    }
  }, [open, examGroupId]);

  const { data, isLoading, isError, refetch } = useQuery({
    queryKey: ['student-confirm', examGroupId],
    queryFn: () => studentApi.getConfirmation(examGroupId),
    enabled: Boolean(open && examGroupId),
  });

  useEffect(() => {
    if (!open || isLoading || data?.grade?.is_blocked) return;
    const timer = setTimeout(() => inputRef.current?.focus(), 50);
    return () => clearTimeout(timer);
  }, [open, isLoading, data?.grade?.is_blocked]);

  const startMutation = useMutation({
    mutationFn: () => studentApi.startExam(examGroupId, token.trim().toUpperCase()),
    onSuccess: (res) => {
      toast.success('Token valid!');
      onClose?.();
      if (res?.enable_fullscreen && !isFullscreenActive()) {
        navigate(`/student/exams/${examGroupId}/fullscreen`, { replace: true });
      } else {
        navigate(`/student/exams/${examGroupId}/work`, { replace: true });
      }
    },
    onError: (err) => {
      const msg =
        err.response?.data?.errors?.token ||
        err.response?.data?.message ||
        'Gagal memverifikasi token.';
      setErrorMsg(msg);
      if (err.response?.data?.code === 'EXAM_ENDED') {
        onClose?.();
        navigate(`/student/exams/${examGroupId}/result`, { replace: true });
      }
    },
  });

  const exam = data?.exam;
  const session = data?.exam_session;
  const grade = data?.grade;

  return (
    <Modal open={open} onClose={onClose} title="Verifikasi Token Ujian" maxWidth="max-w-md">
      {isLoading ? (
        <div className="space-y-4 animate-pulse py-2">
          <div className="h-14 w-14 rounded-full bg-surface-100 mx-auto" />
          <div className="h-28 rounded-xl bg-surface-100" />
          <div className="h-12 rounded-xl bg-surface-100" />
          <div className="h-11 rounded-xl bg-surface-100" />
        </div>
      ) : isError ? (
        <div className="rounded-xl border border-danger-200 bg-danger-50 p-4 text-center space-y-3">
          <p className="text-sm font-medium text-danger-700">
            Gagal memuat detail verifikasi ujian.
          </p>
          <div className="flex justify-center gap-2">
            <button type="button" onClick={onClose} className="btn btn-outline btn-sm">
              Tutup
            </button>
            <button type="button" onClick={() => refetch()} className="btn btn-primary btn-sm">
              Coba Lagi
            </button>
          </div>
        </div>
      ) : (
        <div className="space-y-5">
          <div className="text-center">
            <div className="w-14 h-14 bg-primary-100 text-primary-600 rounded-full flex items-center justify-center mx-auto mb-3">
              <KeyIcon className="w-7 h-7" aria-hidden="true" />
            </div>
            <p className="text-base font-bold text-surface-900">{exam?.title || 'Paket Ujian'}</p>
            {exam?.lesson?.title && (
              <p className="text-xs text-surface-500 mt-0.5">{exam.lesson.title}</p>
            )}
          </div>

          <div className="rounded-xl bg-surface-50 border border-surface-200 p-4 text-sm space-y-2">
            <div className="flex justify-between gap-3">
              <span className="text-surface-500">Mata Pelajaran</span>
              <span className="font-semibold text-surface-900 text-right">
                {exam?.lesson?.title || '-'}
              </span>
            </div>
            <div className="flex justify-between gap-3">
              <span className="text-surface-500">Sesi</span>
              <span className="font-semibold text-surface-900 text-right">
                {session?.title || '-'}
              </span>
            </div>
            <div className="flex justify-between gap-3">
              <span className="text-surface-500">Jumlah Soal</span>
              <span className="font-semibold text-surface-900 tabular-nums">
                {data?.questions_count || 0} Soal
              </span>
            </div>
            <div className="flex justify-between gap-3">
              <span className="text-surface-500">Durasi</span>
              <span className="font-semibold text-surface-900 tabular-nums">
                {exam?.duration ?? '-'} Menit
              </span>
            </div>
          </div>

          {(data?.enable_auto_block || data?.enable_min_time_submit || data?.enable_fullscreen) && (
            <div className="rounded-xl bg-warning-50 border border-warning-200 p-3.5 text-xs text-warning-900 flex gap-2.5">
              <ShieldExclamationIcon className="w-5 h-5 text-warning-600 shrink-0" aria-hidden="true" />
              <div className="space-y-1">
                {data?.enable_fullscreen && (
                  <p>Ujian ini mewajibkan mode layar penuh (full-screen) sebelum dimulai.</p>
                )}
                {data?.enable_auto_block && (
                  <p>Dilarang berpindah tab atau jendela selama ujian. Sistem akan memblokir akses otomatis.</p>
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
                <label htmlFor="exam-token-input" className="block text-sm font-medium text-surface-700 mb-1.5">
                  Token Ujian (6 Karakter)
                </label>
                <input
                  id="exam-token-input"
                  ref={inputRef}
                  type="text"
                  maxLength={6}
                  value={token}
                  onChange={(e) => {
                    setToken(e.target.value.toUpperCase());
                    if (errorMsg) setErrorMsg('');
                  }}
                  placeholder="XXXXXX"
                  required
                  autoComplete="off"
                  className="form-input py-3 text-center text-2xl font-mono font-bold tracking-[0.35em] uppercase"
                />
                {errorMsg && <p className="mt-2 text-sm text-danger-600 font-medium">{errorMsg}</p>}
              </div>

              <div className="flex items-center gap-2.5 pt-1">
                <button
                  type="button"
                  onClick={onClose}
                  disabled={startMutation.isPending}
                  className="btn btn-outline py-2.5 flex-1"
                >
                  Batal
                </button>
                <button
                  type="submit"
                  disabled={startMutation.isPending}
                  className="btn btn-primary py-2.5 flex-[2]"
                >
                  {startMutation.isPending
                    ? 'Memverifikasi...'
                    : grade?.start_time
                    ? 'Lanjutkan Ujian'
                    : 'Mulai Ujian'}
                </button>
              </div>
            </form>
          )}
        </div>
      )}
    </Modal>
  );
}
