import { create } from 'zustand';

function storageKey(examGroupId, studentId) {
  return `cbt_exam_state_${examGroupId}_${studentId}`;
}

function loadPersisted(key) {
  try {
    const raw = localStorage.getItem(key);
    return raw ? JSON.parse(raw) : null;
  } catch {
    return null;
  }
}

function savePersisted(key, data) {
  try {
    localStorage.setItem(key, JSON.stringify(data));
  } catch {
    // Ignore storage quota errors
  }
}

export const useExamStore = create((set, get) => ({
  storageKey: null,
  examGroupId: null,
  exam: null,
  examSession: null,
  grade: null,
  questions: [],
  answers: {}, // { [questionId]: value }
  markedQuestions: {}, // { [questionId]: boolean }
  dirtyQuestionIds: {}, // { [questionId]: true }
  activeIndex: 0,
  remainingMs: 0,
  startedAtClient: null,
  minTimeSubmit: 0,
  enableMinTimeSubmit: false,
  enableAutoBlock: false,
  enableFullscreen: false,
  syncStatus: 'synced', // 'synced' | 'syncing' | 'error'

  hydrate: (payload, studentId) => {
    const egId = payload.exam_group?.id;
    const key = storageKey(egId, studentId);
    const local = loadPersisted(key);

    const serverAnswers = {};
    for (const q of payload.questions || []) {
      if (q.student_answer !== null && q.student_answer !== undefined && q.student_answer !== '') {
        serverAnswers[q.question_id] = q.student_answer;
      }
    }

    // Merge local unsynced dirty answers on top of server answers for offline-first recovery
    const mergedAnswers = { ...serverAnswers, ...(local?.answers || {}) };
    const dirtyIds = local?.dirtyQuestionIds || {};
    const marked = local?.markedQuestions || {};
    const remainingMs =
      local?.remainingMs !== undefined && local?.remainingMs < payload.remaining_ms
        ? local.remainingMs
        : payload.remaining_ms;

    set({
      storageKey: key,
      examGroupId: egId,
      exam: payload.exam,
      examSession: payload.exam_session,
      grade: payload.grade,
      questions: payload.questions || [],
      answers: mergedAnswers,
      markedQuestions: marked,
      dirtyQuestionIds: dirtyIds,
      activeIndex: local?.activeIndex || 0,
      remainingMs: Math.max(0, remainingMs || 0),
      minTimeSubmit: payload.min_time_submit || 0,
      enableMinTimeSubmit: Boolean(payload.enable_min_time_submit),
      enableAutoBlock: Boolean(payload.enable_auto_block),
      enableFullscreen: Boolean(payload.enable_fullscreen),
      syncStatus: Object.keys(dirtyIds).length > 0 ? 'error' : 'synced',
    });

    savePersisted(key, {
      answers: mergedAnswers,
      markedQuestions: marked,
      dirtyQuestionIds: dirtyIds,
      activeIndex: local?.activeIndex || 0,
      remainingMs: Math.max(0, remainingMs || 0),
    });
  },

  persistLocal: () => {
    const st = get();
    if (!st.storageKey) return;
    savePersisted(st.storageKey, {
      answers: st.answers,
      markedQuestions: st.markedQuestions,
      dirtyQuestionIds: st.dirtyQuestionIds,
      activeIndex: st.activeIndex,
      remainingMs: st.remainingMs,
    });
  },

  setAnswer: (questionId, value) => {
    set((state) => ({
      answers: { ...state.answers, [questionId]: value },
      dirtyQuestionIds: { ...state.dirtyQuestionIds, [questionId]: true },
    }));
    get().persistLocal();
  },

  toggleMark: (questionId) => {
    set((state) => ({
      markedQuestions: {
        ...state.markedQuestions,
        [questionId]: !state.markedQuestions[questionId],
      },
    }));
    get().persistLocal();
  },

  goToQuestion: (index) => {
    const total = get().questions.length;
    if (index < 0 || index >= total) return;
    set({ activeIndex: index });
    get().persistLocal();
  },

  tickTimer: () => {
    const next = Math.max(0, get().remainingMs - 1000);
    set({ remainingMs: next });
    return next;
  },

  syncServerRemainingMs: (serverRemainingMs) => {
    const cur = get().remainingMs;
    if (Math.abs(cur - serverRemainingMs) > 5000) {
      set({ remainingMs: Math.max(0, serverRemainingMs) });
      get().persistLocal();
    }
  },

  setSyncStatus: (syncStatus) => set({ syncStatus }),

  clearDirtyIds: (syncedQIDs) => {
    set((state) => {
      const nextDirty = { ...state.dirtyQuestionIds };
      for (const qid of syncedQIDs) {
        delete nextDirty[qid];
      }
      return {
        dirtyQuestionIds: nextDirty,
        syncStatus: Object.keys(nextDirty).length === 0 ? 'synced' : state.syncStatus,
      };
    });
    get().persistLocal();
  },

  buildDirtyPayload: () => {
    const st = get();
    const qIds = Object.keys(st.dirtyQuestionIds);
    return qIds.map((qid) => ({
      question_id: Number(qid),
      answer: st.answers[qid] ?? '',
    }));
  },

  clearExamStorage: () => {
    const key = get().storageKey;
    if (key) {
      localStorage.removeItem(key);
    }
    set({
      storageKey: null,
      examGroupId: null,
      questions: [],
      answers: {},
      markedQuestions: {},
      dirtyQuestionIds: {},
      activeIndex: 0,
      remainingMs: 0,
      syncStatus: 'synced',
    });
  },
}));
