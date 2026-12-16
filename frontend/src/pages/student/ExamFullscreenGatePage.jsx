import { useEffect, useState } from 'react';
import { Link, useNavigate, useParams } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import {
  ArrowsPointingOutIcon,
  ArrowLeftIcon,
  ShieldExclamationIcon,
} from '@heroicons/react/24/outline';
import { studentApi } from '../../api/student.api';
import { isFullscreenActive, requestDocumentFullscreen } from '../../utils/fullscreen';

export default function ExamFullscreenGatePage() {
  const { id } = useParams();
  const navigate = useNavigate();
  const [fsError, setFsError] = useState('');
  const [entering, setEntering] = useState(false);

  const { data, isLoading, isError, refetch } = useQuery({
    queryKey: ['student-confirm', id],
    queryFn: () => studentApi.getConfirmation(id),
  });

  const exam = data?.exam;
  const session = data?.exam_session;
  const grade = data?.grade;

  useEffect(() => {
    if (!data) return;
    if (grade?.end_time) {
      navigate(`/student/exams/${id}/result`, { replace: true });
      return;
    }
    if (!grade?.start_time) {
      navigate(`/student/dashboard?verify=${id}`, { replace: true });
      return;
    }
    if (!data.enable_fullscreen || isFullscreenActive()) {
      navigate(`/student/exams/${id}/work`, { replace: true });
    }
  }, [data, grade?.end_time, grade?.start_time, id, navigate]);

  const handleEnterFullscreen = async () => {
    setFsError('');
    setEntering(true);
    try {
      const ok = await requestDocumentFullscreen();
      if (!ok) {
        setFsError('Browser menolak permintaan mode full-screen. Izinkan full-screen lalu coba lagi.');
        return;
      }
      navigate(`/student/exams/${id}/work`, { replace: true });
    } catch (err) {
      setFsError(
        err?.message || 'Gagal mengaktifkan mode full-screen. Pastikan browser Anda mendukung dan mengizinkan full-screen.'
      );
    } finally {
      setEntering(false);
    }
  };

  if (isLoading) {
    return (
      <div className="min-h-screen bg-surface-50 flex items-center justify-center text-sm text-surface-500">
        Memuat persiapan full-screen ujian...
      </div>
    );
  }

  if (isError) {
    return (
      <div className="min-h-screen bg-surface-50 flex items-center justify-center p-4">
        <div className="card p-6 max-w-md w-full text-center space-y-4">
          <p className="text-sm font-medium text-danger-700">
            Gagal memuat detail ujian.
          </p>
          <div className="flex justify-center gap-2">
            <Link to="/student/dashboard" className="btn btn-outline btn-sm">
              Kembali ke Dashboard
            </Link>
            <button type="button" onClick={() => refetch()} className="btn btn-primary btn-sm">
              Coba Lagi
            </button>
          </div>
        </div>
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-surface-50 flex items-center justify-center p-4">
      <div className="max-w-lg w-full">
        <div className="mb-5">
          <Link
            to="/student/dashboard"
            className="inline-flex items-center text-sm font-medium text-surface-500 hover:text-surface-900"
          >
            <ArrowLeftIcon className="w-4 h-4 mr-1.5" aria-hidden="true" />
            Kembali ke Dashboard
          </Link>
        </div>

        <div className="card p-7 space-y-6">
          <div className="text-center">
            <div className="w-16 h-16 bg-primary-100 text-primary-600 rounded-full flex items-center justify-center mx-auto mb-4">
              <ArrowsPointingOutIcon className="w-8 h-8" aria-hidden="true" />
            </div>
            <h1 className="text-2xl font-bold text-surface-900">Mode Full-Screen Wajib Digunakan</h1>
            <p className="text-sm text-surface-600 mt-2">
              Ujian ini mewajibkan peserta menggunakan mode layar penuh (full-screen). Klik tombol di bawah ini untuk masuk ke mode full-screen dan memulai lembar ujian.
            </p>
          </div>

          <div className="rounded-xl bg-surface-50 border border-surface-200 p-4 text-sm space-y-2">
            <div className="flex justify-between gap-3">
              <span className="text-surface-500">Paket Ujian</span>
              <span className="font-semibold text-surface-900 text-right">{exam?.title || '-'}</span>
            </div>
            <div className="flex justify-between gap-3">
              <span className="text-surface-500">Mata Pelajaran</span>
              <span className="font-semibold text-surface-900 text-right">
                {exam?.lesson?.title || '-'}
              </span>
            </div>
            <div className="flex justify-between gap-3">
              <span className="text-surface-500">Sesi</span>
              <span className="font-semibold text-surface-900 text-right">{session?.title || '-'}</span>
            </div>
            <div className="flex justify-between gap-3">
              <span className="text-surface-500">Durasi</span>
              <span className="font-semibold text-surface-900 tabular-nums">
                {exam?.duration ?? '-'} Menit
              </span>
            </div>
          </div>

          <div className="rounded-xl bg-warning-50 border border-warning-200 p-3.5 text-xs text-warning-900 flex gap-2.5">
            <ShieldExclamationIcon className="w-5 h-5 text-warning-600 shrink-0" aria-hidden="true" />
            <p>
              Jangan keluar dari mode full-screen selama ujian berlangsung. Keluar dari mode full-screen akan tercatat sebagai pelanggaran ujian.
            </p>
          </div>

          {grade?.is_blocked ? (
            <div className="p-4 rounded-xl bg-danger-50 border border-danger-200 text-sm text-danger-700 text-center font-medium">
              Ujian Anda sedang diblokir. Hubungi Admin atau Pengawas untuk membuka blokir.
            </div>
          ) : (
            <div className="space-y-3">
              {fsError && (
                <p role="alert" className="text-sm text-danger-600 font-medium text-center">
                  {fsError}
                </p>
              )}
              <button
                type="button"
                onClick={handleEnterFullscreen}
                disabled={entering}
                className="btn btn-primary w-full py-3"
              >
                <ArrowsPointingOutIcon className="w-5 h-5" aria-hidden="true" />
                <span>{entering ? 'Mengaktifkan Full-Screen...' : 'Aktifkan Full-Screen & Mulai Ujian'}</span>
              </button>
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
