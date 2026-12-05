import { useState } from 'react';
import { Link, useLocation, useNavigate } from 'react-router-dom';
import {
  Squares2X2Icon,
  BookOpenIcon,
  BuildingOffice2Icon,
  AcademicCapIcon,
  UsersIcon,
  DocumentTextIcon,
  ClipboardDocumentListIcon,
  ClockIcon,
  SignalIcon,
  ChartBarIcon,
  IdentificationIcon,
  Cog6ToothIcon,
  UserCircleIcon,
  ArrowLeftOnRectangleIcon,
  Bars3Icon,
  XMarkIcon,
} from '@heroicons/react/24/outline';
import { useAuthStore } from '../../stores/useAuthStore';

export default function AdminLayout({ title, children }) {
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false);
  const location = useLocation();
  const navigate = useNavigate();
  const { user, publicSetting, logout } = useAuthStore();

  const isAdmin = user?.role === 'admin';
  const prefix = isAdmin ? '/admin' : '/guru';

  const navigation = isAdmin
    ? [
        { name: 'Dashboard', href: '/admin/dashboard', icon: Squares2X2Icon },
        { name: 'Mata Pelajaran', href: '/admin/lessons', icon: BookOpenIcon },
        { name: 'Kelas', href: '/admin/classrooms', icon: BuildingOffice2Icon },
        { name: 'Guru', href: '/admin/users', icon: AcademicCapIcon },
        { name: 'Data Peserta', href: '/admin/students', icon: UsersIcon },
        { name: 'Bank Soal', href: '/admin/questions', icon: DocumentTextIcon },
        { name: 'Paket Ujian', href: '/admin/exams', icon: ClipboardDocumentListIcon },
        { name: 'Sesi Ujian', href: '/admin/sessions', icon: ClockIcon },
        { name: 'Live Monitoring', href: '/admin/monitoring', icon: SignalIcon },
        { name: 'Laporan Hasil', href: '/admin/reports', icon: ChartBarIcon },
        { name: 'Cetak Kartu', href: '/admin/print-cards', icon: IdentificationIcon },
        { name: 'Pengaturan', href: '/admin/settings', icon: Cog6ToothIcon },
      ]
    : [
        { name: 'Dashboard', href: '/guru/dashboard', icon: Squares2X2Icon },
        { name: 'Mata Pelajaran Saya', href: '/guru/lessons', icon: BookOpenIcon },
        { name: 'Bank Soal', href: '/guru/questions', icon: DocumentTextIcon },
        { name: 'Paket Ujian', href: '/guru/exams', icon: ClipboardDocumentListIcon },
        { name: 'Sesi Ujian', href: '/guru/sessions', icon: ClockIcon },
        { name: 'Live Monitoring', href: '/guru/monitoring', icon: SignalIcon },
        { name: 'Laporan Hasil', href: '/guru/reports', icon: ChartBarIcon },
        { name: 'Cetak Kartu', href: '/guru/print-cards', icon: IdentificationIcon },
      ];

  const handleLogout = async () => {
    await logout();
    navigate('/login');
  };

  const logoSrc = publicSetting?.app_logo ? `/storage/settings/${publicSetting.app_logo}` : '/logo_yume.png';

  return (
    <div className="min-h-screen bg-surface-50">
      {mobileMenuOpen && (
        <div
          className="fixed inset-0 z-40 bg-surface-900/80 md:hidden backdrop-blur-xs"
          onClick={() => setMobileMenuOpen(false)}
        />
      )}

      {/* Sidebar */}
      <aside
        className={`fixed inset-y-0 left-0 z-50 flex w-[260px] flex-col bg-surface-900 text-white shadow-xl transition-transform duration-300 md:translate-x-0 ${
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

        <div className="flex shrink-0 flex-col items-center justify-center gap-1.5 border-b border-surface-800 px-6 py-5">
          <img src={logoSrc} alt={publicSetting?.app_name || 'YUME CBT'} className="h-12 w-auto object-contain" />
          <span className="text-[11px] font-semibold text-surface-300 tracking-wide">
            {publicSetting?.app_name || 'YUME CBT'}
          </span>
          <span className="text-[10px] font-medium text-surface-400 uppercase tracking-widest">
            {isAdmin ? 'Admin Panel' : 'Panel Guru'}
          </span>
        </div>

        <nav className="flex-1 space-y-1 px-4 py-5 overflow-y-auto custom-scrollbar">
          {navigation.map((item) => {
            const active = location.pathname === item.href || location.pathname.startsWith(item.href + '/');
            const Icon = item.icon;
            return (
              <Link
                key={item.name}
                to={item.href}
                onClick={() => setMobileMenuOpen(false)}
                className={`group flex items-center justify-between rounded-xl px-4 py-2.5 text-[14px] font-semibold transition-all duration-200 ${
                  active
                    ? 'bg-primary-600/90 text-white shadow-md shadow-primary-600/20'
                    : 'text-surface-400 hover:bg-white/5 hover:text-white'
                }`}
              >
                <span className="flex items-center">
                  <Icon
                    className={`mr-3 h-5 w-5 shrink-0 transition-transform duration-200 group-hover:scale-105 ${
                      active ? 'text-white' : 'text-surface-400 group-hover:text-primary-300'
                    }`}
                  />
                  {item.name}
                </span>
                {item.soon && (
                  <span className="text-[10px] px-1.5 py-0.5 rounded bg-surface-800 text-surface-400 font-medium">
                    Next
                  </span>
                )}
              </Link>
            );
          })}
        </nav>

        <div className="shrink-0 p-4 border-t border-white/5 space-y-1">
          <Link
            to={`${prefix}/profile`}
            onClick={() => setMobileMenuOpen(false)}
            className={`group flex items-center gap-3 rounded-xl px-4 py-2.5 text-[14px] font-semibold transition-all ${
              location.pathname.endsWith('/profile')
                ? 'bg-primary-600/90 text-white'
                : 'text-surface-400 hover:bg-white/5 hover:text-white'
            }`}
          >
            <UserCircleIcon className="w-5 h-5 shrink-0" />
            Profil Saya
          </Link>
          <button
            type="button"
            onClick={handleLogout}
            className="group flex w-full items-center gap-3 rounded-xl px-4 py-2.5 text-[14px] font-semibold text-surface-400 hover:bg-danger-500/10 hover:text-danger-400 transition-all cursor-pointer"
          >
            <ArrowLeftOnRectangleIcon className="w-5 h-5 shrink-0" />
            Logout
          </button>
        </div>
      </aside>

      {/* Main Content */}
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
              Selamat datang, <span className="text-surface-900 font-bold">{user?.name || 'Pengguna'}</span>
            </h2>
          </div>

          <div className="flex items-center gap-3">
            <span className="hidden sm:inline-flex items-center px-2.5 py-1 rounded-full text-xs font-semibold bg-primary-50 text-primary-700 border border-primary-200 uppercase">
              {user?.role}
            </span>
            <Link
              to={`${prefix}/profile`}
              className="flex items-center gap-2 rounded-full p-1.5 text-surface-700 hover:bg-surface-100 transition-colors"
            >
              <UserCircleIcon className="h-7 w-7 text-surface-400" />
              <span className="hidden lg:inline text-sm font-semibold">{user?.name}</span>
            </Link>
          </div>
        </header>

        <main className="py-6 md:py-8 flex-grow">
          <div className="px-4 sm:px-6 lg:px-8 max-w-7xl mx-auto">
            {title && (
              <div className="mb-6">
                <h1 className="text-2xl font-bold text-surface-900">{title}</h1>
              </div>
            )}
            {children}
          </div>
        </main>
      </div>
    </div>
  );
}
