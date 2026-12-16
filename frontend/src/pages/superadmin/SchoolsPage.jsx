import { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  PlusIcon,
  PencilSquareIcon,
  TrashIcon,
  MagnifyingGlassIcon,
} from '@heroicons/react/24/outline';
import { toast } from 'sonner';
import AdminLayout from '../../components/layout/AdminLayout';
import Modal from '../../components/common/Modal';
import Pagination from '../../components/common/Pagination';
import { superadminApi } from '../../api/endpoints';

const INITIAL_FORM = {
  name: '',
  code: '',
  email: '',
  phone: '',
  address: '',
  max_students: '',
  expired_at: '',
  is_active: true,
};

function toDateInputValue(iso) {
  if (!iso) return '';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return '';
  const y = d.getFullYear();
  const m = String(d.getMonth() + 1).padStart(2, '0');
  const day = String(d.getDate()).padStart(2, '0');
  return `${y}-${m}-${day}`;
}

function formatExpiry(iso) {
  if (!iso) return 'Unlimited';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return '-';
  return d.toLocaleDateString('id-ID', {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
  });
}

export default function SchoolsPage() {
  const queryClient = useQueryClient();

  const [q, setQ] = useState('');
  const [statusFilter, setStatusFilter] = useState('');
  const [page, setPage] = useState(1);

  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState(null);
  const [deleteTarget, setDeleteTarget] = useState(null);
  const [form, setForm] = useState(INITIAL_FORM);
  const [errors, setErrors] = useState({});

  const { data, isLoading, isError, refetch } = useQuery({
    queryKey: ['superadmin-schools', q, statusFilter, page],
    queryFn: () =>
      superadminApi.listSchools({
        q,
        status: statusFilter || undefined,
        page,
        per_page: 10,
      }),
  });

  const saveMutation = useMutation({
    mutationFn: () => {
      const trimmedMax = String(form.max_students).trim();
      const payload = {
        name: form.name,
        code: form.code,
        email: form.email,
        phone: form.phone,
        address: form.address,
        is_active: form.is_active,
        max_students: trimmedMax === '' ? null : Number(trimmedMax),
        expired_at: form.expired_at.trim() === '' ? null : form.expired_at.trim(),
      };
      return editing
        ? superadminApi.updateSchool(editing.id, payload)
        : superadminApi.createSchool(payload);
    },
    onSuccess: (res) => {
      toast.success(res.message || 'Data sekolah disimpan.');
      queryClient.invalidateQueries({ queryKey: ['superadmin-schools'] });
      queryClient.invalidateQueries({ queryKey: ['superadmin-schools-all'] });
      queryClient.invalidateQueries({ queryKey: ['superadmin-dashboard'] });
      closeModal();
    },
    onError: (err) => {
      if (err.response?.data?.errors) {
        setErrors(err.response.data.errors);
      } else {
        toast.error(err.response?.data?.message || 'Gagal menyimpan sekolah.');
      }
    },
  });

  const deleteMutation = useMutation({
    mutationFn: (id) => superadminApi.deleteSchool(id),
    onSuccess: (res) => {
      toast.success(res.message || 'Sekolah berhasil dihapus.');
      queryClient.invalidateQueries({ queryKey: ['superadmin-schools'] });
      queryClient.invalidateQueries({ queryKey: ['superadmin-schools-all'] });
      queryClient.invalidateQueries({ queryKey: ['superadmin-school-admins'] });
      queryClient.invalidateQueries({ queryKey: ['superadmin-dashboard'] });
      setDeleteTarget(null);
    },
    onError: (err) => toast.error(err.response?.data?.message || 'Gagal menghapus sekolah.'),
  });

  const openCreate = () => {
    setEditing(null);
    setForm(INITIAL_FORM);
    setErrors({});
    setModalOpen(true);
  };

  const openEdit = (school) => {
    setEditing(school);
    setForm({
      name: school.name || '',
      code: school.code || '',
      email: school.email || '',
      phone: school.phone || '',
      address: school.address || '',
      max_students: school.max_students != null ? String(school.max_students) : '',
      expired_at: toDateInputValue(school.expired_at),
      is_active: Boolean(school.is_active),
    });
    setErrors({});
    setModalOpen(true);
  };

  const closeModal = () => {
    setModalOpen(false);
    setEditing(null);
    setErrors({});
  };

  const items = data?.data || [];
  const meta = data?.meta;

  return (
    <AdminLayout title="Manajemen Sekolah">
      <div className="card overflow-hidden">
        <div className="p-4 border-b border-surface-200 flex flex-col md:flex-row gap-3 justify-between items-stretch md:items-center">
          <div className="flex flex-col sm:flex-row gap-3 flex-1">
            <div className="relative flex-1 max-w-sm">
              <MagnifyingGlassIcon className="w-4 h-4 text-surface-400 absolute left-3 top-1/2 -translate-y-1/2" />
              <input
                type="text"
                value={q}
                onChange={(e) => {
                  setQ(e.target.value);
                  setPage(1);
                }}
                placeholder="Cari nama atau kode sekolah..."
                className="form-input pl-9 py-2"
                aria-label="Cari nama atau kode sekolah"
              />
            </div>

            <select
              value={statusFilter}
              onChange={(e) => {
                setStatusFilter(e.target.value);
                setPage(1);
              }}
              className="form-input sm:w-44 py-2"
              aria-label="Filter status sekolah"
            >
              <option value="">Semua Status</option>
              <option value="active">Aktif</option>
              <option value="inactive">Nonaktif</option>
              <option value="expired">Kedaluwarsa</option>
            </select>
          </div>

          <button type="button" onClick={openCreate} className="btn btn-primary">
            <PlusIcon className="w-4 h-4" />
            Tambah Sekolah
          </button>
        </div>

        {isError && (
          <div className="p-4 bg-danger-50 border-b border-danger-200 flex items-center justify-between gap-3">
            <p className="text-sm text-danger-700">Gagal memuat data sekolah.</p>
            <button type="button" onClick={() => refetch()} className="btn btn-outline btn-sm">
              Coba Lagi
            </button>
          </div>
        )}

        <div className="overflow-x-auto">
          <table className="w-full text-left text-sm">
            <thead className="bg-surface-50 text-surface-600 border-b border-surface-200">
              <tr>
                <th className="px-4 py-3 font-semibold w-14">No</th>
                <th className="px-4 py-3 font-semibold">Nama Sekolah</th>
                <th className="px-4 py-3 font-semibold">Admin</th>
                <th className="px-4 py-3 font-semibold">Kuota Siswa</th>
                <th className="px-4 py-3 font-semibold">Masa Aktif</th>
                <th className="px-4 py-3 font-semibold">Status</th>
                <th className="px-4 py-3 font-semibold text-right w-32">Aksi</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-surface-100">
              {isLoading ? (
                <tr>
                  <td colSpan={7} className="px-4 py-8 text-center text-surface-400">
                    Memuat data sekolah...
                  </td>
                </tr>
              ) : items.length === 0 ? (
                <tr>
                  <td colSpan={7} className="px-4 py-8 text-center text-surface-400">
                    Tidak ada sekolah yang sesuai filter.
                  </td>
                </tr>
              ) : (
                items.map((school, idx) => {
                  const limitReached =
                    school.max_students != null &&
                    (school.students_count ?? 0) >= school.max_students;
                  return (
                    <tr key={school.id} className="hover:bg-surface-50/60">
                      <td className="px-4 py-3 text-surface-500 tabular-nums">
                        {(page - 1) * 10 + idx + 1}
                      </td>
                      <td className="px-4 py-3">
                        <div className="font-semibold text-surface-900">{school.name}</div>
                        <div className="text-xs text-surface-500">
                          {school.code ? `Kode: ${school.code}` : 'Tanpa kode'}
                          {school.email ? ` • ${school.email}` : ''}
                        </div>
                      </td>
                      <td className="px-4 py-3 tabular-nums text-surface-700">
                        {school.admins_count ?? 0}
                      </td>
                      <td className="px-4 py-3 tabular-nums">
                        <span
                          className={
                            limitReached ? 'font-semibold text-danger-700' : 'text-surface-700'
                          }
                        >
                          {school.students_count ?? 0} / {school.max_students ?? 'Unlimited'}
                        </span>
                      </td>
                      <td className="px-4 py-3 text-surface-700">
                        {formatExpiry(school.expired_at)}
                      </td>
                      <td className="px-4 py-3">
                        {!school.is_active ? (
                          <span className="inline-flex px-2.5 py-0.5 rounded-full text-xs font-semibold bg-surface-100 text-surface-700 border border-surface-300">
                            Nonaktif
                          </span>
                        ) : school.is_expired ? (
                          <span className="inline-flex px-2.5 py-0.5 rounded-full text-xs font-semibold bg-danger-50 text-danger-700 border border-danger-200">
                            Kedaluwarsa
                          </span>
                        ) : (
                          <span className="inline-flex px-2.5 py-0.5 rounded-full text-xs font-semibold bg-success-50 text-success-700 border border-success-200">
                            Aktif
                          </span>
                        )}
                      </td>
                      <td className="px-4 py-3 text-right space-x-1.5">
                        <button
                          type="button"
                          onClick={() => openEdit(school)}
                          className="btn btn-outline btn-sm px-2.5"
                          title="Edit"
                          aria-label={`Edit ${school.name}`}
                        >
                          <PencilSquareIcon className="w-4 h-4 text-primary-600" aria-hidden="true" />
                        </button>
                        <button
                          type="button"
                          onClick={() => setDeleteTarget(school)}
                          className="btn btn-outline btn-sm px-2.5"
                          title="Hapus"
                          aria-label={`Hapus ${school.name}`}
                        >
                          <TrashIcon className="w-4 h-4 text-danger-600" aria-hidden="true" />
                        </button>
                      </td>
                    </tr>
                  );
                })
              )}
            </tbody>
          </table>
        </div>

        <Pagination meta={meta} onPageChange={setPage} />
      </div>

      {/* Create / Edit Modal */}
      <Modal
        open={modalOpen}
        onClose={closeModal}
        title={editing ? 'Edit Data Sekolah' : 'Tambah Sekolah'}
        maxWidth="max-w-xl"
      >
        <form
          onSubmit={(e) => {
            e.preventDefault();
            saveMutation.mutate();
          }}
          className="space-y-4"
        >
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <div>
              <label htmlFor="school-name" className="block text-sm font-medium text-surface-700 mb-1">
                Nama Sekolah
              </label>
              <input
                id="school-name"
                type="text"
                className="form-input"
                value={form.name}
                onChange={(e) => setForm({ ...form, name: e.target.value })}
                placeholder="Contoh: SMA Negeri 1 Nusantara"
                required
              />
              {errors.name && <p className="text-xs text-danger-600 mt-1">{errors.name}</p>}
            </div>

            <div>
              <label htmlFor="school-code" className="block text-sm font-medium text-surface-700 mb-1">
                Kode / NPSN <span className="text-surface-400 font-normal">(opsional)</span>
              </label>
              <input
                id="school-code"
                type="text"
                className="form-input"
                value={form.code}
                onChange={(e) => setForm({ ...form, code: e.target.value })}
                placeholder="Contoh: 20201234"
              />
              {errors.code && <p className="text-xs text-danger-600 mt-1">{errors.code}</p>}
            </div>
          </div>

          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <div>
              <label htmlFor="school-email" className="block text-sm font-medium text-surface-700 mb-1">
                Email Sekolah <span className="text-surface-400 font-normal">(opsional)</span>
              </label>
              <input
                id="school-email"
                type="email"
                className="form-input"
                value={form.email}
                onChange={(e) => setForm({ ...form, email: e.target.value })}
                placeholder="info@sekolah.sch.id"
              />
              {errors.email && <p className="text-xs text-danger-600 mt-1">{errors.email}</p>}
            </div>

            <div>
              <label htmlFor="school-phone" className="block text-sm font-medium text-surface-700 mb-1">
                Telepon <span className="text-surface-400 font-normal">(opsional)</span>
              </label>
              <input
                id="school-phone"
                type="text"
                className="form-input"
                value={form.phone}
                onChange={(e) => setForm({ ...form, phone: e.target.value })}
                placeholder="021-1234567"
              />
            </div>
          </div>

          <div>
            <label htmlFor="school-address" className="block text-sm font-medium text-surface-700 mb-1">
              Alamat <span className="text-surface-400 font-normal">(opsional)</span>
            </label>
            <textarea
              id="school-address"
              rows={2}
              className="form-input"
              value={form.address}
              onChange={(e) => setForm({ ...form, address: e.target.value })}
              placeholder="Alamat lengkap sekolah"
            />
          </div>

          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3 pt-2 border-t border-surface-200">
            <div>
              <label htmlFor="school-max-students" className="block text-sm font-medium text-surface-700 mb-1">
                Batas Maksimal Siswa
              </label>
              <input
                id="school-max-students"
                type="number"
                min={1}
                className="form-input"
                value={form.max_students}
                onChange={(e) => setForm({ ...form, max_students: e.target.value })}
                placeholder="Kosongkan untuk Unlimited"
              />
              <p className="text-[11px] text-surface-500 mt-1">
                Kosongkan jika tidak ada batas kuota siswa.
              </p>
              {errors.max_students && (
                <p className="text-xs text-danger-600 mt-1">{errors.max_students}</p>
              )}
            </div>

            <div>
              <label htmlFor="school-expired-at" className="block text-sm font-medium text-surface-700 mb-1">
                Masa Aktif Langganan Hingga
              </label>
              <input
                id="school-expired-at"
                type="date"
                className="form-input"
                value={form.expired_at}
                onChange={(e) => setForm({ ...form, expired_at: e.target.value })}
              />
              <p className="text-[11px] text-surface-500 mt-1">
                Kosongkan jika masa aktif tanpa batas waktu.
              </p>
              {errors.expired_at && (
                <p className="text-xs text-danger-600 mt-1">{errors.expired_at}</p>
              )}
            </div>
          </div>

          <label className="flex items-center gap-2.5 text-sm font-medium text-surface-800 pt-1">
            <input
              type="checkbox"
              checked={form.is_active}
              onChange={(e) => setForm({ ...form, is_active: e.target.checked })}
              className="rounded border-surface-300 text-primary-600"
            />
            <span>Sekolah Aktif (izinkan admin, guru, dan siswa login)</span>
          </label>

          <div className="flex justify-end gap-2 pt-2">
            <button type="button" onClick={closeModal} className="btn btn-outline">
              Batal
            </button>
            <button type="submit" disabled={saveMutation.isPending} className="btn btn-primary">
              {saveMutation.isPending ? 'Menyimpan...' : 'Simpan'}
            </button>
          </div>
        </form>
      </Modal>

      {/* Delete Confirmation Modal */}
      <Modal
        open={Boolean(deleteTarget)}
        onClose={() => setDeleteTarget(null)}
        title="Hapus Sekolah"
      >
        <div className="space-y-4">
          <p className="text-sm text-surface-700 leading-relaxed">
            Apakah Anda yakin ingin menghapus <strong>{deleteTarget?.name}</strong>? Seluruh data
            administrator sekolah, guru, siswa, kelas, mata pelajaran, bank soal, paket ujian, dan
            nilai pada sekolah ini akan ikut terhapus secara permanen.
          </p>
          <div className="flex justify-end gap-2">
            <button
              type="button"
              onClick={() => setDeleteTarget(null)}
              className="btn btn-outline"
            >
              Batal
            </button>
            <button
              type="button"
              disabled={deleteMutation.isPending}
              onClick={() => deleteMutation.mutate(deleteTarget.id)}
              className="btn btn-danger"
            >
              {deleteMutation.isPending ? 'Menghapus...' : 'Ya, Hapus Sekolah'}
            </button>
          </div>
        </div>
      </Modal>
    </AdminLayout>
  );
}
