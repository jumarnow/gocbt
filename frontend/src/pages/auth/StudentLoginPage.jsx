import { useEffect, useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { UserIcon, LockClosedIcon } from '@heroicons/react/24/outline';
import { toast } from 'sonner';
import { authApi } from '../../api/endpoints';
import { useAuthStore } from '../../stores/useAuthStore';

export default function StudentLoginPage() {
  const navigate = useNavigate();
  const { user, publicSetting, setSession } = useAuthStore();
  const [nisn, setNisn] = useState('');
  const [password, setPassword] = useState('');
  const [loading, setLoading] = useState(false);
  const [errorMsg, setErrorMsg] = useState('');

  useEffect(() => {
    const kicked = localStorage.getItem('cbt_session_kicked');
    if (kicked) {
      setErrorMsg(kicked);
      localStorage.removeItem('cbt_session_kicked');
    }
  }, []);

  useEffect(() => {
    if (user?.role === 'student') navigate('/student/dashboard', { replace: true });
    if (user?.role === 'admin') navigate('/admin/dashboard', { replace: true });
    if (user?.role === 'guru') navigate('/guru/dashboard', { replace: true });
  }, [user, navigate]);

  const logoSrc = publicSetting?.app_logo ? `/storage/settings/${publicSetting.app_logo}` : '/logo_yume.png';
  const appName = publicSetting?.app_name || 'YUME CBT';

  const handleSubmit = async (e) => {
    e.preventDefault();
    setErrorMsg('');
    setLoading(true);
    try {
      const data = await authApi.studentLogin({ nisn, password });
      setSession(data.token, data.user);
      toast.success(`Selamat datang, ${data.user.name}`);
      navigate('/student/dashboard');
    } catch (err) {
      setErrorMsg(err.response?.data?.message || 'NISN atau Password salah.');
      setPassword('');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="min-h-screen bg-surface-50 flex flex-col sm:flex-row font-sans">
      {/* Left Branding */}
      <div className="hidden sm:flex flex-1 bg-[var(--color-sidebar)] text-white flex-col justify-center items-center p-12 relative overflow-hidden">
        <div className="absolute top-[-10%] left-[-10%] w-64 h-64 rounded-full bg-white opacity-10 blur-3xl" />
        <div className="absolute bottom-[-10%] right-[-10%] w-80 h-80 rounded-full bg-white opacity-10 blur-3xl" />

        <div className="relative z-10 text-center max-w-md">
          <div className="w-36 h-36 mb-4 mx-auto">
            <img src={logoSrc} alt={appName} className="w-full h-full object-contain drop-shadow-xl" />
          </div>
          <h1 className="text-4xl font-bold mb-2 tracking-tight">{appName}</h1>
          <p className="text-lg text-white/80 mb-8 leading-relaxed">
            Platform Computer Based Test yang dirancang untuk pengalaman ujian yang lancar, aman, dan hemat resource.
          </p>

          <div className="bg-white/10 backdrop-blur-md p-6 rounded-xl border border-white/20 text-left">
            <h3 className="font-semibold text-white mb-2">Tips Ujian:</h3>
            <ul className="text-sm text-white/80 space-y-2 list-disc list-inside">
              <li>Pastikan koneksi internet stabil sebelum memulai ujian.</li>
              <li>Gunakan browser Google Chrome atau Edge versi terbaru.</li>
              <li>Satu akun hanya aktif pada satu perangkat dalam satu waktu.</li>
            </ul>
          </div>
        </div>
      </div>

      {/* Right Login Form */}
      <div className="flex-1 flex flex-col justify-center py-12 px-4 sm:px-6 lg:px-20 xl:px-24 bg-white">
        <div className="mx-auto w-full max-w-sm">
          <div className="sm:hidden flex flex-col items-center mb-8">
            <div className="w-16 h-16 mb-3">
              <img src={logoSrc} alt={appName} className="w-full h-full object-contain" />
            </div>
            <h2 className="text-2xl font-bold text-surface-900">{appName}</h2>
          </div>

          <div>
            <h2 className="text-3xl font-bold tracking-tight text-surface-900">Selamat Datang 👋</h2>
            <p className="mt-2 text-surface-500">Silakan masuk menggunakan NISN dan Password Anda.</p>
          </div>

          <div className="mt-8">
            {errorMsg && (
              <div className="mb-6 bg-danger-50 border-l-4 border-danger-500 p-4 rounded-r-md">
                <p className="text-sm text-danger-700 font-medium">{errorMsg}</p>
              </div>
            )}

            <form className="space-y-5" onSubmit={handleSubmit}>
              <div>
                <label htmlFor="nisn" className="block text-sm font-medium text-surface-700 mb-1">
                  NISN / Nomor Peserta
                </label>
                <div className="relative">
                  <div className="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
                    <UserIcon className="h-5 w-5 text-surface-400" />
                  </div>
                  <input
                    id="nisn"
                    type="text"
                    value={nisn}
                    onChange={(e) => setNisn(e.target.value)}
                    required
                    placeholder="Contoh: 2024001"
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
                className="w-full flex justify-center py-3 px-4 rounded-lg shadow-sm text-sm font-bold text-white bg-[var(--color-sidebar)] hover:bg-[var(--color-sidebar-hover)] disabled:opacity-50 transition-all cursor-pointer"
              >
                {loading ? 'Memproses...' : 'Masuk Ujian'}
              </button>
            </form>

            <div className="mt-6 text-center text-sm text-surface-500">
              Admin atau Guru?{' '}
              <Link to="/login" className="font-semibold text-primary-600 hover:underline">
                Login Backoffice
              </Link>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
