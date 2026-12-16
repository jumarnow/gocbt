import { useCallback, useEffect, useState } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import {
  ArrowsPointingOutIcon,
  BookmarkIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  PaperAirplaneIcon,
  ShieldExclamationIcon,
} from '@heroicons/react/24/outline';
import { BookmarkIcon as BookmarkSolidIcon } from '@heroicons/react/24/solid';
import { toast } from 'sonner';
import { studentApi } from '../../api/student.api';
import { useAuthStore } from '../../stores/useAuthStore';
import { useExamStore } from '../../stores/useExamStore';
import { useOfflineSync } from '../../hooks/useOfflineSync';
import { useAntiCheat } from '../../hooks/useAntiCheat';
import RichHtmlMath from '../../components/common/RichHtmlMath';
import Modal from '../../components/common/Modal';
import StickyTimer from '../../components/exam/StickyTimer';
import SyncIndicator from '../../components/exam/SyncIndicator';
import QuestionGrid from '../../components/exam/QuestionGrid';
import AnswerOptions from '../../components/exam/AnswerOptions';
import CheatWarningModal from '../../components/exam/CheatWarningModal';
import { requestDocumentFullscreen } from '../../utils/fullscreen';

const TYPE_LABELS = {
  pg: 'Pilihan Ganda',
  pg_kompleks: 'PG Kompleks',
  benar_salah: 'Benar / Salah',
  menjodohkan: 'Menjodohkan',
  isian: 'Isian Singkat',
  uraian: 'Uraian',
};

