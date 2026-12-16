import api from './client';

export const authApi = {
  getPublicSettings: () => api.get('/public/settings').then((r) => r.data.data),
  getLicense: () => api.get('/license').then((r) => r.data.data),
  staffLogin: (payload) => api.post('/auth/login', payload).then((r) => r.data.data),
  studentLogin: (payload) => api.post('/student/login', payload).then((r) => r.data.data),
  logoutStaff: () => api.post('/auth/logout'),
  logoutStudent: () => api.post('/student/logout'),
  stopImpersonation: () => api.post('/auth/stop-impersonation').then((r) => r.data.data),
  me: () => api.get('/auth/me').then((r) => r.data.data),
  updateProfile: (payload) => api.put('/profile', payload).then((r) => r.data),
};

export const adminApi = {
  // Lessons
  listLessons: (params) => api.get('/admin/lessons', { params }).then((r) => r.data),
  listAllLessons: () => api.get('/admin/lessons/all').then((r) => r.data.data),
  createLesson: (payload) => api.post('/admin/lessons', payload).then((r) => r.data),
  updateLesson: (id, payload) => api.put(`/admin/lessons/${id}`, payload).then((r) => r.data),
  deleteLesson: (id) => api.delete(`/admin/lessons/${id}`).then((r) => r.data),

  // Classrooms
  listClassrooms: (params) => api.get('/admin/classrooms', { params }).then((r) => r.data),
  listAllClassrooms: () => api.get('/admin/classrooms/all').then((r) => r.data.data),
  createClassroom: (payload) => api.post('/admin/classrooms', payload).then((r) => r.data),
  updateClassroom: (id, payload) => api.put(`/admin/classrooms/${id}`, payload).then((r) => r.data),
  deleteClassroom: (id) => api.delete(`/admin/classrooms/${id}`).then((r) => r.data),

  // Teachers / Users
  listTeachers: (params) => api.get('/admin/users', { params }).then((r) => r.data),
  createTeacher: (payload) => api.post('/admin/users', payload).then((r) => r.data),
  updateTeacher: (id, payload) => api.put(`/admin/users/${id}`, payload).then((r) => r.data),
  deleteTeacher: (id) => api.delete(`/admin/users/${id}`).then((r) => r.data),

  // Students
  listStudents: (params) => api.get('/admin/students', { params }).then((r) => r.data),
  createStudent: (payload) => api.post('/admin/students', payload).then((r) => r.data),
  updateStudent: (id, payload) => api.put(`/admin/students/${id}`, payload).then((r) => r.data),
  deleteStudent: (id) => api.delete(`/admin/students/${id}`).then((r) => r.data),
  exportStudentFormat: () =>
    api.get('/admin/students/export-format', { responseType: 'blob' }).then((r) => r.data),
  importStudents: (file) => {
    const fd = new FormData();
    fd.append('file', file);
    return api
      .post('/admin/students/import', fd, {
        headers: { 'Content-Type': 'multipart/form-data' },
      })
      .then((r) => r.data);
  },
};

export const superadminApi = {
  getDashboard: () => api.get('/superadmin/dashboard').then((r) => r.data.data),
  getSystemMetrics: () => api.get('/superadmin/system-metrics').then((r) => r.data.data),
  getProcesses: (params) => api.get('/superadmin/processes', { params }).then((r) => r.data.data),
  getLiveExams: (params) => api.get('/superadmin/live-exams', { params }).then((r) => r.data.data),

  // Schools
  listSchools: (params) => api.get('/superadmin/schools', { params }).then((r) => r.data),
  listAllSchools: () => api.get('/superadmin/schools/all').then((r) => r.data.data || []),
  getSchool: (id) => api.get(`/superadmin/schools/${id}`).then((r) => r.data.data),
  createSchool: (payload) => api.post('/superadmin/schools', payload).then((r) => r.data),
  updateSchool: (id, payload) => api.put(`/superadmin/schools/${id}`, payload).then((r) => r.data),
  deleteSchool: (id) => api.delete(`/superadmin/schools/${id}`).then((r) => r.data),

  // School Administrators
  listSchoolAdmins: (params) => api.get('/superadmin/school-admins', { params }).then((r) => r.data),
  createSchoolAdmin: (payload) => api.post('/superadmin/school-admins', payload).then((r) => r.data),
  updateSchoolAdmin: (id, payload) =>
    api.put(`/superadmin/school-admins/${id}`, payload).then((r) => r.data),
  deleteSchoolAdmin: (id) => api.delete(`/superadmin/school-admins/${id}`).then((r) => r.data),
  impersonateSchoolAdmin: (id) =>
    api.post(`/superadmin/school-admins/${id}/impersonate`).then((r) => r.data.data),
};

