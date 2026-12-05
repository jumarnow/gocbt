import { useEffect, useState } from 'react';
import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { Toaster } from 'sonner';
import { useAuthStore } from './stores/useAuthStore';
import ProtectedRoute from './components/layout/ProtectedRoute';
import AdminLayout from './components/layout/AdminLayout';

import StudentLoginPage from './pages/auth/StudentLoginPage';
import StaffLoginPage from './pages/auth/StaffLoginPage';
import DashboardPage from './pages/admin/DashboardPage';
import LessonsPage from './pages/admin/LessonsPage';
import ClassroomsPage from './pages/admin/ClassroomsPage';
import UsersPage from './pages/admin/UsersPage';
import StudentsPage from './pages/admin/StudentsPage';
import QuestionBankPage from './pages/admin/QuestionBankPage';
import QuestionFormPage from './pages/admin/QuestionFormPage';
import ExamsPage from './pages/admin/ExamsPage';
import ExamDetailPage from './pages/admin/ExamDetailPage';
import ExamSessionsPage from './pages/admin/ExamSessionsPage';
import ExamSessionEnrollPage from './pages/admin/ExamSessionEnrollPage';
import ProfilePage from './pages/admin/ProfilePage';
import StudentDashboardPage from './pages/student/DashboardPage';
import ExamConfirmationPage from './pages/student/ExamConfirmationPage';
import ExamWorkspacePage from './pages/student/ExamWorkspacePage';
import ExamResultPage from './pages/student/ExamResultPage';

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      refetchOnWindowFocus: false,
      retry: 1,
    },
  },
});

