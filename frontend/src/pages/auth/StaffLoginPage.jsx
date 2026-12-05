import { useEffect, useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { EnvelopeIcon, LockClosedIcon, ShieldCheckIcon } from '@heroicons/react/24/outline';
import { toast } from 'sonner';
import { authApi } from '../../api/endpoints';
import { useAuthStore } from '../../stores/useAuthStore';

export default function StaffLoginPage() {
  const navigate = useNavigate();
  const { user, publicSetting, setSession } = useAuthStore();
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [loading, setLoading] = useState(false);
  const [errorMsg, setErrorMsg] = useState('');

  useEffect(() => {
    if (user?.role === 'admin') navigate('/admin/dashboard', { replace: true });
    if (user?.role === 'guru') navigate('/guru/dashboard', { replace: true });
    if (user?.role === 'student') navigate('/student/dashboard', { replace: true });
  }, [user, navigate]);

  const logoSrc = publicSetting?.app_logo ? `/storage/settings/${publicSetting.app_logo}` : '/logo_yume.png';
  const appName = publicSetting?.app_name || 'YUME CBT';

  const handleSubmit = async (e) => {
    e.preventDefault();
    setErrorMsg('');
    setLoading(true);
    try {
      const data = await authApi.staffLogin({ email, password });
      setSession(data.token, data.user);
      toast.success(`Selamat datang, ${data.user.name}`);
      navigate(data.user.role === 'guru' ? '/guru/dashboard' : '/admin/dashboard');
    } catch (err) {
      setErrorMsg(err.response?.data?.message || 'Email atau Password salah.');
      setPassword('');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="min-h-screen bg-surface-50 flex flex-col sm:flex-row font-sans">
      <div className="hidden sm:flex flex-1 bg-surface-900 text-white flex-col justify-center items-center p-12 relative overflow-hidden">
        <div className="absolute top-[-10%] left-[-10%] w-64 h-64 rounded-full bg-primary-500 opacity-15 blur-3xl" />
        <div className="absolute bottom-[-10%] right-[-10%] w-80 h-80 rounded-full bg-accent-500 opacity-15 blur-3xl" />

        <div className="relative z-10 text-center max-w-md">
          <div className="w-32 h-32 mb-4 mx-auto">
            <img src={logoSrc} alt={appName} className="w-full h-full object-contain drop-shadow-xl" />
          </div>
          <div className="inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-white/10 border border-white/15 text-xs font-semibold mb-3">
            <ShieldCheckIcon className="w-4 h-4 text-primary-300" />
            Portal Admin & Guru
          </div>
          <h1 className="text-4xl font-bold mb-3 tracking-tight">{appName}</h1>
          <p className="text-base text-surface-300 leading-relaxed">
            Kelola bank soal, sesi ujian, peserta, live monitoring, dan laporan nilai dengan efisien.
          </p>
        </div>
      </div>

      <div className="flex-1 flex flex-col justify-center py-12 px-4 sm:px-6 lg:px-20 xl:px-24 bg-white">
        <div className="mx-auto w-full max-w-sm">
          <div className="sm:hidden flex flex-col items-center mb-8">
            <img src={logoSrc} alt={appName} className="w-16 h-16 object-contain mb-3" />
            <h2 className="text-2xl font-bold text-surface-900">{appName}</h2>
          </div>

          <h2 className="text-3xl font-bold tracking-tight text-surface-900">Login Backoffice</h2>
          <p className="mt-2 text-surface-500">Masuk menggunakan akun Admin atau Guru.</p>

          <div className="mt-8">
            {errorMsg && (
              <div className="mb-6 bg-danger-50 border-l-4 border-danger-500 p-4 rounded-r-md">
                <p className="text-sm text-danger-700 font-medium">{errorMsg}</p>
              </div>
            )}

            <form className="space-y-5" onSubmit={handleSubmit}>
              <div>
                <label htmlFor="email" className="block text-sm font-medium text-surface-700 mb-1">
                  Email
                </label>
                <div className="relative">
                  <div className="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
                    <EnvelopeIcon className="h-5 w-5 text-surface-400" />
                  </div>
                  <input
                    id="email"
                    type="email"
                    value={email}
                    onChange={(e) => setEmail(e.target.value)}
                    required
                    placeholder="admin@admin.com"
                    className="form-input pl-10 py-2.5"
                  />
                </div>
              </div>

              <div>
                <label htmlFor="password" className="block text-sm font-medium text-surface-700 mb-1">
                  Password
                </label>
                <div className="relative">
                  <div className="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
                    <LockClosedIcon className="h-5 w-5 text-surface-400" />
                  </div>
                  <input
                    id="password"
                    type="password"
                    value={password}
                    onChange={(e) => setPassword(e.target.value)}
                    required
                    placeholder="••••••••"
                    className="form-input pl-10 py-2.5"
                  />
                </div>
              </div>

              <button
                type="submit"
                disabled={loading}
                className="btn btn-primary w-full py-3"
              >
                {loading ? 'Memproses...' : 'Masuk Panel'}
              </button>
            </form>

            <div className="mt-6 text-center text-sm text-surface-500">
              Peserta ujian?{' '}
              <Link to="/" className="font-semibold text-primary-600 hover:underline">
                Login Siswa
              </Link>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
