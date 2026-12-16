import { useEffect, useRef, useState } from 'react';
import { Link, useLocation, useNavigate } from 'react-router-dom';
import { useQueryClient } from '@tanstack/react-query';
import { toast } from 'sonner';
import { authApi } from '../../api/endpoints';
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
  CpuChipIcon,
  ChartBarIcon,
  IdentificationIcon,
  BuildingLibraryIcon,
  ShieldCheckIcon,
  Cog6ToothIcon,
  UserCircleIcon,
  ArrowLeftOnRectangleIcon,
  Bars3Icon,
  ChevronDownIcon,
  XMarkIcon,
} from '@heroicons/react/24/outline';
import { useAuthStore } from '../../stores/useAuthStore';

export default function AdminLayout({ title, children }) {
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false);
  const [userMenuOpen, setUserMenuOpen] = useState(false);
  const [stoppingImpersonation, setStoppingImpersonation] = useState(false);
  const userMenuRef = useRef(null);
  const location = useLocation();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const { user, publicSetting, setSession, logout } = useAuthStore();
  const appName = publicSetting?.app_name || 'YUME CBT';

  useEffect(() => {
    document.title = title ? `${title} - ${appName}` : appName;
  }, [title, appName]);

  useEffect(() => {
    if (!userMenuOpen) return;
    const handleClickOutside = (e) => {
      if (userMenuRef.current && !userMenuRef.current.contains(e.target)) {
        setUserMenuOpen(false);
      }
    };
    const handleKeyDown = (e) => {
      if (e.key === 'Escape') setUserMenuOpen(false);
    };
    document.addEventListener('mousedown', handleClickOutside);
    document.addEventListener('keydown', handleKeyDown);
    return () => {
      document.removeEventListener('mousedown', handleClickOutside);
      document.removeEventListener('keydown', handleKeyDown);
    };
  }, [userMenuOpen]);

  const isSuperAdmin = user?.role === 'superadmin';
  const isAdmin = user?.role === 'admin';
  const prefix = isSuperAdmin ? '/superadmin' : isAdmin ? '/admin' : '/guru';

  const navigationGroups = isSuperAdmin
    ? [
        {
          label: null,
          items: [{ name: 'Dashboard', href: '/superadmin/dashboard', icon: Squares2X2Icon }],
        },
        {
          label: 'Manajemen Sekolah',
          items: [
            { name: 'Data Sekolah', href: '/superadmin/schools', icon: BuildingLibraryIcon },
            { name: 'Admin Sekolah', href: '/superadmin/school-admins', icon: ShieldCheckIcon },
          ],
        },
        {
          label: 'Pemantauan',
          items: [
            { name: 'Ujian Berlangsung', href: '/superadmin/live-exams', icon: SignalIcon },
            { name: 'Server Monitor', href: '/superadmin/server-monitor', icon: CpuChipIcon },
          ],
        },
      ]
    : isAdmin
    ? [
        {
          label: null,
          items: [{ name: 'Dashboard', href: '/admin/dashboard', icon: Squares2X2Icon }],
        },
        {
          label: 'Master Data',
          items: [
            { name: 'Mata Pelajaran', href: '/admin/lessons', icon: BookOpenIcon },
            { name: 'Kelas', href: '/admin/classrooms', icon: BuildingOffice2Icon },
            { name: 'Guru', href: '/admin/users', icon: AcademicCapIcon },
            { name: 'Data Peserta', href: '/admin/students', icon: UsersIcon },
          ],
        },
        {
          label: 'Pelaksanaan Ujian',
          items: [
            { name: 'Bank Soal', href: '/admin/questions', icon: DocumentTextIcon },
            { name: 'Paket Ujian', href: '/admin/exams', icon: ClipboardDocumentListIcon },
            { name: 'Sesi Ujian', href: '/admin/sessions', icon: ClockIcon },
            { name: 'Live Monitoring', href: '/admin/monitoring', icon: SignalIcon },
          ],
        },
        {
          label: 'Laporan & Sistem',
          items: [
            { name: 'Laporan Hasil', href: '/admin/reports', icon: ChartBarIcon },
            { name: 'Cetak Kartu', href: '/admin/print-cards', icon: IdentificationIcon },
            { name: 'Pengaturan', href: '/admin/settings', icon: Cog6ToothIcon },
          ],
        },
      ]
    : [
        {
          label: null,
          items: [
            { name: 'Dashboard', href: '/guru/dashboard', icon: Squares2X2Icon },
            { name: 'Mata Pelajaran Saya', href: '/guru/lessons', icon: BookOpenIcon },
          ],
        },
        {
          label: 'Pelaksanaan Ujian',
          items: [
            { name: 'Bank Soal', href: '/guru/questions', icon: DocumentTextIcon },
            { name: 'Paket Ujian', href: '/guru/exams', icon: ClipboardDocumentListIcon },
            { name: 'Sesi Ujian', href: '/guru/sessions', icon: ClockIcon },
            { name: 'Live Monitoring', href: '/guru/monitoring', icon: SignalIcon },
          ],
        },
        {
          label: 'Laporan & Kartu',
          items: [
            { name: 'Laporan Hasil', href: '/guru/reports', icon: ChartBarIcon },
            { name: 'Cetak Kartu', href: '/guru/print-cards', icon: IdentificationIcon },
          ],
        },
      ];

  const handleLogout = async () => {
    await logout();
    navigate('/login');
  };

  const handleStopImpersonation = async () => {
    if (stoppingImpersonation) return;
    setStoppingImpersonation(true);
    try {
      const data = await authApi.stopImpersonation();
      queryClient.clear();
      setSession(data.token, data.user, data);
      toast.success('Mode impersonasi dihentikan.');
      navigate('/superadmin/school-admins');
    } catch (err) {
      toast.error(err.response?.data?.message || 'Gagal menghentikan mode impersonasi.');
    } finally {
      setStoppingImpersonation(false);
    }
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
            aria-label="Tutup menu navigasi"
            onClick={() => setMobileMenuOpen(false)}
            className="absolute top-3 -right-11 p-1.5 text-white bg-surface-800 rounded-md shadow md:hidden"
          >
            <XMarkIcon className="w-6 h-6" />
          </button>
        )}

        <div className="flex h-16 shrink-0 items-center gap-3 border-b border-surface-800 px-5">
          <img
            src={logoSrc}
            alt={publicSetting?.app_name || 'YUME CBT'}
            className="h-8 w-8 shrink-0 object-contain"
          />
          <div className="min-w-0">
            <div className="truncate text-sm font-bold text-white leading-tight">
              {publicSetting?.app_name || 'YUME CBT'}
            </div>
            <div className="truncate text-[10px] font-medium text-surface-400 uppercase tracking-wider leading-tight mt-0.5">
              {isSuperAdmin
                ? 'Back-Office Panel'
                : user?.school?.name || (isAdmin ? 'Admin Panel' : 'Panel Guru')}
            </div>
          </div>
        </div>

        <nav className="flex-1 px-3 py-3 overflow-y-auto custom-scrollbar space-y-2.5">
          {navigationGroups.map((group, gIdx) => (
            <div
              key={group.label || `group-${gIdx}`}
              className={gIdx > 0 ? 'pt-2.5 border-t border-white/10 space-y-0.5' : 'space-y-0.5'}
            >
              {group.label && (
                <div className="px-3.5 pb-1 text-[10px] font-semibold uppercase tracking-wider text-surface-500">
                  {group.label}
                </div>
              )}
              {group.items.map((item) => {
                const active =
                  location.pathname === item.href || location.pathname.startsWith(item.href + '/');
                const Icon = item.icon;
                return (
                  <Link
                    key={item.name}
                    to={item.href}
                    onClick={() => setMobileMenuOpen(false)}
                    className={`group flex items-center justify-between rounded-xl px-3.5 py-2 text-[13.5px] font-semibold transition-all duration-200 ${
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
                  </Link>
                );
              })}
            </div>
          ))}
        </nav>
      </aside>

      {/* Main Content */}
      <div className="md:pl-[260px] flex flex-col min-h-screen">
        <header className="sticky top-0 z-20 flex h-16 shrink-0 items-center justify-between border-b border-surface-200/70 bg-white/90 backdrop-blur-xl px-4 sm:px-6 lg:px-8">
          <div className="flex items-center gap-3">
            <button
              type="button"
              aria-label="Buka menu navigasi"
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
            {user?.impersonating && (
              <button
                type="button"
                onClick={handleStopImpersonation}
                disabled={stoppingImpersonation}
                title={`Kembali ke akun ${user.impersonator_name || 'Superadmin'}`}
                className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-semibold bg-warning-50 text-warning-800 border border-warning-300 hover:bg-warning-100 transition-colors"
              >
                <ArrowLeftOnRectangleIcon className="w-4 h-4 text-warning-700" aria-hidden="true" />
                <span>{stoppingImpersonation ? 'Menghentikan...' : 'Stop Impersonation'}</span>
              </button>
            )}

            <span className="hidden sm:inline-flex items-center px-2.5 py-1 rounded-full text-xs font-semibold bg-primary-50 text-primary-700 border border-primary-200 uppercase">
              {user?.role}
            </span>

            <div className="relative" ref={userMenuRef}>
              <button
                type="button"
                onClick={() => setUserMenuOpen((prev) => !prev)}
                aria-expanded={userMenuOpen}
                aria-haspopup="menu"
                className="flex items-center gap-2 rounded-full pl-1.5 pr-2.5 py-1 text-surface-700 hover:bg-surface-100 border border-transparent hover:border-surface-200 transition-colors cursor-pointer"
              >
                <UserCircleIcon className="h-7 w-7 text-surface-400" />
                <span className="hidden lg:inline text-sm font-semibold text-surface-800">
                  {user?.name}
                </span>
                <ChevronDownIcon
                  className={`w-4 h-4 text-surface-400 transition-transform duration-150 ${
                    userMenuOpen ? 'rotate-180' : ''
                  }`}
                />
              </button>

              {userMenuOpen && (
                <div
                  role="menu"
                  className="absolute right-0 mt-2 w-56 rounded-2xl bg-white shadow-lg border border-surface-200 py-1.5 z-50"
                >
                  <div className="px-4 py-2.5 border-b border-surface-100">
                    <p className="text-sm font-bold text-surface-900 truncate">
                      {user?.name || 'Pengguna'}
                    </p>
                    <p className="text-xs text-surface-500 truncate">
                      {user?.email ||
                        (isSuperAdmin ? 'Back-Office Admin' : isAdmin ? 'Administrator' : 'Guru')}
                    </p>
                  </div>

                  <div className="py-1">
                    <Link
                      to={`${prefix}/profile`}
                      role="menuitem"
                      onClick={() => setUserMenuOpen(false)}
                      className={`flex items-center gap-2.5 px-4 py-2 text-sm font-medium transition-colors ${
                        location.pathname.endsWith('/profile')
                          ? 'bg-primary-50 text-primary-700'
                          : 'text-surface-700 hover:bg-surface-50'
                      }`}
                    >
                      <UserCircleIcon className="w-4 h-4 text-surface-400" />
                      Profil Saya
                    </Link>

                    <button
                      type="button"
                      role="menuitem"
                      onClick={() => {
                        setUserMenuOpen(false);
                        handleLogout();
                      }}
                      className="flex w-full items-center gap-2.5 px-4 py-2 text-sm font-medium text-danger-600 hover:bg-danger-50 transition-colors cursor-pointer"
                    >
                      <ArrowLeftOnRectangleIcon className="w-4 h-4" />
                      Logout
                    </button>
                  </div>
                </div>
              )}
            </div>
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
