import { lazy, Suspense, useEffect, useState } from 'react';
import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { Toaster } from 'sonner';
import { useAuthStore } from './stores/useAuthStore';
import ProtectedRoute from './components/layout/ProtectedRoute';

// Eager load lightweight auth & student core routes
import StudentLoginPage from './pages/auth/StudentLoginPage';
import StaffLoginPage from './pages/auth/StaffLoginPage';
import StudentDashboardPage from './pages/student/DashboardPage';
import ExamConfirmationPage from './pages/student/ExamConfirmationPage';
import ExamFullscreenGatePage from './pages/student/ExamFullscreenGatePage';
import ExamWorkspacePage from './pages/student/ExamWorkspacePage';
import ExamResultPage from './pages/student/ExamResultPage';

// Lazy-load Admin/Guru backoffice chunks so students never download Chart.js or backoffice UI
const DashboardPage = lazy(() => import('./pages/admin/DashboardPage'));
const LessonsPage = lazy(() => import('./pages/admin/LessonsPage'));
const ClassroomsPage = lazy(() => import('./pages/admin/ClassroomsPage'));
const UsersPage = lazy(() => import('./pages/admin/UsersPage'));
const StudentsPage = lazy(() => import('./pages/admin/StudentsPage'));
const QuestionBankPage = lazy(() => import('./pages/admin/QuestionBankPage'));
const QuestionFormPage = lazy(() => import('./pages/admin/QuestionFormPage'));
const ExamsPage = lazy(() => import('./pages/admin/ExamsPage'));
const ExamDetailPage = lazy(() => import('./pages/admin/ExamDetailPage'));
const ExamSessionsPage = lazy(() => import('./pages/admin/ExamSessionsPage'));
const ExamSessionEnrollPage = lazy(() => import('./pages/admin/ExamSessionEnrollPage'));
const LiveMonitoringPage = lazy(() => import('./pages/admin/LiveMonitoringPage'));
const ReportsPage = lazy(() => import('./pages/admin/ReportsPage'));
const ReportDetailPage = lazy(() => import('./pages/admin/ReportDetailPage'));
const ReportAnalyzePage = lazy(() => import('./pages/admin/ReportAnalyzePage'));
const PrintCardsPage = lazy(() => import('./pages/admin/PrintCardsPage'));
const SettingsPage = lazy(() => import('./pages/admin/SettingsPage'));
const ProfilePage = lazy(() => import('./pages/admin/ProfilePage'));
const SuperAdminDashboardPage = lazy(() => import('./pages/superadmin/SuperAdminDashboardPage'));
const SchoolsPage = lazy(() => import('./pages/superadmin/SchoolsPage'));
const SchoolAdminsPage = lazy(() => import('./pages/superadmin/SchoolAdminsPage'));
const LiveExamsPage = lazy(() => import('./pages/superadmin/LiveExamsPage'));
const ServerMonitorPage = lazy(() => import('./pages/superadmin/ServerMonitorPage'));

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      refetchOnWindowFocus: false,
      retry: 1,
    },
  },
});

function PageLoader() {
  return (
    <div className="min-h-screen flex items-center justify-center bg-surface-50 text-sm text-surface-500">
      Memuat halaman...
    </div>
  );
}

