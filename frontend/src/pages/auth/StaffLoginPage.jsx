import { useEffect, useRef, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { CheckIcon, EnvelopeIcon } from '@heroicons/react/24/outline';
import { toast } from 'sonner';
import { authApi } from '../../api/endpoints';
import { useAuthStore } from '../../stores/useAuthStore';
import AuthLayout from '../../components/auth/AuthLayout';
import AuthAlert from '../../components/auth/AuthAlert';
import PasswordField from '../../components/auth/PasswordField';

const STAFF_CAPABILITIES = [
  'Pengelolaan bank soal dan paket ujian',
  'Pengaturan sesi ujian serta daftar peserta',
  'Pemantauan status peserta secara langsung',
  'Rekap dan analisis hasil evaluasi',
];

export default function StaffLoginPage() {
  const navigate = useNavigate();
  const { user, publicSetting, setSession } = useAuthStore();
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [loading, setLoading] = useState(false);
  const [errorMsg, setErrorMsg] = useState('');
  const [fieldErrors, setFieldErrors] = useState({ email: '', password: '' });

  const emailInputRef = useRef(null);
  const passwordInputRef = useRef(null);

  const logoSrc = publicSetting?.app_logo ? `/storage/settings/${publicSetting.app_logo}` : '/logo_yume.png';
  const appName = publicSetting?.app_name || 'YUME CBT';

  useEffect(() => {
    document.title = `Login Backoffice - ${appName}`;
  }, [appName]);

  useEffect(() => {
    if (user?.role === 'superadmin') navigate('/superadmin/dashboard', { replace: true });
    if (user?.role === 'admin') navigate('/admin/dashboard', { replace: true });
    if (user?.role === 'guru') navigate('/guru/dashboard', { replace: true });
    if (user?.role === 'student') navigate('/student/dashboard', { replace: true });
  }, [user, navigate]);

  const handleSubmit = async (e) => {
    e.preventDefault();
    const trimmedEmail = email.trim();
    const emailPattern = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

    let emailError = '';
    if (!trimmedEmail) {
      emailError = 'Email wajib diisi.';
    } else if (!emailPattern.test(trimmedEmail)) {
      emailError = 'Format email tidak valid.';
    }

    const passwordError = password ? '' : 'Password wajib diisi.';

    if (emailError || passwordError) {
      setFieldErrors({ email: emailError, password: passwordError });
      setErrorMsg('');
      if (emailError) {
        emailInputRef.current?.focus();
      } else {
        passwordInputRef.current?.focus();
      }
      return;
    }

    setFieldErrors({ email: '', password: '' });
    setErrorMsg('');
    setLoading(true);

    try {
      const data = await authApi.staffLogin({ email: trimmedEmail, password });
      setSession(data.token, data.user, {
        school_setting: data.school_setting,
        license: data.license ?? null,
      });
      toast.success(`Selamat datang, ${data.user.name}`);
      if (data.user.role === 'superadmin') {
        navigate('/superadmin/dashboard');
      } else if (data.user.role === 'guru') {
        navigate('/guru/dashboard');
      } else {
        navigate('/admin/dashboard');
      }
    } catch (err) {
      setErrorMsg(err.response?.data?.message || 'Email atau Password salah.');
      setPassword('');
      setTimeout(() => passwordInputRef.current?.focus(), 0);
    } finally {
      setLoading(false);
    }
  };

  const panelDetails = (
    <div>
      <h2 className="text-sm font-semibold text-white">Ruang Kerja Panel Admin &amp; Guru</h2>
      <ul className="mt-3.5 space-y-2.5 text-sm text-surface-200">
        {STAFF_CAPABILITIES.map((item) => (
          <li key={item} className="flex items-start gap-2.5">
            <CheckIcon aria-hidden="true" className="mt-0.5 h-4 w-4 shrink-0 text-primary-300" />
            <span className="leading-relaxed">{item}</span>
          </li>
        ))}
      </ul>
    </div>
  );

  return (
    <AuthLayout
      variant="staff"
      appName={appName}
      logoSrc={logoSrc}
      panelTitle="Portal Admin & Guru"
      panelDescription={`Pusat pengelolaan ujian ${appName} untuk administrator sekolah dan guru pengampu.`}
      panelDetails={panelDetails}
      formTitle="Login Backoffice"
      formSubtitle="Masuk menggunakan akun Email Admin atau Guru yang terdaftar."
    >
      <AuthAlert message={errorMsg} variant="error" />

      <form className="space-y-5" onSubmit={handleSubmit} noValidate>
        <div>
          <label htmlFor="email" className="block text-sm font-medium text-surface-800 mb-1.5">
            Email
          </label>
          <div className="relative">
            <div className="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3.5">
              <EnvelopeIcon aria-hidden="true" className="h-5 w-5 text-surface-500" />
            </div>
            <input
              ref={emailInputRef}
              id="email"
              name="email"
              type="email"
              inputMode="email"
              value={email}
              onChange={(e) => {
                setEmail(e.target.value);
                if (fieldErrors.email) setFieldErrors((prev) => ({ ...prev, email: '' }));
              }}
              disabled={loading}
              required
              autoComplete="email"
              autoCapitalize="none"
              spellCheck={false}
              placeholder="nama@sekolah.sch.id"
              aria-invalid={Boolean(fieldErrors.email) || undefined}
              aria-describedby={fieldErrors.email ? 'email-error' : undefined}
              className={`auth-input pl-11 ${fieldErrors.email ? 'auth-input--error' : ''}`}
            />
          </div>
          {fieldErrors.email && (
            <p id="email-error" className="mt-1.5 text-xs font-medium text-danger-700">
              {fieldErrors.email}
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
          hasError={Boolean(errorMsg)}
          errorText={fieldErrors.password}
          placeholder="Masukkan password"
        />

        <button
          type="submit"
          disabled={loading}
          aria-busy={loading}
          className="btn btn-primary mt-2 min-h-[48px] w-full text-sm font-semibold"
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
          <span>{loading ? 'Memverifikasi...' : 'Masuk ke Panel'}</span>
        </button>
      </form>
    </AuthLayout>
  );
}
