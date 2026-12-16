import { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';

export default function AuthLayout({
  variant = 'student',
  appName = 'YUME CBT',
  logoSrc = '/logo_yume.png',
  panelTitle,
  panelDescription,
  panelDetails,
  mobileNotice,
  formTitle,
  formSubtitle,
  children,
}) {
  const [resolvedLogo, setResolvedLogo] = useState(logoSrc);
  const isStudent = variant === 'student';

  useEffect(() => {
    setResolvedLogo(logoSrc);
  }, [logoSrc]);

  const handleLogoError = () => {
    if (resolvedLogo !== '/logo_yume.png') {
      setResolvedLogo('/logo_yume.png');
    }
  };

  return (
    <div className="min-h-dvh bg-surface-50 lg:grid lg:grid-cols-12 font-sans overflow-x-hidden">
      {/* Left Institutional Context Panel (Desktop >= 1024px) */}
      <aside
        className={`relative overflow-hidden hidden lg:flex lg:col-span-5 flex-col justify-between p-10 xl:p-14 text-white ${
          isStudent ? 'bg-[var(--color-sidebar)]' : 'bg-surface-900'
        }`}
      >
        <img
          src={isStudent ? '/login-bg-student.webp' : '/login-bg-staff.webp'}
          alt=""
          aria-hidden="true"
          width={960}
          height={1200}
          fetchPriority="high"
          className="pointer-events-none absolute inset-0 h-full w-full object-cover object-center select-none"
        />
        <div
          aria-hidden="true"
          className="pointer-events-none absolute inset-0"
          style={{
            background: isStudent
              ? 'linear-gradient(180deg, rgba(30, 42, 94, 0.86) 0%, rgba(30, 42, 94, 0.78) 46%, rgba(20, 29, 70, 0.92) 100%)'
              : 'linear-gradient(180deg, rgba(15, 23, 42, 0.88) 0%, rgba(15, 23, 42, 0.80) 46%, rgba(15, 23, 42, 0.94) 100%)',
          }}
        />

        <div className="relative z-10">
          <div className="flex items-center gap-3.5">
            <img
              src={resolvedLogo}
              alt={appName}
              width={140}
              height={61}
              fetchPriority="high"
              onError={handleLogoError}
              className="h-12 w-auto max-w-[140px] object-contain"
            />
          </div>
          <div className="mt-8 h-0.5 w-10 bg-primary-400" aria-hidden="true" />
          <p className="mt-5 text-3xl font-bold tracking-[-0.02em] text-white leading-tight">
            {panelTitle || appName}
          </p>
          <p
            className={`mt-3 text-base leading-relaxed max-w-md ${
              isStudent ? 'text-primary-100' : 'text-surface-200'
            }`}
          >
            {panelDescription}
          </p>
        </div>

        {panelDetails && (
          <div className="relative z-10 border-t border-white/20 pt-7 mt-10">
            {panelDetails}
          </div>
        )}
      </aside>

      {/* Right Login Canvas */}
      <main className="flex min-h-dvh lg:min-h-0 lg:col-span-7 flex-col justify-between px-4 py-6 sm:px-8 sm:py-10 lg:px-14 xl:px-20 bg-surface-50 lg:bg-white">
        <div className="w-full max-w-[420px] mx-auto my-auto">
          {/* Compact Mobile & Tablet Header (< 1024px) */}
          <header className="flex items-center gap-3.5 mb-6 lg:hidden">
            <div
              className={`flex h-12 shrink-0 items-center justify-center rounded-xl px-2.5 ${
                isStudent ? 'bg-[var(--color-sidebar)]' : 'bg-surface-900'
              }`}
            >
              <img
                src={resolvedLogo}
                alt={appName}
                width={96}
                height={42}
                fetchPriority="high"
                onError={handleLogoError}
                className="h-8 w-auto max-w-[96px] object-contain"
              />
            </div>
            <div className="min-w-0">
              <p className="text-lg font-bold tracking-[-0.015em] text-surface-900 truncate">
                {appName}
              </p>
              <p className="text-xs font-medium text-surface-600 truncate">
                {isStudent ? 'Portal Peserta Ujian' : 'Portal Admin & Guru'}
              </p>
            </div>
          </header>

          {/* Portal Switcher Navigation */}
          <nav
            aria-label="Pilihan portal login"
            className="grid grid-cols-2 gap-1 rounded-xl border border-surface-200 bg-surface-100 p-1 mb-6"
          >
            <Link
              to="/"
              aria-current={isStudent ? 'page' : undefined}
              className={`flex min-h-[44px] items-center justify-center rounded-lg px-3 text-sm font-semibold transition-colors ${
                isStudent
                  ? 'bg-white text-surface-900 shadow-xs'
                  : 'text-surface-600 hover:text-surface-900'
              }`}
            >
              Peserta Ujian
            </Link>
            <Link
              to="/login"
              aria-current={!isStudent ? 'page' : undefined}
              className={`flex min-h-[44px] items-center justify-center rounded-lg px-3 text-sm font-semibold transition-colors ${
                !isStudent
                  ? 'bg-white text-surface-900 shadow-xs'
                  : 'text-surface-600 hover:text-surface-900'
              }`}
            >
              Admin &amp; Guru
            </Link>
          </nav>

          {/* Main Form Container */}
          <section
            aria-labelledby="auth-form-title"
            className="rounded-xl border border-surface-200 bg-white p-6 sm:p-8 lg:rounded-none lg:border-0 lg:bg-transparent lg:p-0"
          >
            <h1
              id="auth-form-title"
              className="text-2xl sm:text-[1.75rem] font-bold tracking-[-0.02em] text-surface-900 leading-tight"
            >
              {formTitle}
            </h1>
            <p className="mt-2 text-sm text-surface-600 leading-relaxed">{formSubtitle}</p>

            <div className="mt-7">{children}</div>
          </section>

          {mobileNotice && <div className="mt-5 lg:hidden">{mobileNotice}</div>}
        </div>

        <footer className="mt-8 pt-4 text-center text-xs text-surface-500">
          {appName} &middot; Sistem Ujian Berbasis Komputer
        </footer>
      </main>
    </div>
  );
}
