import { useEffect, useState } from 'react';
import { studentApi } from '../api/student.api';
import { useExamStore } from '../stores/useExamStore';

export function useAntiCheat(examGroupId, isActive = true, onBlocked = null) {
  const [showWarningModal, setShowWarningModal] = useState(false);
  const [warningMessage, setWarningMessage] = useState('');
  const [leaveCount, setLeaveCount] = useState(0);

  useEffect(() => {
    if (!isActive || !examGroupId) return;

    let reporting = false;
    const reportLeave = async (reason) => {
      if (reporting) return;
      reporting = true;
      setWarningMessage(reason);
      setShowWarningModal(true);

      try {
        const st = useExamStore.getState();
        const res = await studentApi.leaveExam(examGroupId, {
          duration: st.remainingMs,
          answers: st.buildDirtyPayload(),
        });
        setLeaveCount(res.leave_count || 1);
        if (res.is_blocked && onBlocked) {
          onBlocked();
        }
      } catch {
        // Offline fallback still displays local warning
      } finally {
        setTimeout(() => {
          reporting = false;
        }, 1200);
      }
    };

    const handleVisibility = () => {
      if (document.hidden) {
        reportLeave('Anda terdeteksi berpindah tab atau meminimalkan browser.');
      }
    };

    const handleBlur = () => {
      reportLeave('Anda terdeteksi keluar dari jendela ujian (Window kehilangan fokus).');
    };

    const preventDefault = (e) => e.preventDefault();
    const preventKeys = (e) => {
      if (
        e.key === 'F12' ||
        (e.ctrlKey && ['c', 'v', 'x', 'p', 'u'].includes(e.key.toLowerCase())) ||
        (e.ctrlKey && e.shiftKey && ['i', 'j', 'c'].includes(e.key.toLowerCase()))
      ) {
        e.preventDefault();
      }
    };

    document.addEventListener('visibilitychange', handleVisibility);
    window.addEventListener('blur', handleBlur);
    document.addEventListener('contextmenu', preventDefault);
    document.addEventListener('copy', preventDefault);
    document.addEventListener('keydown', preventKeys);

    return () => {
      document.removeEventListener('visibilitychange', handleVisibility);
      window.removeEventListener('blur', handleBlur);
      document.removeEventListener('contextmenu', preventDefault);
      document.removeEventListener('copy', preventDefault);
      document.removeEventListener('keydown', preventKeys);
    };
  }, [examGroupId, isActive, onBlocked]);

  return {
    showWarningModal,
    setShowWarningModal,
    warningMessage,
    leaveCount,
  };
}
