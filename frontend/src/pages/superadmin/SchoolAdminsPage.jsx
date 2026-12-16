import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  PlusIcon,
  PencilSquareIcon,
  TrashIcon,
  MagnifyingGlassIcon,
  ArrowRightOnRectangleIcon,
} from '@heroicons/react/24/outline';
import { toast } from 'sonner';
import AdminLayout from '../../components/layout/AdminLayout';
import Modal from '../../components/common/Modal';
import Pagination from '../../components/common/Pagination';
import { superadminApi } from '../../api/endpoints';
import { useAuthStore } from '../../stores/useAuthStore';

const INITIAL_FORM = {
  school_id: '',
  name: '',
  email: '',
  password: '',
  password_confirmation: '',
};

export default function SchoolAdminsPage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const setSession = useAuthStore((s) => s.setSession);

  const [q, setQ] = useState('');
  const [schoolFilter, setSchoolFilter] = useState('');
  const [page, setPage] = useState(1);

  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState(null);
  const [deleteTarget, setDeleteTarget] = useState(null);
  const [form, setForm] = useState(INITIAL_FORM);
  const [errors, setErrors] = useState({});

  const { data: allSchools = [] } = useQuery({
    queryKey: ['superadmin-schools-all'],
    queryFn: superadminApi.listAllSchools,
  });

  const { data, isLoading, isError, refetch } = useQuery({
    queryKey: ['superadmin-school-admins', q, schoolFilter, page],
    queryFn: () =>
      superadminApi.listSchoolAdmins({
        q,
        school_id: schoolFilter || undefined,
        page,
        per_page: 10,
      }),
  });

  const saveMutation = useMutation({
    mutationFn: () => {
      const payload = {
        ...form,
        school_id: Number(form.school_id),
      };
      return editing
        ? superadminApi.updateSchoolAdmin(editing.id, payload)
        : superadminApi.createSchoolAdmin(payload);
    },
    onSuccess: (res) => {
      toast.success(res.message || 'Administrator sekolah disimpan.');
      queryClient.invalidateQueries({ queryKey: ['superadmin-school-admins'] });
      queryClient.invalidateQueries({ queryKey: ['superadmin-schools'] });
      queryClient.invalidateQueries({ queryKey: ['superadmin-dashboard'] });
      closeModal();
    },
    onError: (err) => {
      if (err.response?.data?.errors) {
        setErrors(err.response.data.errors);
      } else {
        toast.error(err.response?.data?.message || 'Gagal menyimpan administrator sekolah.');
      }
    },
  });

  const deleteMutation = useMutation({
    mutationFn: (id) => superadminApi.deleteSchoolAdmin(id),
    onSuccess: (res) => {
      toast.success(res.message || 'Administrator sekolah dihapus.');
      queryClient.invalidateQueries({ queryKey: ['superadmin-school-admins'] });
      queryClient.invalidateQueries({ queryKey: ['superadmin-schools'] });
      queryClient.invalidateQueries({ queryKey: ['superadmin-dashboard'] });
      setDeleteTarget(null);
    },
    onError: (err) => toast.error(err.response?.data?.message || 'Gagal menghapus.'),
  });

  const impersonateMutation = useMutation({
    mutationFn: (item) => superadminApi.impersonateSchoolAdmin(item.id),
    onSuccess: (data, item) => {
      queryClient.clear();
      setSession(data.token, data.user, data);
      toast.success(`Masuk sebagai ${data.user?.name || item.name}.`);
      navigate('/admin/dashboard');
    },
    onError: (err) => toast.error(err.response?.data?.message || 'Gagal melakukan impersonasi.'),
  });

  const openCreate = () => {
    setEditing(null);
    setForm({
      ...INITIAL_FORM,
      school_id: schoolFilter || (allSchools[0]?.id ? String(allSchools[0].id) : ''),
    });
    setErrors({});
    setModalOpen(true);
  };

  const openEdit = (item) => {
    setEditing(item);
    setForm({
      school_id: item.school_id ? String(item.school_id) : '',
      name: item.name || '',
      email: item.email || '',
      password: '',
      password_confirmation: '',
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
    <AdminLayout title="Manajemen Admin Sekolah">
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
                placeholder="Cari nama, email, atau sekolah..."
                className="form-input pl-9 py-2"
                aria-label="Cari administrator sekolah"
              />
            </div>

            <select
              value={schoolFilter}
              onChange={(e) => {
                setSchoolFilter(e.target.value);
                setPage(1);
              }}
              className="form-input sm:w-56 py-2"
              aria-label="Filter berdasarkan sekolah"
            >
              <option value="">Semua Sekolah</option>
              {allSchools.map((sc) => (
                <option key={sc.id} value={sc.id}>
                  {sc.name}
                </option>
              ))}
            </select>
          </div>

          <button type="button" onClick={openCreate} className="btn btn-primary">
            <PlusIcon className="w-4 h-4" />
            Tambah Admin Sekolah
          </button>
        </div>

        {isError && (
          <div className="p-4 bg-danger-50 border-b border-danger-200 flex items-center justify-between gap-3">
            <p className="text-sm text-danger-700">Gagal memuat daftar admin sekolah.</p>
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
                <th className="px-4 py-3 font-semibold">Nama</th>
                <th className="px-4 py-3 font-semibold">Email</th>
                <th className="px-4 py-3 font-semibold">Sekolah</th>
                <th className="px-4 py-3 font-semibold text-right w-56">Aksi</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-surface-100">
              {isLoading ? (
                <tr>
                  <td colSpan={5} className="px-4 py-8 text-center text-surface-400">
                    Memuat data admin sekolah...
                  </td>
                </tr>
              ) : items.length === 0 ? (
                <tr>
                  <td colSpan={5} className="px-4 py-8 text-center text-surface-400">
                    Belum ada administrator sekolah.
                  </td>
                </tr>
              ) : (
                items.map((item, idx) => (
                  <tr key={item.id} className="hover:bg-surface-50/60">
                    <td className="px-4 py-3 text-surface-500 tabular-nums">
                      {(page - 1) * 10 + idx + 1}
                    </td>
                    <td className="px-4 py-3 font-semibold text-surface-900">{item.name}</td>
                    <td className="px-4 py-3 text-surface-600">{item.email}</td>
                    <td className="px-4 py-3">
                      <span className="inline-flex px-2.5 py-0.5 rounded-full text-xs font-medium bg-primary-50 text-primary-700 border border-primary-200">
                        {item.school?.name || `Sekolah #${item.school_id}`}
                      </span>
                    </td>
                    <td className="px-4 py-3 text-right whitespace-nowrap">
                      <div className="inline-flex items-center justify-end gap-1.5">
                        <button
                          type="button"
                          onClick={() => impersonateMutation.mutate(item)}
                          disabled={impersonateMutation.isPending}
                          className="btn btn-outline btn-sm px-2.5 text-primary-700 border-primary-200 hover:bg-primary-50"
                          title={`Masuk sebagai ${item.name}`}
                          aria-label={`Impersonate ${item.name}`}
                        >
                          <ArrowRightOnRectangleIcon className="w-4 h-4" aria-hidden="true" />
                          <span>Impersonate</span>
                        </button>
                        <button
                          type="button"
                          onClick={() => openEdit(item)}
                          className="btn btn-outline btn-sm px-2.5"
                          title="Edit"
                          aria-label={`Edit ${item.name}`}
                        >
                          <PencilSquareIcon className="w-4 h-4 text-primary-600" aria-hidden="true" />
                        </button>
                        <button
                          type="button"
                          onClick={() => setDeleteTarget(item)}
                          className="btn btn-outline btn-sm px-2.5"
                          title="Hapus"
                          aria-label={`Hapus ${item.name}`}
                        >
                          <TrashIcon className="w-4 h-4 text-danger-600" aria-hidden="true" />
                        </button>
                      </div>
                    </td>
                  </tr>
                ))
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
        title={editing ? 'Edit Admin Sekolah' : 'Tambah Admin Sekolah'}
      >
        <form
          onSubmit={(e) => {
            e.preventDefault();
            saveMutation.mutate();
          }}
          className="space-y-4"
        >
          <div>
            <label htmlFor="admin-school-id" className="block text-sm font-medium text-surface-700 mb-1">
              Sekolah
            </label>
            <select
              id="admin-school-id"
              className="form-input"
              value={form.school_id}
              onChange={(e) => setForm({ ...form, school_id: e.target.value })}
              required
            >
              <option value="">Pilih Sekolah</option>
              {allSchools.map((sc) => (
                <option key={sc.id} value={sc.id}>
                  {sc.name} {sc.code ? `(${sc.code})` : ''}
                </option>
              ))}
            </select>
            {errors.school_id && <p className="text-xs text-danger-600 mt-1">{errors.school_id}</p>}
          </div>

          <div>
            <label htmlFor="admin-name" className="block text-sm font-medium text-surface-700 mb-1">
              Nama Lengkap
            </label>
            <input
              id="admin-name"
              type="text"
              className="form-input"
              value={form.name}
              onChange={(e) => setForm({ ...form, name: e.target.value })}
              required
            />
            {errors.name && <p className="text-xs text-danger-600 mt-1">{errors.name}</p>}
          </div>

          <div>
            <label htmlFor="admin-email" className="block text-sm font-medium text-surface-700 mb-1">
              Email
            </label>
            <input
              id="admin-email"
              type="email"
              className="form-input"
              value={form.email}
              onChange={(e) => setForm({ ...form, email: e.target.value })}
              required
            />
            {errors.email && <p className="text-xs text-danger-600 mt-1">{errors.email}</p>}
          </div>

          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <div>
              <label htmlFor="admin-password" className="block text-sm font-medium text-surface-700 mb-1">
                Password {editing && <span className="text-surface-400 font-normal">(opsional)</span>}
              </label>
              <input
                id="admin-password"
                type="password"
                className="form-input"
                value={form.password}
                onChange={(e) => setForm({ ...form, password: e.target.value })}
                required={!editing}
                placeholder="Min. 8 karakter"
              />
              {errors.password && <p className="text-xs text-danger-600 mt-1">{errors.password}</p>}
            </div>

            <div>
              <label htmlFor="admin-password-confirm" className="block text-sm font-medium text-surface-700 mb-1">
                Konfirmasi Password
              </label>
              <input
                id="admin-password-confirm"
                type="password"
                className="form-input"
                value={form.password_confirmation}
                onChange={(e) => setForm({ ...form, password_confirmation: e.target.value })}
                required={!editing || form.password !== ''}
              />
              {errors.password_confirmation && (
                <p className="text-xs text-danger-600 mt-1">{errors.password_confirmation}</p>
              )}
            </div>
          </div>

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
        title="Hapus Admin Sekolah"
      >
        <div className="space-y-4">
          <p className="text-sm text-surface-700 leading-relaxed">
            Hapus akun administrator <strong>{deleteTarget?.name}</strong> ({deleteTarget?.email})?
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
              {deleteMutation.isPending ? 'Menghapus...' : 'Ya, Hapus'}
            </button>
          </div>
        </div>
      </Modal>
    </AdminLayout>
  );
}
