import { useEffect, useMemo, useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { ExclamationTriangleIcon } from '@heroicons/react/24/outline';
import { toast } from 'sonner';
import AdminLayout from '../../components/layout/AdminLayout';
import Modal from '../../components/common/Modal';
import { createBackofficeApi } from '../../api/endpoints';
import { useAuthStore } from '../../stores/useAuthStore';

export default function SettingsPage() {
  const boApi = useMemo(() => createBackofficeApi('admin'), []);
  const queryClient = useQueryClient();
  const fetchPublicSettings = useAuthStore((s) => s.fetchPublicSettings);

  const [form, setForm] = useState({
    app_name: 'YUME CBT',
    enable_min_time_submit: false,
    min_time_submit: 0,
    enable_auto_block: false,
    enable_fullscreen: false,
    enable_auto_refresh_token: false,
    auto_refresh_token_time: 15,
  });
  const [logoFile, setLogoFile] = useState(null);
  const [resetOpen, setResetOpen] = useState(false);
  const [pin, setPin] = useState('');

  const { data: setting } = useQuery({
    queryKey: ['admin-settings'],
    queryFn: boApi.getSettings,
  });

  useEffect(() => {
    if (!setting) return;
    setForm({
      app_name: setting.app_name || 'YUME CBT',
      enable_min_time_submit: Boolean(setting.enable_min_time_submit),
      min_time_submit: setting.min_time_submit ?? 0,
      enable_auto_block: Boolean(setting.enable_auto_block),
      enable_fullscreen: Boolean(setting.enable_fullscreen),
      enable_auto_refresh_token: Boolean(setting.enable_auto_refresh_token),
      auto_refresh_token_time: setting.auto_refresh_token_time ?? 15,
    });
  }, [setting]);

  const saveMut = useMutation({
    mutationFn: () => {
      const fd = new FormData();
      fd.append('app_name', form.app_name);
      fd.append('enable_min_time_submit', form.enable_min_time_submit ? '1' : '0');
      fd.append('min_time_submit', String(form.min_time_submit || 0));
      fd.append('enable_auto_block', form.enable_auto_block ? '1' : '0');
      fd.append('enable_fullscreen', form.enable_fullscreen ? '1' : '0');
      fd.append('enable_auto_refresh_token', form.enable_auto_refresh_token ? '1' : '0');
      fd.append('auto_refresh_token_time', String(form.auto_refresh_token_time || 15));
      if (logoFile) fd.append('app_logo', logoFile);
      return boApi.updateSettings(fd);
    },
    onSuccess: async (res) => {
      toast.success(res.message || 'Pengaturan disimpan.');
      setLogoFile(null);
      queryClient.invalidateQueries({ queryKey: ['admin-settings'] });
      await fetchPublicSettings();
    },
    onError: (err) => toast.error(err.response?.data?.message || 'Gagal menyimpan pengaturan.'),
  });

  const resetMut = useMutation({
    mutationFn: () => boApi.resetAcademicData(pin),
    onSuccess: (res) => {
      toast.success(res.message || 'Data berhasil direset.');
      setResetOpen(false);
      setPin('');
      queryClient.invalidateQueries();
    },
    onError: (err) => toast.error(err.response?.data?.message || 'PIN salah.'),
  });

  return (
    <AdminLayout title="Pengaturan Aplikasi">
      <div className="max-w-3xl space-y-6">
        <form
          onSubmit={(e) => {
            e.preventDefault();
            saveMut.mutate();
          }}
          className="card p-6 space-y-5"
        >
          <h2 className="text-base font-bold text-surface-900 border-b border-surface-200 pb-3">
            Identitas & Aturan Ujian
          </h2>

          <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div>
              <label className="block text-sm font-medium text-surface-700 mb-1">Nama Aplikasi / Sekolah</label>
              <input
                type="text"
                className="form-input"
                value={form.app_name}
                onChange={(e) => setForm({ ...form, app_name: e.target.value })}
                required
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-surface-700 mb-1">Logo Aplikasi</label>
              <input
                type="file"
                accept="image/*"
                onChange={(e) => setLogoFile(e.target.files?.[0] || null)}
                className="text-sm text-surface-600"
              />
              {setting?.app_logo && (
                <img
                  src={`/storage/settings/${setting.app_logo}`}
                  alt="App Logo"
                  className="mt-2 h-12 rounded border border-surface-200 object-contain"
                />
              )}
            </div>
          </div>

          <div className="space-y-4 pt-2 border-t border-surface-200">
            <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-2">
              <label className="inline-flex items-center gap-2 text-sm font-medium text-surface-800 cursor-pointer">
                <input
                  type="checkbox"
                  checked={form.enable_min_time_submit}
                  onChange={(e) => setForm({ ...form, enable_min_time_submit: e.target.checked })}
                />
                Aktifkan Waktu Minimal Selesai Ujian
              </label>
              <div className="flex items-center gap-2 text-sm">
                <input
                  type="number"
                  min={0}
                  disabled={!form.enable_min_time_submit}
                  value={form.min_time_submit}
                  onChange={(e) => setForm({ ...form, min_time_submit: Number(e.target.value) })}
                  className="form-input w-24 py-1.5"
                />
                <span className="text-surface-500">menit</span>
              </div>
            </div>

            <label className="flex items-center gap-2 text-sm font-medium text-surface-800 cursor-pointer">
              <input
                type="checkbox"
                checked={form.enable_auto_block}
                onChange={(e) => setForm({ ...form, enable_auto_block: e.target.checked })}
              />
              Blokir Otomatis Jika Siswa Meninggalkan Halaman Ujian (Anti-Cheat)
            </label>

            <div>
              <label className="flex items-center gap-2 text-sm font-medium text-surface-800 cursor-pointer">
                <input
                  type="checkbox"
                  checked={form.enable_fullscreen}
                  onChange={(e) => setForm({ ...form, enable_fullscreen: e.target.checked })}
                />
                Wajibkan Mode Layar Penuh (Full-Screen) Saat Ujian
              </label>
              <p className="text-xs text-surface-500 mt-1 ml-6">
                Setelah verifikasi token, siswa diarahkan ke halaman aktivasi full-screen sebelum masuk lembar ujian. Keluar dari full-screen dihitung sebagai pelanggaran.
              </p>
            </div>

            <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-2">
              <label className="inline-flex items-center gap-2 text-sm font-medium text-surface-800 cursor-pointer">
                <input
                  type="checkbox"
                  checked={form.enable_auto_refresh_token}
                  onChange={(e) => setForm({ ...form, enable_auto_refresh_token: e.target.checked })}
                />
                Auto-Refresh Token Sesi Berkala
              </label>
              <div className="flex items-center gap-2 text-sm">
                <input
                  type="number"
                  min={1}
                  disabled={!form.enable_auto_refresh_token}
                  value={form.auto_refresh_token_time}
                  onChange={(e) => setForm({ ...form, auto_refresh_token_time: Number(e.target.value) })}
                  className="form-input w-24 py-1.5"
                />
                <span className="text-surface-500">menit</span>
              </div>
            </div>
          </div>

          <div className="pt-2">
            <button type="submit" disabled={saveMut.isPending} className="btn btn-primary">
              {saveMut.isPending ? 'Menyimpan...' : 'Simpan Pengaturan'}
            </button>
          </div>
        </form>

        {/* Danger Zone: Reset Data */}
        <div className="card p-6 border-danger-200 bg-danger-50/40 space-y-3">
          <div className="flex items-center gap-2 text-danger-700 font-bold">
            <ExclamationTriangleIcon className="w-5 h-5" />
            Zona Berbahaya — Reset Data Akademik
          </div>
          <p className="text-sm text-surface-600">
            Menghapus seluruh data mata pelajaran, kelas, siswa, akun guru, bank soal, ujian, sesi,
            jawaban, dan laporan nilai pada sekolah ini. Akun Administrator dan pengaturan sekolah tetap dipertahankan.
          </p>
          <button
            type="button"
            onClick={() => {
              setPin('');
              setResetOpen(true);
            }}
            className="btn btn-danger"
          >
            Reset Semua Data Akademik
          </button>
        </div>
      </div>

      <Modal open={resetOpen} onClose={() => setResetOpen(false)} title="Konfirmasi Reset Data Akademik">
        <form
          onSubmit={(e) => {
            e.preventDefault();
            resetMut.mutate();
          }}
          className="space-y-4"
        >
          <p className="text-sm text-danger-700">
            Tindakan ini bersifat permanen dan tidak dapat dibatalkan. Masukkan PIN keamanan untuk melanjutkan:
          </p>
          <input
            type="password"
            className="form-input"
            value={pin}
            onChange={(e) => setPin(e.target.value)}
            placeholder="Masukkan PIN Reset"
            required
          />
          <div className="flex justify-end gap-2">
            <button type="button" onClick={() => setResetOpen(false)} className="btn btn-outline">
              Batal
            </button>
            <button type="submit" disabled={resetMut.isPending} className="btn btn-danger">
              {resetMut.isPending ? 'Mereset...' : 'Ya, Reset Semua Data'}
            </button>
          </div>
        </form>
      </Modal>
    </AdminLayout>
  );
}
