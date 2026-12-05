import api from './client';

export const studentApi = {
  getDashboard: () => api.get('/student/dashboard').then((r) => r.data.data || []),
  getConfirmation: (examGroupId) =>
    api.get(`/student/exams/${examGroupId}/confirmation`).then((r) => r.data.data),
  startExam: (examGroupId, token) =>
    api.post(`/student/exams/${examGroupId}/start`, { token }).then((r) => r.data.data),
  getWorkspace: (examGroupId) =>
    api.get(`/student/exams/${examGroupId}/workspace`).then((r) => r.data.data),
  getTimer: (examGroupId) =>
    api.get(`/student/exams/${examGroupId}/time`).then((r) => r.data.data),
  syncDraft: (payload) => api.post('/student/exams/sync', payload).then((r) => r.data.data),
  leaveExam: (examGroupId, payload) =>
    api.post(`/student/exams/${examGroupId}/leave`, payload).then((r) => r.data.data),
  endExam: (payload) => api.post('/student/exams/end', payload).then((r) => r.data.data),
  getResult: (examGroupId) =>
    api.get(`/student/exams/${examGroupId}/result`).then((r) => r.data.data),
};
