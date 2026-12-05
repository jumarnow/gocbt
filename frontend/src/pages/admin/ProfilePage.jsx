import { useState } from 'react';
import { toast } from 'sonner';
import AdminLayout from '../../components/layout/AdminLayout';
import { authApi } from '../../api/endpoints';
import { useAuthStore } from '../../stores/useAuthStore';

export default function ProfilePage() {
  const { user, bootstrap } = useAuthStore();
  const [name, setName] = useState(user?.name || '');
  const [email, setEmail] = useState(user?.email || '');
  const [password, setPassword] = useState('');
  const [passwordConfirmation, setPasswordConfirmation] = useState('');
  const [saving, setSaving] = useState(false);
  const [errors, setErrors] = useState({});

  const handleSubmit = async (e) => {
    e.preventDefault();
    setSaving(true);
    setErrors({});
    try {
      const res = await authApi.updateProfile({
        name,
        email,
        password,
        password_confirmation: passwordConfirmation,
      });
      toast.success(res.message || 'Profil berhasil diperbarui.');
      setPassword('');
      setPasswordConfirmation('');
      await bootstrap();
    } catch (err) {
      if (err.response?.data?.errors) {
        setErrors(err.response.data.errors);
      } else {
        toast.error(err.response?.data?.message || 'Gagal memperbarui profil.');
      }
    } finally {
      setSaving(false);
    }
  };

  return (
    <AdminLayout title="Profil Saya">
      <div className="card max-w-xl p-6">
        <form onSubmit={handleSubmit} className="space-y-4">
          <div>
            <label className="block text-sm font-medium text-surface-700 mb-1">Nama Lengkap</label>
            <input
              type="text"
              className="form-input"
              value={name}
              onChange={(e) => setName(e.target.value)}
              required
            />
            {errors.name && <p className="text-xs text-danger-600 mt-1">{errors.name}</p>}
          </div>

          <div>
            <label className="block text-sm font-medium text-surface-700 mb-1">Email</label>
            <input
              type="email"
              className="form-input"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              required
            />
            {errors.email && <p className="text-xs text-danger-600 mt-1">{errors.email}</p>}
          </div>

          <div className="pt-2 border-t border-surface-200">
            <p className="text-xs text-surface-500 mb-3">Kosongkan password jika tidak ingin mengganti.</p>
            <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div>
                <label className="block text-sm font-medium text-surface-700 mb-1">Password Baru</label>
                <input
                  type="password"
                  className="form-input"
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  placeholder="Min. 8 karakter"
                />
                {errors.password && <p className="text-xs text-danger-600 mt-1">{errors.password}</p>}
              </div>
              <div>
                <label className="block text-sm font-medium text-surface-700 mb-1">Konfirmasi Password</label>
                <input
                  type="password"
                  className="form-input"
                  value={passwordConfirmation}
                  onChange={(e) => setPasswordConfirmation(e.target.value)}
                />
                {errors.password_confirmation && (
                  <p className="text-xs text-danger-600 mt-1">{errors.password_confirmation}</p>
                )}
              </div>
            </div>
          </div>

          <div className="pt-2">
            <button type="submit" disabled={saving} className="btn btn-primary">
              {saving ? 'Menyimpan...' : 'Simpan Perubahan'}
            </button>
          </div>
        </form>
      </div>
    </AdminLayout>
  );
}
