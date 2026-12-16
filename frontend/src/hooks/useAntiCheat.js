import { useEffect, useState } from 'react';
import { studentApi } from '../api/student.api';
import { useExamStore } from '../stores/useExamStore';
import { isFullscreenActive } from '../utils/fullscreen';

export function useAntiCheat(
  examGroupId,
  isActive = true,
  onBlocked = null,
  requireFullscreen = false
) {
  const [showWarningModal, setShowWarningModal] = useState(false);
  const [warningMessage, setWarningMessage] = useState('');
  const [leaveCount, setLeaveCount] = useState(0);
  const [needsFullscreen, setNeedsFullscreen] = useState(false);

  useEffect(() => {
    if (!isActive || !examGroupId) {
      setNeedsFullscreen(false);
      return;
    }

    if (requireFullscreen) {
      setNeedsFullscreen(!isFullscreenActive());
    } else {
      setNeedsFullscreen(false);
    }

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

    const handleFullscreenChange = () => {
      if (!requireFullscreen) return;
      const active = isFullscreenActive();
      setNeedsFullscreen(!active);
      if (!active) {
        reportLeave('Anda terdeteksi keluar dari mode layar penuh (full-screen).');
      }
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
    document.addEventListener('fullscreenchange', handleFullscreenChange);
    document.addEventListener('webkitfullscreenchange', handleFullscreenChange);
    document.addEventListener('contextmenu', preventDefault);
    document.addEventListener('copy', preventDefault);
    document.addEventListener('keydown', preventKeys);

    return () => {
      document.removeEventListener('visibilitychange', handleVisibility);
      window.removeEventListener('blur', handleBlur);
      document.removeEventListener('fullscreenchange', handleFullscreenChange);
      document.removeEventListener('webkitfullscreenchange', handleFullscreenChange);
      document.removeEventListener('contextmenu', preventDefault);
      document.removeEventListener('copy', preventDefault);
      document.removeEventListener('keydown', preventKeys);
    };
  }, [examGroupId, isActive, onBlocked, requireFullscreen]);

  return {
    showWarningModal,
    setShowWarningModal,
    warningMessage,
    leaveCount,
    needsFullscreen,
  };
}
