import { useEffect, useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { useAuthStore } from '../../stores/useAuthStore';

export default function StudentLayout({ children }) {
  const navigate = useNavigate();
  const { user, publicSetting, logout } = useAuthStore();
  const [loggingOut, setLoggingOut] = useState(false);

  const logoSrc = publicSetting?.app_logo ? `/storage/settings/${publicSetting.app_logo}` : '/logo_yume.png';
  const appName = publicSetting?.app_name || 'YUME CBT';
  const [resolvedLogo, setResolvedLogo] = useState(logoSrc);

  useEffect(() => {
    setResolvedLogo(logoSrc);
  }, [logoSrc]);

  const handleLogoError = () => {
    if (resolvedLogo !== '/logo_yume.png') {
      setResolvedLogo('/logo_yume.png');
    }
  };

  const handleLogout = async () => {
    setLoggingOut(true);
    try {
      await logout();
      navigate('/');
    } finally {
      setLoggingOut(false);
    }
  };

  return (
    <div className="min-h-dvh bg-surface-50 flex flex-col font-sans overflow-x-hidden">
      <header className="sticky top-0 z-20 bg-[var(--color-sidebar)] text-white">
        <div className="mx-auto flex min-h-[64px] max-w-5xl items-center justify-between gap-3 px-4 py-2 sm:px-6 lg:px-8">
          <Link
            to="/student/dashboard"
            className="flex min-w-0 items-center gap-3 rounded-lg py-1 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-white"
          >
            <img
              src={resolvedLogo}
              alt=""
              aria-hidden="true"
              width={40}
              height={40}
              onError={handleLogoError}
              className="h-9 w-auto max-w-[84px] shrink-0 rounded-md object-contain"
            />
            <span className="truncate text-sm font-semibold tracking-[-0.01em] text-white sm:text-[15px]">
              {appName}
            </span>
          </Link>

          <div className="flex shrink-0 items-center gap-3 sm:gap-4">
            <div className="text-right leading-tight">
              <p className="max-w-[132px] truncate text-xs font-semibold text-white sm:max-w-[240px] sm:text-sm">
                {user?.name || 'Peserta'}
              </p>
              <p className="mt-0.5 text-[11px] font-medium text-primary-100 tabular-nums sm:text-xs">
                NISN {user?.nisn || '-'}
              </p>
            </div>

            <button
              type="button"
              onClick={handleLogout}
              disabled={loggingOut}
              className="inline-flex min-h-[44px] items-center justify-center rounded-lg border border-white/30 px-3.5 text-xs font-semibold text-white transition-colors hover:bg-white/10 active:bg-white/15 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-white disabled:opacity-60 sm:px-4 sm:text-sm"
            >
              {loggingOut ? 'Keluar...' : 'Keluar'}
            </button>
          </div>
        </div>
      </header>

      <main className="flex-1 py-6 sm:py-8">
        <div className="mx-auto max-w-5xl px-4 sm:px-6 lg:px-8">{children}</div>
      </main>
    </div>
  );
}
