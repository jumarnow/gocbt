import { useState } from 'react';
import { Link, useLocation, useNavigate } from 'react-router-dom';
import {
  HomeIcon,
  ArrowLeftOnRectangleIcon,
  Bars3Icon,
  XMarkIcon,
  UserCircleIcon,
} from '@heroicons/react/24/outline';
import { useAuthStore } from '../../stores/useAuthStore';

export default function StudentLayout({ children }) {
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false);
  const location = useLocation();
  const navigate = useNavigate();
  const { user, publicSetting, logout } = useAuthStore();

  const logoSrc = publicSetting?.app_logo ? `/storage/settings/${publicSetting.app_logo}` : '/logo_yume.png';

  const handleLogout = async () => {
    await logout();
    navigate('/');
  };

  return (
    <div className="min-h-screen bg-surface-50">
      {mobileMenuOpen && (
        <div
          className="fixed inset-0 z-40 bg-surface-900/80 md:hidden backdrop-blur-xs"
          onClick={() => setMobileMenuOpen(false)}
        />
      )}

      <aside
        className={`fixed inset-y-0 left-0 z-50 flex w-[260px] flex-col bg-[var(--color-sidebar)] text-white shadow-xl transition-transform duration-300 md:translate-x-0 ${
          mobileMenuOpen ? 'translate-x-0' : '-translate-x-full'
        }`}
      >
        {mobileMenuOpen && (
          <button
            type="button"
            onClick={() => setMobileMenuOpen(false)}
            className="absolute top-3 -right-11 p-1.5 text-white bg-surface-800 rounded-md shadow md:hidden"
          >
            <XMarkIcon className="w-6 h-6" />
          </button>
        )}

        <div className="flex flex-col items-center justify-center shrink-0 border-b border-white/10 px-4 py-5">
          <img
            src={logoSrc}
            alt={publicSetting?.app_name || 'YUME CBT'}
            className="h-14 w-auto object-contain"
          />
          <span className="mt-1.5 text-xs font-semibold text-white/80 tracking-wide">
            {publicSetting?.app_name || 'YUME CBT'}
          </span>
        </div>

        <nav className="flex-1 overflow-y-auto py-6 px-4 space-y-1">
          <Link
            to="/student/dashboard"
            onClick={() => setMobileMenuOpen(false)}
            className={`sidebar-link ${
              location.pathname === '/student/dashboard' ? 'sidebar-link--active' : ''
            }`}
          >
            <HomeIcon className="w-5 h-5 shrink-0" />
            Beranda Ujian
          </Link>
        </nav>

        <div className="shrink-0 p-4 border-t border-white/10">
          <button
            type="button"
            onClick={handleLogout}
            className="sidebar-link w-full text-left hover:text-danger-300 cursor-pointer"
          >
            <ArrowLeftOnRectangleIcon className="w-5 h-5 shrink-0" />
            Logout
          </button>
        </div>
      </aside>

      <div className="md:pl-[260px] flex flex-col min-h-screen">
        <header className="sticky top-0 z-10 flex h-16 shrink-0 items-center justify-between border-b border-surface-200/70 bg-white/90 backdrop-blur-xl px-4 sm:px-6 lg:px-8">
          <div className="flex items-center gap-3">
            <button
              type="button"
              onClick={() => setMobileMenuOpen(true)}
              className="-m-2 p-2 text-surface-500 hover:text-surface-800 md:hidden"
            >
              <Bars3Icon className="h-6 w-6" />
            </button>
            <h2 className="text-sm font-medium text-surface-500">
              Selamat datang, <span className="text-surface-900 font-bold">{user?.name || 'Peserta'}</span>
            </h2>
          </div>

          <div className="flex items-center gap-2 text-sm text-surface-600">
            <UserCircleIcon className="h-7 w-7 text-surface-400" />
            <span className="hidden sm:inline font-semibold text-surface-800">
              NISN: {user?.nisn || '-'}
            </span>
          </div>
        </header>

        <main className="py-6 md:py-8 flex-grow">
          <div className="px-4 sm:px-6 lg:px-8 max-w-7xl mx-auto">{children}</div>
        </main>
      </div>
    </div>
  );
}
