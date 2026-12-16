import { Navigate } from 'react-router-dom';
import { useAuthStore } from '../../stores/useAuthStore';

export default function ProtectedRoute({ allowedRoles, children }) {
  const { user, initialized } = useAuthStore();

  if (!initialized) {
    return (
      <div className="min-h-screen flex items-center justify-center bg-surface-50 text-surface-500 text-sm">
        Memuat sesi...
      </div>
    );
  }

  if (!user) {
    const targetLogin = allowedRoles.includes('student') ? '/' : '/login';
    return <Navigate to={targetLogin} replace />;
  }

  if (!allowedRoles.includes(user.role)) {
    if (user.role === 'superadmin') return <Navigate to="/superadmin/dashboard" replace />;
    if (user.role === 'admin') return <Navigate to="/admin/dashboard" replace />;
    if (user.role === 'guru') return <Navigate to="/guru/dashboard" replace />;
    return <Navigate to="/student/dashboard" replace />;
  }

  return children;
}