function ComingSoonPage({ title }) {
  return (
    <AdminLayout title={title}>
      <div className="card p-8 text-center text-surface-500">
        <p className="text-base font-semibold text-surface-800">{title}</p>
        <p className="text-sm mt-1">Modul ini dijadwalkan pada Milestone berikutnya sesuai rencana implementasi.</p>
      </div>
    </AdminLayout>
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

      <Routes>
        <Route path="/" element={<StudentLoginPage />} />
        <Route path="/login" element={<StaffLoginPage />} />

        {/* Admin Routes */}
        <Route
          path="/admin/dashboard"
          element={
            <ProtectedRoute allowedRoles={['admin']}>
              <DashboardPage />
            </ProtectedRoute>
          }
        />
        <Route
          path="/admin/lessons"
          element={
            <ProtectedRoute allowedRoles={['admin']}>
              <LessonsPage />
            </ProtectedRoute>
          }
        />
        <Route
          path="/admin/classrooms"
          element={
            <ProtectedRoute allowedRoles={['admin']}>
              <ClassroomsPage />
            </ProtectedRoute>
          }
        />
        <Route
          path="/admin/users"
          element={
            <ProtectedRoute allowedRoles={['admin']}>
              <UsersPage />
            </ProtectedRoute>
          }
        />
        <Route
          path="/admin/students"
          element={
            <ProtectedRoute allowedRoles={['admin']}>
              <StudentsPage />
            </ProtectedRoute>
          }
        />
        <Route
          path="/admin/profile"
          element={
            <ProtectedRoute allowedRoles={['admin']}>
              <ProfilePage />
            </ProtectedRoute>
          }
        />
        <Route
          path="/admin/questions"
          element={
            <ProtectedRoute allowedRoles={['admin']}>
              <QuestionBankPage />
            </ProtectedRoute>
          }
        />
        <Route
          path="/admin/questions/create"
          element={
            <ProtectedRoute allowedRoles={['admin']}>
              <QuestionFormPage />
            </ProtectedRoute>
          }
        />
        <Route
          path="/admin/questions/:id/edit"
          element={
            <ProtectedRoute allowedRoles={['admin']}>
              <QuestionFormPage />
            </ProtectedRoute>
          }
        />
        <Route
          path="/admin/exams"
          element={
            <ProtectedRoute allowedRoles={['admin']}>
              <ExamsPage />
            </ProtectedRoute>
          }
        />
        <Route
          path="/admin/exams/:id"
          element={
            <ProtectedRoute allowedRoles={['admin']}>
              <ExamDetailPage />
            </ProtectedRoute>
          }
        />
        <Route
          path="/admin/sessions"
          element={
            <ProtectedRoute allowedRoles={['admin']}>
              <ExamSessionsPage />
            </ProtectedRoute>
          }
        />
        <Route
          path="/admin/sessions/:id/enroll"
          element={
            <ProtectedRoute allowedRoles={['admin']}>
              <ExamSessionEnrollPage />
            </ProtectedRoute>
          }
        />
        <Route
          path="/admin/monitoring"
          element={
            <ProtectedRoute allowedRoles={['admin']}>
              <ComingSoonPage title="Live Monitoring" />
            </ProtectedRoute>
          }
        />
        <Route
          path="/admin/reports"
          element={
            <ProtectedRoute allowedRoles={['admin']}>
              <ComingSoonPage title="Laporan Hasil" />
            </ProtectedRoute>
          }
        />
        <Route
          path="/admin/print-cards"
          element={
            <ProtectedRoute allowedRoles={['admin']}>
              <ComingSoonPage title="Cetak Kartu" />
            </ProtectedRoute>
          }
        />
        <Route
          path="/admin/settings"
          element={
            <ProtectedRoute allowedRoles={['admin']}>
              <ComingSoonPage title="Pengaturan" />
            </ProtectedRoute>
          }
        />

        {/* Teacher Routes */}
        <Route
          path="/guru/dashboard"
          element={
            <ProtectedRoute allowedRoles={['guru']}>
              <DashboardPage />
            </ProtectedRoute>
          }
        />
        <Route
          path="/guru/lessons"
          element={
            <ProtectedRoute allowedRoles={['guru']}>
              <LessonsPage />
            </ProtectedRoute>
          }
        />
        <Route
          path="/guru/profile"
          element={
            <ProtectedRoute allowedRoles={['guru']}>
              <ProfilePage />
            </ProtectedRoute>
          }
        />
        <Route
          path="/guru/questions"
          element={
            <ProtectedRoute allowedRoles={['guru']}>
              <QuestionBankPage />
            </ProtectedRoute>
          }
        />
        <Route
          path="/guru/questions/create"
          element={
            <ProtectedRoute allowedRoles={['guru']}>
              <QuestionFormPage />
            </ProtectedRoute>
          }
        />
        <Route
          path="/guru/questions/:id/edit"
          element={
            <ProtectedRoute allowedRoles={['guru']}>
              <QuestionFormPage />
            </ProtectedRoute>
          }
        />
        <Route
          path="/guru/exams"
          element={
            <ProtectedRoute allowedRoles={['guru']}>
              <ExamsPage />
            </ProtectedRoute>
          }
        />
        <Route
          path="/guru/exams/:id"
          element={
            <ProtectedRoute allowedRoles={['guru']}>
              <ExamDetailPage />
            </ProtectedRoute>
          }
        />
        <Route
          path="/guru/sessions"
          element={
            <ProtectedRoute allowedRoles={['guru']}>
              <ExamSessionsPage />
            </ProtectedRoute>
          }
        />
        <Route
          path="/guru/sessions/:id/enroll"
          element={
            <ProtectedRoute allowedRoles={['guru']}>
              <ExamSessionEnrollPage />
            </ProtectedRoute>
          }
        />
        <Route
          path="/guru/*"
          element={
            <ProtectedRoute allowedRoles={['guru']}>
              <ComingSoonPage title="Modul Guru (Milestone 2–4)" />
            </ProtectedRoute>
          }
        />

        {/* Student Routes */}
        <Route
          path="/student/dashboard"
          element={
            <ProtectedRoute allowedRoles={['student']}>
              <StudentDashboardPage />
            </ProtectedRoute>
          }
        />
        <Route
          path="/student/exams/:id/confirm"
          element={
            <ProtectedRoute allowedRoles={['student']}>
              <ExamConfirmationPage />
            </ProtectedRoute>
          }
        />
        <Route
          path="/student/exams/:id/work"
          element={
            <ProtectedRoute allowedRoles={['student']}>
              <ExamWorkspacePage />
            </ProtectedRoute>
          }
        />
        <Route
          path="/student/exams/:id/result"
          element={
            <ProtectedRoute allowedRoles={['student']}>
              <ExamResultPage />
            </ProtectedRoute>
          }
        />

        <Route path="*" element={<Navigate to="/" replace />} />
      </Routes>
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
