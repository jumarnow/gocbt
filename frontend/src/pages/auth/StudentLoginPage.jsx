import { useEffect, useRef, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { ChevronDownIcon, UserIcon } from '@heroicons/react/24/outline';
import { toast } from 'sonner';
import { authApi } from '../../api/endpoints';
import { useAuthStore } from '../../stores/useAuthStore';
import AuthLayout from '../../components/auth/AuthLayout';
import AuthAlert from '../../components/auth/AuthAlert';
import PasswordField from '../../components/auth/PasswordField';

const EXAM_TIPS = [
  'Pastikan koneksi internet stabil sebelum memulai ujian.',
  'Gunakan browser Google Chrome atau Microsoft Edge versi terbaru.',
  'Satu akun hanya aktif pada satu perangkat dalam satu waktu.',
];

export default function StudentLoginPage() {
  const navigate = useNavigate();
  const { user, publicSetting, setSession } = useAuthStore();
  const [nisn, setNisn] = useState('');
  const [password, setPassword] = useState('');
  const [loading, setLoading] = useState(false);
  const [alertState, setAlertState] = useState({ message: '', variant: 'error' });
  const [fieldErrors, setFieldErrors] = useState({ nisn: '', password: '' });
  const [noticeOpen, setNoticeOpen] = useState(false);

  const nisnInputRef = useRef(null);
  const passwordInputRef = useRef(null);

  const logoSrc = publicSetting?.app_logo ? `/storage/settings/${publicSetting.app_logo}` : '/logo_yume.png';
  const appName = publicSetting?.app_name || 'YUME CBT';

  useEffect(() => {
    document.title = `Masuk Peserta - ${appName}`;
  }, [appName]);

  useEffect(() => {
    const kicked = localStorage.getItem('cbt_session_kicked');
    if (kicked) {
      setAlertState({ message: kicked, variant: 'warning' });
      localStorage.removeItem('cbt_session_kicked');
    }
  }, []);

  useEffect(() => {
    if (user?.role === 'student') navigate('/student/dashboard', { replace: true });
    if (user?.role === 'superadmin') navigate('/superadmin/dashboard', { replace: true });
    if (user?.role === 'admin') navigate('/admin/dashboard', { replace: true });
    if (user?.role === 'guru') navigate('/guru/dashboard', { replace: true });
  }, [user, navigate]);

  const handleSubmit = async (e) => {
    e.preventDefault();
    const trimmedNisn = nisn.trim();
    const nextErrors = {
      nisn: trimmedNisn ? '' : 'NISN atau Nomor Peserta wajib diisi.',
      password: password ? '' : 'Password wajib diisi.',
    };

    if (nextErrors.nisn || nextErrors.password) {
      setFieldErrors(nextErrors);
      setAlertState({ message: '', variant: 'error' });
      if (nextErrors.nisn) {
        nisnInputRef.current?.focus();
      } else {
        passwordInputRef.current?.focus();
      }
      return;
    }

    setFieldErrors({ nisn: '', password: '' });
    setAlertState({ message: '', variant: 'error' });
    setLoading(true);

    try {
      const data = await authApi.studentLogin({ nisn: trimmedNisn, password });
      setSession(data.token, data.user, { school_setting: data.school_setting });
      toast.success(`Selamat datang, ${data.user.name}`);
      navigate('/student/dashboard');
    } catch (err) {
      setAlertState({
        message: err.response?.data?.message || 'NISN atau Password salah.',
        variant: 'error',
      });
      setPassword('');
      setTimeout(() => passwordInputRef.current?.focus(), 0);
    } finally {
      setLoading(false);
    }
  };

  const panelDetails = (
    <div>
      <h2 className="text-sm font-semibold text-white">Sebelum Memulai Ujian</h2>
      <ol className="mt-3.5 space-y-3 text-sm text-primary-100">
        {EXAM_TIPS.map((tip, index) => (
          <li key={tip} className="flex items-start gap-3">
            <span className="mt-0.5 flex h-5 w-5 shrink-0 items-center justify-center rounded-full border border-white/25 text-xs font-semibold text-white">
              {index + 1}
            </span>
            <span className="leading-relaxed">{tip}</span>
          </li>
        ))}
      </ol>
    </div>
  );

  const mobileNotice = (
    <div className="rounded-xl border border-surface-200 bg-white">
      <button
        type="button"
        aria-expanded={noticeOpen}
        aria-controls="student-exam-guide"
        onClick={() => setNoticeOpen((prev) => !prev)}
        className="flex w-full min-h-[44px] items-center justify-between gap-3 px-4 py-3 text-left text-sm font-medium text-surface-700 select-none cursor-pointer"
      >
        <span>Panduan sebelum memulai ujian</span>
        <ChevronDownIcon
          aria-hidden="true"
          className={`h-4 w-4 shrink-0 text-surface-500 transition-transform duration-150 ${
            noticeOpen ? 'rotate-180' : ''
          }`}
        />
      </button>
      {noticeOpen && (
        <div id="student-exam-guide" className="border-t border-surface-200 px-4 py-3">
          <ol className="space-y-2 text-xs text-surface-600 leading-relaxed list-decimal list-inside">
            {EXAM_TIPS.map((tip) => (
              <li key={tip}>{tip}</li>
            ))}
          </ol>
        </div>
      )}
    </div>
  );

  return (
    <AuthLayout
      variant="student"
      appName={appName}
      logoSrc={logoSrc}
      panelTitle={appName}
      panelDescription="Platform Computer Based Test untuk pelaksanaan ujian yang tertib, aman, dan ringan di berbagai perangkat."
      panelDetails={panelDetails}
      mobileNotice={mobileNotice}
      formTitle="Masuk Peserta Ujian"
      formSubtitle="Masukkan NISN atau Nomor Peserta dan password dari panitia ujian."
    >
      <AuthAlert message={alertState.message} variant={alertState.variant} />

      <form className="space-y-5" onSubmit={handleSubmit} noValidate>
        <div>
          <label htmlFor="nisn" className="block text-sm font-medium text-surface-800 mb-1.5">
            NISN / Nomor Peserta
          </label>
          <div className="relative">
            <div className="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3.5">
              <UserIcon aria-hidden="true" className="h-5 w-5 text-surface-500" />
            </div>
            <input
              ref={nisnInputRef}
              id="nisn"
              name="nisn"
              type="text"
              value={nisn}
              onChange={(e) => {
                setNisn(e.target.value);
                if (fieldErrors.nisn) setFieldErrors((prev) => ({ ...prev, nisn: '' }));
              }}
              disabled={loading}
              required
              autoComplete="username"
              autoCapitalize="none"
              spellCheck={false}
              placeholder="Contoh: 2024001"
              aria-invalid={Boolean(fieldErrors.nisn) || undefined}
              aria-describedby={fieldErrors.nisn ? 'nisn-error' : undefined}
              className={`auth-input pl-11 ${fieldErrors.nisn ? 'auth-input--error' : ''}`}
            />
          </div>
          {fieldErrors.nisn && (
            <p id="nisn-error" className="mt-1.5 text-xs font-medium text-danger-700">
              {fieldErrors.nisn}
            </p>
          )}
        </div>

        <PasswordField
          id="password"
          label="Password"
          value={password}
          onChange={(e) => {
            setPassword(e.target.value);
            if (fieldErrors.password) setFieldErrors((prev) => ({ ...prev, password: '' }));
          }}
          disabled={loading}
          inputRef={passwordInputRef}
          hasError={Boolean(alertState.message && alertState.variant === 'error')}
          errorText={fieldErrors.password}
          placeholder="Masukkan password"
        />

        <button
          type="submit"
          disabled={loading}
          aria-busy={loading}
          className="mt-2 flex min-h-[48px] w-full items-center justify-center gap-2 rounded-lg bg-[var(--color-sidebar)] px-4 py-3 text-sm font-semibold text-white transition-colors hover:bg-[var(--color-sidebar-hover)] disabled:opacity-60"
        >
          {loading && (
            <svg
              aria-hidden="true"
              className="h-4 w-4 animate-spin text-white"
              viewBox="0 0 24 24"
              fill="none"
            >
              <circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="3" />
              <path className="opacity-90" fill="currentColor" d="M4 12a8 8 0 018-8v3a5 5 0 00-5 5H4z" />
            </svg>
          )}
          <span>{loading ? 'Memverifikasi...' : 'Masuk ke Ruang Ujian'}</span>
        </button>
      </form>
    </AuthLayout>
  );
}