export const teacherApi = {
  listLessons: (params) => api.get('/guru/lessons', { params }).then((r) => r.data),
};

export const editorApi = {
  uploadImage: (file) => {
    const fd = new FormData();
    fd.append('image', file);
    return api
      .post('/editor/upload-image', fd, {
        headers: { 'Content-Type': 'multipart/form-data' },
      })
      .then((r) => r.data.data);
  },
};

export function createBackofficeApi(role = 'admin') {
  const base = role === 'guru' ? '/guru' : '/admin';

  return {
    listLessonsForSelect: async () => {
      if (role === 'guru') {
        const res = await api.get('/guru/lessons', { params: { per_page: 100 } });
        return res.data.data || [];
      }
      const res = await api.get('/admin/lessons/all');
      return res.data.data || [];
    },
    listClassroomsForSelect: () =>
      api.get(`${base}/classrooms/all`).then((r) => r.data.data || []),

    // Questions
    listQuestions: (params) => api.get(`${base}/questions`, { params }).then((r) => r.data),
    getQuestion: (id) => api.get(`${base}/questions/${id}`).then((r) => r.data.data),
    createQuestion: (formData) =>
      api
        .post(`${base}/questions`, formData, {
          headers: { 'Content-Type': 'multipart/form-data' },
        })
        .then((r) => r.data),
    updateQuestion: (id, formData) =>
      api
        .put(`${base}/questions/${id}`, formData, {
          headers: { 'Content-Type': 'multipart/form-data' },
        })
        .then((r) => r.data),
    deleteQuestion: (id) => api.delete(`${base}/questions/${id}`).then((r) => r.data),
    bulkDeleteQuestions: (ids) =>
      api.delete(`${base}/questions/bulk-destroy`, { data: { ids } }).then((r) => r.data),
    exportQuestionExcelFormat: () =>
      api.get(`${base}/questions/export-format`, { responseType: 'blob' }).then((r) => r.data),
    importQuestionsExcel: (file) => {
      const fd = new FormData();
      fd.append('file', file);
      return api
        .post(`${base}/questions/import`, fd, {
          headers: { 'Content-Type': 'multipart/form-data' },
        })
        .then((r) => r.data);
    },
    exportQuestionWordFormat: () =>
      api.get(`${base}/questions/export-format-word`, { responseType: 'blob' }).then((r) => r.data),
    importQuestionsWord: (file) => {
      const fd = new FormData();
      fd.append('file', file);
      return api
        .post(`${base}/questions/import-word`, fd, {
          headers: { 'Content-Type': 'multipart/form-data' },
        })
        .then((r) => r.data);
    },

    // Exams
    listExams: (params) => api.get(`${base}/exams`, { params }).then((r) => r.data),
    listAllExams: () => api.get(`${base}/exams/all`).then((r) => r.data.data || []),
    getExam: (id, params) => api.get(`${base}/exams/${id}`, { params }).then((r) => r.data.data),
    createExam: (payload) => api.post(`${base}/exams`, payload).then((r) => r.data),
    updateExam: (id, payload) => api.put(`${base}/exams/${id}`, payload).then((r) => r.data),
    deleteExam: (id) => api.delete(`${base}/exams/${id}`).then((r) => r.data),
    assignQuestionsRandom: (id, payload) =>
      api.post(`${base}/exams/${id}/assign-questions-random`, payload).then((r) => r.data),
    assignQuestionsManual: (id, questionIds) =>
      api.post(`${base}/exams/${id}/assign-questions-manual`, { question_ids: questionIds }).then((r) => r.data),
    removeExamQuestion: (examId, questionId) =>
      api.delete(`${base}/exams/${examId}/questions/${questionId}`).then((r) => r.data),

    // Exam Sessions & Enrollment
    listSessions: (params) => api.get(`${base}/exam-sessions`, { params }).then((r) => r.data),
    getSession: (id, params) => api.get(`${base}/exam-sessions/${id}`, { params }).then((r) => r.data.data),
    createSession: (payload) => api.post(`${base}/exam-sessions`, payload).then((r) => r.data),
    updateSession: (id, payload) => api.put(`${base}/exam-sessions/${id}`, payload).then((r) => r.data),
    deleteSession: (id) => api.delete(`${base}/exam-sessions/${id}`).then((r) => r.data),
    refreshSessionToken: (id) => api.post(`${base}/exam-sessions/${id}/refresh-token`).then((r) => r.data),
    listEnrollable: (id) => api.get(`${base}/exam-sessions/${id}/enroll`).then((r) => r.data.data),
    enrollStudents: (id, studentIds) =>
      api.post(`${base}/exam-sessions/${id}/enroll`, { student_ids: studentIds }).then((r) => r.data),
    unenrollStudent: (sessionId, groupId) =>
      api.delete(`${base}/exam-sessions/${sessionId}/enroll/${groupId}`).then((r) => r.data),

    // Dashboard
    getDashboard: () => api.get(`${base}/dashboard`).then((r) => r.data.data),

    // Reports & Manual Grading
    listReports: (params) => api.get(`${base}/reports`, { params }).then((r) => r.data.data),
    getReportDetail: (examId, params) =>
      api.get(`${base}/reports/${examId}`, { params }).then((r) => r.data.data),
    analyzeReport: (examId, studentId) =>
      api.get(`${base}/reports/${examId}/analyze/${studentId}`).then((r) => r.data.data),
    gradeAnswer: (examId, payload) =>
      api.post(`${base}/reports/${examId}/grade-answer`, payload).then((r) => r.data),
    recalculateGrade: (examId, studentId) =>
      api.post(`${base}/reports/${examId}/recalculate/${studentId}`).then((r) => r.data),
    unblockStudent: (gradeId) =>
      api.post(`${base}/reports/unblock/${gradeId}`).then((r) => r.data),
    finalizeStudent: (gradeId) =>
      api.post(`${base}/reports/finalize/${gradeId}`).then((r) => r.data),
    exportReportExcel: (params) =>
      api.get(`${base}/reports/export`, { params, responseType: 'blob' }).then((r) => r.data),

    // Live Monitoring
    listMonitoringSessions: () =>
      api.get(`${base}/monitoring/sessions`).then((r) => r.data.data || []),
    getSessionMonitoring: (sessionId, params) =>
      api.get(`${base}/monitoring/${sessionId}`, { params }).then((r) => r.data.data),
    resetStudentLogin: (studentId) =>
      api.post(`${base}/monitoring/reset-session/${studentId}`).then((r) => r.data),

    // Print Cards
    getPrintCardsConfig: () =>
      api.get(`${base}/print-cards/config`).then((r) => r.data.data),
    getPrintCardStudents: (classroomId) =>
      api.get(`${base}/print-cards/classrooms/${classroomId}/students`).then((r) => r.data.data || []),
    buildPrintCardsData: (payload) =>
      api.post(`${base}/print-cards/data`, payload).then((r) => r.data.data),
    updatePrintCardTemplate: (formData) =>
      api
        .post('/admin/print-cards/template', formData, {
          headers: { 'Content-Type': 'multipart/form-data' },
        })
        .then((r) => r.data),
    resetPrintCardTemplate: () =>
      api.delete('/admin/print-cards/template').then((r) => r.data),

    // Settings & Reset Data (Admin)
    getSettings: () => api.get('/admin/settings').then((r) => r.data.data),
    updateSettings: (formData) =>
      api
        .post('/admin/settings', formData, {
          headers: { 'Content-Type': 'multipart/form-data' },
        })
        .then((r) => r.data),
    resetAcademicData: (pin) =>
      api.post('/admin/settings/reset-data', { pin }).then((r) => r.data),
  };
}
