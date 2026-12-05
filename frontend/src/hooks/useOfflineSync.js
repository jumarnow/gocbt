import { useEffect, useRef } from 'react';
import { studentApi } from '../api/student.api';
import { useExamStore } from '../stores/useExamStore';

export function useOfflineSync(enabled = true) {
  const dirtyQuestionIds = useExamStore((s) => s.dirtyQuestionIds);
  const syncStatus = useExamStore((s) => s.syncStatus);
  const examGroupId = useExamStore((s) => s.examGroupId);

  const debounceRef = useRef(null);
  const syncingRef = useRef(false);

  const pendingCount = Object.keys(dirtyQuestionIds).length;

  const flushNow = async () => {
    if (!enabled || !examGroupId || syncingRef.current) return;
    const state = useExamStore.getState();
    const dirtyItems = state.buildDirtyPayload();
    if (dirtyItems.length === 0) {
      state.setSyncStatus('synced');
      return;
    }

    syncingRef.current = true;
    state.setSyncStatus('syncing');

    try {
      await studentApi.syncDraft({
        exam_group_id: state.examGroupId,
        duration: state.remainingMs,
        answers: dirtyItems,
      });
      state.clearDirtyIds(dirtyItems.map((d) => d.question_id));
    } catch (err) {
      if (err.response?.data?.code === 'EXAM_BLOCKED') {
        window.dispatchEvent(new CustomEvent('cbt:exam-blocked'));
      }
      state.setSyncStatus('error');
    } finally {
      syncingRef.current = false;
    }
  };

  // Debounced sync (500ms) whenever dirty answers change
  useEffect(() => {
    if (!enabled || pendingCount === 0) return;
    if (debounceRef.current) clearTimeout(debounceRef.current);
    debounceRef.current = setTimeout(() => {
      flushNow();
    }, 500);
    return () => {
      if (debounceRef.current) clearTimeout(debounceRef.current);
    };
  }, [enabled, pendingCount, dirtyQuestionIds]);

  // Background retry loop every 5 seconds while unsynced answers remain
  useEffect(() => {
    if (!enabled) return;
    const interval = setInterval(() => {
      const st = useExamStore.getState();
      if (Object.keys(st.dirtyQuestionIds).length > 0) {
        flushNow();
      }
    }, 5000);
    return () => clearInterval(interval);
  }, [enabled, examGroupId]);

  // Keepalive flush on pagehide / tab close
  useEffect(() => {
    if (!enabled) return;
    const onPageHide = () => {
      const st = useExamStore.getState();
      const dirtyItems = st.buildDirtyPayload();
      if (!st.examGroupId || dirtyItems.length === 0) return;

      const token = localStorage.getItem('cbt_token');
      fetch('/api/student/exams/sync', {
        method: 'POST',
        keepalive: true,
        credentials: 'include',
        headers: {
          'Content-Type': 'application/json',
          ...(token ? { Authorization: `Bearer ${token}` } : {}),
        },
        body: JSON.stringify({
          exam_group_id: st.examGroupId,
          duration: st.remainingMs,
          answers: dirtyItems,
        }),
      }).catch(() => {});
    };

    window.addEventListener('pagehide', onPageHide);
    return () => window.removeEventListener('pagehide', onPageHide);
  }, [enabled]);

  return {
    syncStatus,
    pendingCount,
    flushNow,
  };
}