export default function ExamWorkspacePage() {
  const { id } = useParams();
  const navigate = useNavigate();
  const { user, publicSetting } = useAuthStore();

  const [loading, setLoading] = useState(true);
  const [submitModalOpen, setSubmitModalOpen] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [fsRetryError, setFsRetryError] = useState('');

  const {
    exam,
    questions,
    answers,
    markedQuestions,
    activeIndex,
    remainingMs,
    enableFullscreen,
    hydrate,
    setAnswer,
    toggleMark,
    goToQuestion,
    tickTimer,
    syncServerRemainingMs,
    clearExamStorage,
    buildDirtyPayload,
  } = useExamStore();

  useEffect(() => {
    let mounted = true;
    const load = async () => {
      try {
        const data = await studentApi.getWorkspace(id);
        if (!mounted) return;
        hydrate(data, user?.id);
      } catch (err) {
        const code = err.response?.data?.code;
        if (code === 'EXAM_ENDED') {
          navigate(`/student/exams/${id}/result`, { replace: true });
        } else if (code === 'EXAM_NOT_STARTED') {
          navigate(`/student/dashboard?verify=${id}`, { replace: true });
        } else {
          toast.error(err.response?.data?.message || 'Tidak dapat membuka lembar ujian.');
          navigate('/student/dashboard', { replace: true });
        }
      } finally {
        if (mounted) setLoading(false);
      }
    };
    load();
    return () => {
      mounted = false;
    };
  }, [id, user?.id, hydrate, navigate]);

  const { syncStatus, pendingCount, flushNow } = useOfflineSync(!loading);

  const handleBlocked = useCallback(() => {
    toast.error('Ujian Anda diblokir karena meninggalkan halaman.');
    navigate('/student/dashboard', { replace: true });
  }, [navigate]);

  useEffect(() => {
    window.addEventListener('cbt:exam-blocked', handleBlocked);
    return () => window.removeEventListener('cbt:exam-blocked', handleBlocked);
  }, [handleBlocked]);

  const {
    showWarningModal,
    setShowWarningModal,
    warningMessage,
    leaveCount,
    needsFullscreen,
  } = useAntiCheat(id, !loading, handleBlocked, enableFullscreen);

  const handleReenterFullscreen = async () => {
    setFsRetryError('');
    try {
      const ok = await requestDocumentFullscreen();
      if (!ok) {
        setFsRetryError('Gagal masuk ke mode full-screen. Izinkan full-screen pada browser.');
        return;
      }
      setShowWarningModal(false);
    } catch (err) {
      setFsRetryError(err?.message || 'Browser menolak permintaan mode full-screen.');
    }
  };

  const handleEndExam = useCallback(async () => {
    setSubmitting(true);
    try {
      const st = useExamStore.getState();
      await studentApi.endExam({
        exam_group_id: Number(id),
        duration: st.remainingMs,
        answers: st.buildDirtyPayload(),
      });
      clearExamStorage();
      toast.success('Ujian berhasil diselesaikan!');
      navigate(`/student/exams/${id}/result`, { replace: true });
    } catch (err) {
      toast.error(err.response?.data?.message || 'Gagal menyelesaikan ujian.');
      setSubmitModalOpen(false);
    } finally {
      setSubmitting(false);
    }
  }, [id, clearExamStorage, navigate]);

  // Countdown tick + periodic server timer sync (60s)
  useEffect(() => {
    if (loading) return;
    const tick = setInterval(() => {
      const rem = tickTimer();
      if (rem <= 0) {
        clearInterval(tick);
        handleEndExam();
      }
    }, 1000);

    const serverSync = setInterval(async () => {
      try {
        const res = await studentApi.getTimer(id);
        if (res.is_blocked) handleBlocked();
        if (res.ended) navigate(`/student/exams/${id}/result`, { replace: true });
        if (typeof res.remaining_ms === 'number') {
          syncServerRemainingMs(res.remaining_ms);
        }
      } catch {
        // Ignore offline timer check errors
      }
    }, 60000);

    return () => {
      clearInterval(tick);
      clearInterval(serverSync);
    };
  }, [loading, id, tickTimer, syncServerRemainingMs, handleEndExam, handleBlocked, navigate]);

  if (loading) {
    return (
      <div className="min-h-screen bg-surface-50 flex items-center justify-center text-surface-500">
        Menyiapkan lembar kerja ujian...
      </div>
    );
  }

  const currentQuestion = questions[activeIndex];
  const answeredCount = questions.filter((q) => {
    const v = answers[q.question_id];
    if (v === null || v === undefined || v === '' || v === '0') return false;
    if (Array.isArray(v)) return v.length > 0;
    return true;
  }).length;
  const markedCount = Object.values(markedQuestions).filter(Boolean).length;
  const logoSrc = publicSetting?.app_logo ? `/storage/settings/${publicSetting.app_logo}` : '/logo_yume.png';

  return (
    <div className="min-h-screen bg-surface-50 flex flex-col">
      {/* Top Exam Header */}
      <header className="sticky top-0 z-20 flex h-16 items-center justify-between border-b border-surface-200 bg-white px-4 sm:px-6 shadow-xs">
        <div className="flex items-center gap-3 min-w-0">
          <img src={logoSrc} alt="Logo" className="h-9 w-auto object-contain hidden sm:block" />
          <div className="min-w-0">
            <h1 className="text-sm sm:text-base font-bold text-surface-900 truncate">
              {exam?.title}
            </h1>
            <p className="text-xs text-surface-500 truncate">
              {user?.name} • {answeredCount}/{questions.length} terjawab
            </p>
          </div>
        </div>

        <div className="flex items-center gap-2 sm:gap-3 shrink-0">
          <SyncIndicator syncStatus={syncStatus} pendingCount={pendingCount} onRetry={flushNow} />
          <StickyTimer remainingMs={remainingMs} />
        </div>
      </header>

      {/* Main Split Workspace */}
      <div className="flex-1 max-w-7xl w-full mx-auto px-4 sm:px-6 py-6 grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
        {/* Question Card */}
        <div className="lg:col-span-8 space-y-5">
          {currentQuestion && (
            <div className="card p-6 space-y-6 select-none">
              <div className="flex flex-wrap items-center justify-between gap-2 pb-4 border-b border-surface-200">
                <div className="flex items-center gap-2">
                  <span className="px-3 py-1 rounded-lg bg-primary-600 text-white font-bold text-sm">
                    Soal No. {activeIndex + 1}
                  </span>
                  <span className="px-2.5 py-1 rounded-lg bg-surface-100 text-surface-700 font-semibold text-xs">
                    {TYPE_LABELS[currentQuestion.type] || currentQuestion.type}
                  </span>
                </div>

                <button
                  type="button"
                  onClick={() => toggleMark(currentQuestion.question_id)}
                  className={`btn btn-sm ${
                    markedQuestions[currentQuestion.question_id]
                      ? 'bg-warning-400 text-white'
                      : 'btn-outline'
                  }`}
                >
                  {markedQuestions[currentQuestion.question_id] ? (
                    <BookmarkSolidIcon className="w-4 h-4" />
                  ) : (
                    <BookmarkIcon className="w-4 h-4" />
                  )}
                  Ragu-ragu
                </button>
              </div>

              <div className="space-y-4">
                <RichHtmlMath html={currentQuestion.question} className="text-base text-surface-900" />
                {currentQuestion.image && (
                  <img
                    src={`/storage/questions/${currentQuestion.image}`}
                    alt="Gambar soal"
                    className="max-h-72 rounded-xl border border-surface-200"
                  />
                )}
              </div>

              <AnswerOptions
                question={currentQuestion}
                value={answers[currentQuestion.question_id]}
                onChange={(val) => setAnswer(currentQuestion.question_id, val)}
              />

              <div className="flex items-center justify-between pt-4 border-t border-surface-200">
                <button
                  type="button"
                  disabled={activeIndex <= 0}
                  onClick={() => goToQuestion(activeIndex - 1)}
                  className="btn btn-outline"
                >
                  <ChevronLeftIcon className="w-4 h-4" />
                  Sebelumnya
                </button>

                {activeIndex < questions.length - 1 ? (
                  <button
                    type="button"
                    onClick={() => goToQuestion(activeIndex + 1)}
                    className="btn btn-primary"
                  >
                    Selanjutnya
                    <ChevronRightIcon className="w-4 h-4" />
                  </button>
                ) : (
                  <button
                    type="button"
                    onClick={() => setSubmitModalOpen(true)}
                    className="btn btn-success"
                  >
                    <PaperAirplaneIcon className="w-4 h-4" />
                    Selesai Ujian
                  </button>
                )}
              </div>
            </div>
          )}
        </div>

        {/* Right Sidebar: Question Navigation Grid */}
        <div className="lg:col-span-4 space-y-4 lg:sticky lg:top-22">
          <div className="card p-5 space-y-4">
            <h2 className="text-sm font-bold text-surface-900 uppercase tracking-wide">
              Navigasi Soal
            </h2>
            <QuestionGrid
              questions={questions}
              answers={answers}
              markedQuestions={markedQuestions}
              activeIndex={activeIndex}
              onSelect={goToQuestion}
            />

            <button
              type="button"
              onClick={() => setSubmitModalOpen(true)}
              className="btn btn-success w-full mt-2"
            >
              <PaperAirplaneIcon className="w-4 h-4" />
              Kumpulkan Ujian
            </button>
          </div>
        </div>
      </div>

      {/* Submit Confirmation Modal */}
      <Modal
        open={submitModalOpen}
        onClose={() => setSubmitModalOpen(false)}
        title="Konfirmasi Selesai Ujian"
      >
        <div className="space-y-4 text-sm text-surface-700">
          <p>Pastikan semua jawaban sudah Anda periksa sebelum mengakhiri ujian.</p>
          <div className="grid grid-cols-3 gap-2 text-center bg-surface-50 p-3 rounded-xl border border-surface-200">
            <div>
              <span className="block text-xs text-surface-500">Terjawab</span>
              <span className="text-lg font-bold text-success-600">{answeredCount}</span>
            </div>
            <div>
              <span className="block text-xs text-surface-500">Ragu-ragu</span>
              <span className="text-lg font-bold text-warning-600">{markedCount}</span>
            </div>
            <div>
              <span className="block text-xs text-surface-500">Belum</span>
              <span className="text-lg font-bold text-surface-600">
                {Math.max(0, questions.length - answeredCount)}
              </span>
            </div>
          </div>
          {buildDirtyPayload().length > 0 && (
            <p className="text-xs text-primary-700 bg-primary-50 p-2.5 rounded-lg">
              {buildDirtyPayload().length} jawaban tersimpan lokal akan ikut dikirim saat submit.
            </p>
          )}
          <div className="flex justify-end gap-2 pt-2">
            <button
              type="button"
              onClick={() => setSubmitModalOpen(false)}
              className="btn btn-outline"
            >
              Kembali Mengerjakan
            </button>
            <button
              type="button"
              disabled={submitting}
              onClick={handleEndExam}
              className="btn btn-success"
            >
              {submitting ? 'Mengirim...' : 'Ya, Selesaikan Ujian'}
            </button>
          </div>
        </div>
      </Modal>

      <CheatWarningModal
        open={showWarningModal && !needsFullscreen}
        message={warningMessage}
        leaveCount={leaveCount}
        onClose={() => setShowWarningModal(false)}
      />

      {needsFullscreen && (
        <div
          role="dialog"
          aria-modal="true"
          aria-labelledby="fullscreen-required-title"
          className="fixed inset-0 z-50 flex items-center justify-center bg-surface-900/90 backdrop-blur-sm p-4"
        >
          <div className="card p-7 max-w-md w-full text-center space-y-5">
            <div className="w-14 h-14 bg-warning-100 text-warning-700 rounded-full flex items-center justify-center mx-auto">
              {leaveCount > 0 ? (
                <ShieldExclamationIcon className="w-8 h-8" aria-hidden="true" />
              ) : (
                <ArrowsPointingOutIcon className="w-8 h-8" aria-hidden="true" />
              )}
            </div>
            <div className="space-y-2">
              <h2 id="fullscreen-required-title" className="text-xl font-bold text-surface-900">
                Mode Full-Screen Diperlukan
              </h2>
              <p className="text-sm text-surface-600">
                {warningMessage || 'Ujian ini mewajibkan Anda berada dalam mode layar penuh (full-screen).'}
              </p>
              {leaveCount > 0 && (
                <p className="inline-flex px-3 py-1 rounded-full text-xs font-semibold bg-danger-50 text-danger-700 border border-danger-200">
                  Pelanggaran tercatat: {leaveCount}x
                </p>
              )}
            </div>
            {fsRetryError && (
              <p role="alert" className="text-sm text-danger-600 font-medium">
                {fsRetryError}
              </p>
            )}
            <button
              type="button"
              onClick={handleReenterFullscreen}
              className="btn btn-primary w-full py-3"
            >
              <ArrowsPointingOutIcon className="w-5 h-5" aria-hidden="true" />
              <span>Aktifkan Kembali Full-Screen</span>
            </button>
          </div>
        </div>
      )}
    </div>
  );
}