function AppRoutes() {
  const bootstrap = useAuthStore((s) => s.bootstrap);
  const [expiredMessage, setExpiredMessage] = useState('');

  useEffect(() => {
    bootstrap();
    const handler = (e) => setExpiredMessage(e.detail || 'Masa aktif sewa aplikasi telah habis.');
    window.addEventListener('cbt:subscription-expired', handler);
    return () => window.removeEventListener('cbt:subscription-expired', handler);
  }, [bootstrap]);

  return (
    <>
      {expiredMessage && (
        <div className="bg-danger-600 text-white text-center text-xs sm:text-sm font-medium py-2 px-4">
          {expiredMessage}
        </div>
      )}

      <Suspense fallback={<PageLoader />}>
        <Routes>
          <Route path="/" element={<StudentLoginPage />} />
          <Route path="/login" element={<StaffLoginPage />} />

          {/* Back-Office Superadmin Routes */}
          <Route path="/superadmin/dashboard" element={<ProtectedRoute allowedRoles={['superadmin']}><SuperAdminDashboardPage /></ProtectedRoute>} />
          <Route path="/superadmin/schools" element={<ProtectedRoute allowedRoles={['superadmin']}><SchoolsPage /></ProtectedRoute>} />
          <Route path="/superadmin/school-admins" element={<ProtectedRoute allowedRoles={['superadmin']}><SchoolAdminsPage /></ProtectedRoute>} />
          <Route path="/superadmin/live-exams" element={<ProtectedRoute allowedRoles={['superadmin']}><LiveExamsPage /></ProtectedRoute>} />
          <Route path="/superadmin/server-monitor" element={<ProtectedRoute allowedRoles={['superadmin']}><ServerMonitorPage /></ProtectedRoute>} />
          <Route path="/superadmin/profile" element={<ProtectedRoute allowedRoles={['superadmin']}><ProfilePage /></ProtectedRoute>} />

          {/* Admin Routes */}
          <Route path="/admin/dashboard" element={<ProtectedRoute allowedRoles={['admin']}><DashboardPage /></ProtectedRoute>} />
          <Route path="/admin/lessons" element={<ProtectedRoute allowedRoles={['admin']}><LessonsPage /></ProtectedRoute>} />
          <Route path="/admin/classrooms" element={<ProtectedRoute allowedRoles={['admin']}><ClassroomsPage /></ProtectedRoute>} />
          <Route path="/admin/users" element={<ProtectedRoute allowedRoles={['admin']}><UsersPage /></ProtectedRoute>} />
          <Route path="/admin/students" element={<ProtectedRoute allowedRoles={['admin']}><StudentsPage /></ProtectedRoute>} />
          <Route path="/admin/questions" element={<ProtectedRoute allowedRoles={['admin']}><QuestionBankPage /></ProtectedRoute>} />
          <Route path="/admin/questions/create" element={<ProtectedRoute allowedRoles={['admin']}><QuestionFormPage /></ProtectedRoute>} />
          <Route path="/admin/questions/:id/edit" element={<ProtectedRoute allowedRoles={['admin']}><QuestionFormPage /></ProtectedRoute>} />
          <Route path="/admin/exams" element={<ProtectedRoute allowedRoles={['admin']}><ExamsPage /></ProtectedRoute>} />
          <Route path="/admin/exams/:id" element={<ProtectedRoute allowedRoles={['admin']}><ExamDetailPage /></ProtectedRoute>} />
          <Route path="/admin/sessions" element={<ProtectedRoute allowedRoles={['admin']}><ExamSessionsPage /></ProtectedRoute>} />
          <Route path="/admin/sessions/:id/enroll" element={<ProtectedRoute allowedRoles={['admin']}><ExamSessionEnrollPage /></ProtectedRoute>} />
          <Route path="/admin/monitoring" element={<ProtectedRoute allowedRoles={['admin']}><LiveMonitoringPage /></ProtectedRoute>} />
          <Route path="/admin/reports" element={<ProtectedRoute allowedRoles={['admin']}><ReportsPage /></ProtectedRoute>} />
          <Route path="/admin/reports/:id" element={<ProtectedRoute allowedRoles={['admin']}><ReportDetailPage /></ProtectedRoute>} />
          <Route path="/admin/reports/:id/analyze/:studentId" element={<ProtectedRoute allowedRoles={['admin']}><ReportAnalyzePage /></ProtectedRoute>} />
          <Route path="/admin/print-cards" element={<ProtectedRoute allowedRoles={['admin']}><PrintCardsPage /></ProtectedRoute>} />
          <Route path="/admin/settings" element={<ProtectedRoute allowedRoles={['admin']}><SettingsPage /></ProtectedRoute>} />
          <Route path="/admin/profile" element={<ProtectedRoute allowedRoles={['admin']}><ProfilePage /></ProtectedRoute>} />

          {/* Teacher Routes */}
          <Route path="/guru/dashboard" element={<ProtectedRoute allowedRoles={['guru']}><DashboardPage /></ProtectedRoute>} />
          <Route path="/guru/lessons" element={<ProtectedRoute allowedRoles={['guru']}><LessonsPage /></ProtectedRoute>} />
          <Route path="/guru/questions" element={<ProtectedRoute allowedRoles={['guru']}><QuestionBankPage /></ProtectedRoute>} />
          <Route path="/guru/questions/create" element={<ProtectedRoute allowedRoles={['guru']}><QuestionFormPage /></ProtectedRoute>} />
          <Route path="/guru/questions/:id/edit" element={<ProtectedRoute allowedRoles={['guru']}><QuestionFormPage /></ProtectedRoute>} />
          <Route path="/guru/exams" element={<ProtectedRoute allowedRoles={['guru']}><ExamsPage /></ProtectedRoute>} />
          <Route path="/guru/exams/:id" element={<ProtectedRoute allowedRoles={['guru']}><ExamDetailPage /></ProtectedRoute>} />
          <Route path="/guru/sessions" element={<ProtectedRoute allowedRoles={['guru']}><ExamSessionsPage /></ProtectedRoute>} />
          <Route path="/guru/sessions/:id/enroll" element={<ProtectedRoute allowedRoles={['guru']}><ExamSessionEnrollPage /></ProtectedRoute>} />
          <Route path="/guru/monitoring" element={<ProtectedRoute allowedRoles={['guru']}><LiveMonitoringPage /></ProtectedRoute>} />
          <Route path="/guru/reports" element={<ProtectedRoute allowedRoles={['guru']}><ReportsPage /></ProtectedRoute>} />
          <Route path="/guru/reports/:id" element={<ProtectedRoute allowedRoles={['guru']}><ReportDetailPage /></ProtectedRoute>} />
          <Route path="/guru/reports/:id/analyze/:studentId" element={<ProtectedRoute allowedRoles={['guru']}><ReportAnalyzePage /></ProtectedRoute>} />
          <Route path="/guru/print-cards" element={<ProtectedRoute allowedRoles={['guru']}><PrintCardsPage /></ProtectedRoute>} />
          <Route path="/guru/profile" element={<ProtectedRoute allowedRoles={['guru']}><ProfilePage /></ProtectedRoute>} />

          {/* Student Routes */}
          <Route path="/student/dashboard" element={<ProtectedRoute allowedRoles={['student']}><StudentDashboardPage /></ProtectedRoute>} />
          <Route path="/student/exams/:id/confirm" element={<ProtectedRoute allowedRoles={['student']}><ExamConfirmationPage /></ProtectedRoute>} />
          <Route path="/student/exams/:id/fullscreen" element={<ProtectedRoute allowedRoles={['student']}><ExamFullscreenGatePage /></ProtectedRoute>} />
          <Route path="/student/exams/:id/work" element={<ProtectedRoute allowedRoles={['student']}><ExamWorkspacePage /></ProtectedRoute>} />
          <Route path="/student/exams/:id/result" element={<ProtectedRoute allowedRoles={['student']}><ExamResultPage /></ProtectedRoute>} />

          <Route path="*" element={<Navigate to="/" replace />} />
        </Routes>
      </Suspense>
    </>
  );
}

export default function App() {
  return (
    <QueryClientProvider client={queryClient}>
      <BrowserRouter>
        <AppRoutes />
        <Toaster position="top-right" richColors />
      </BrowserRouter>
    </QueryClientProvider>
  );
}
