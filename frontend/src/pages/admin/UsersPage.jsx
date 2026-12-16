import { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { PlusIcon, PencilSquareIcon, TrashIcon, MagnifyingGlassIcon } from '@heroicons/react/24/outline';
import { toast } from 'sonner';
import AdminLayout from '../../components/layout/AdminLayout';
import Modal from '../../components/common/Modal';
import Pagination from '../../components/common/Pagination';
import { adminApi } from '../../api/endpoints';

export default function UsersPage() {
  const queryClient = useQueryClient();

  const [q, setQ] = useState('');
  const [page, setPage] = useState(1);
  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState(null);
  const [form, setForm] = useState({
    name: '',
    email: '',
    password: '',
    password_confirmation: '',
    lesson_ids: [],
  });
  const [errors, setErrors] = useState({});

  const { data, isLoading } = useQuery({
    queryKey: ['teachers', q, page],
    queryFn: () => adminApi.listTeachers({ q, page, per_page: 10 }),
  });

  const { data: allLessons = [] } = useQuery({
    queryKey: ['lessons-all'],
    queryFn: adminApi.listAllLessons,
  });

  const saveMutation = useMutation({
    mutationFn: () =>
      editing ? adminApi.updateTeacher(editing.id, form) : adminApi.createTeacher(form),
    onSuccess: (res) => {
      toast.success(res.message || 'Data guru disimpan.');
      queryClient.invalidateQueries({ queryKey: ['teachers'] });
      closeModal();
    },
    onError: (err) => {
      if (err.response?.data?.errors) {
        setErrors(err.response.data.errors);
      } else {
        toast.error(err.response?.data?.message || 'Gagal menyimpan guru.');
      }
    },
  });

  const deleteMutation = useMutation({
    mutationFn: (id) => adminApi.deleteTeacher(id),
    onSuccess: (res) => {
      toast.success(res.message || 'Guru dihapus.');
      queryClient.invalidateQueries({ queryKey: ['teachers'] });
    },
    onError: (err) => toast.error(err.response?.data?.message || 'Gagal menghapus.'),
  });

  const openCreate = () => {
    setEditing(null);
    setForm({ name: '', email: '', password: '', password_confirmation: '', lesson_ids: [] });
    setErrors({});
    setModalOpen(true);
  };

  const openEdit = (item) => {
    setEditing(item);
    setForm({
      name: item.name,
      email: item.email,
      password: '',
      password_confirmation: '',
      lesson_ids: (item.lessons || []).map((l) => l.id),
    });
    setErrors({});
    setModalOpen(true);
  };

  const closeModal = () => {
    setModalOpen(false);
    setEditing(null);
    setErrors({});
  };

  const toggleLesson = (id) => {
    setForm((prev) => {
      const exists = prev.lesson_ids.includes(id);
      return {
        ...prev,
        lesson_ids: exists
          ? prev.lesson_ids.filter((x) => x !== id)
          : [...prev.lesson_ids, id],
      };
    });
  };

  const items = data?.data || [];
  const meta = data?.meta;

  return (
    <AdminLayout title="Manajemen Guru">
      <div className="card overflow-hidden">
        <div className="p-4 border-b border-surface-200 flex flex-col sm:flex-row gap-3 justify-between items-stretch sm:items-center">
          <div className="relative flex-1 max-w-md">
            <MagnifyingGlassIcon className="w-4 h-4 text-surface-400 absolute left-3 top-1/2 -translate-y-1/2" />
            <input
              type="text"
              value={q}
              onChange={(e) => {
                setQ(e.target.value);
                setPage(1);
              }}
              placeholder="Cari nama atau email guru..."
              className="form-input pl-9 py-2"
            />
          </div>

          <button type="button" onClick={openCreate} className="btn btn-primary">
            <PlusIcon className="w-4 h-4" />
            Tambah Guru
          </button>
        </div>

        <div className="overflow-x-auto">
          <table className="w-full text-left text-sm">
            <thead className="bg-surface-50 text-surface-600 border-b border-surface-200">
              <tr>
                <th className="px-4 py-3 font-semibold w-16">No</th>
                <th className="px-4 py-3 font-semibold">Nama</th>
                <th className="px-4 py-3 font-semibold">Email</th>
                <th className="px-4 py-3 font-semibold">Mata Pelajaran Diampu</th>
                <th className="px-4 py-3 font-semibold text-right w-36">Aksi</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-surface-100">
              {isLoading ? (
                <tr>
                  <td colSpan={5} className="px-4 py-8 text-center text-surface-400">
                    Memuat data...
                  </td>
                </tr>
              ) : items.length === 0 ? (
                <tr>
                  <td colSpan={5} className="px-4 py-8 text-center text-surface-400">
                    Belum ada akun guru.
                  </td>
                </tr>
              ) : (
                items.map((item, idx) => (
                  <tr key={item.id} className="hover:bg-surface-50/60">
                    <td className="px-4 py-3 text-surface-500">{(page - 1) * 10 + idx + 1}</td>
                    <td className="px-4 py-3 font-semibold text-surface-900">{item.name}</td>
                    <td className="px-4 py-3 text-surface-600">{item.email}</td>
                    <td className="px-4 py-3">
                      <div className="flex flex-wrap gap-1.5">
                        {(item.lessons || []).map((l) => (
                          <span
                            key={l.id}
                            className="inline-flex px-2 py-0.5 rounded-full text-xs font-medium bg-primary-50 text-primary-700 border border-primary-200"
                          >
                            {l.title}
                          </span>
                        ))}
                      </div>
                    </td>
                    <td className="px-4 py-3 text-right space-x-1.5">
                      <button
                        type="button"
                        onClick={() => openEdit(item)}
                        className="btn btn-outline btn-sm px-2.5"
                        title="Edit"
                        aria-label={`Edit ${item.name}`}
                      >
                        <PencilSquareIcon className="w-4 h-4 text-primary-600" />
                      </button>
                      <button
                        type="button"
                        onClick={() => {
                          if (confirm(`Hapus guru "${item.name}"?`)) {
                            deleteMutation.mutate(item.id);
                          }
                        }}
                        className="btn btn-outline btn-sm px-2.5"
                        title="Hapus"
                        aria-label={`Hapus ${item.name}`}
                      >
                        <TrashIcon className="w-4 h-4 text-danger-600" />
                      </button>
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>

        <Pagination meta={meta} onPageChange={setPage} />
      </div>

      <Modal open={modalOpen} onClose={closeModal} title={editing ? 'Edit Guru' : 'Tambah Guru'}>
        <form
          onSubmit={(e) => {
            e.preventDefault();
            saveMutation.mutate();
          }}
          className="space-y-4"
        >
          <div>
            <label className="block text-sm font-medium text-surface-700 mb-1">Nama Guru</label>
            <input
              type="text"
              className="form-input"
              value={form.name}
              onChange={(e) => setForm({ ...form, name: e.target.value })}
              required
            />
            {errors.name && <p className="text-xs text-danger-600 mt-1">{errors.name}</p>}
          </div>

          <div>
            <label className="block text-sm font-medium text-surface-700 mb-1">Email</label>
            <input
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
              <label className="block text-sm font-medium text-surface-700 mb-1">
                Password {editing && <span className="text-surface-400 font-normal">(opsional)</span>}
              </label>
              <input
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
              <label className="block text-sm font-medium text-surface-700 mb-1">Konfirmasi Password</label>
              <input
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

          <div>
            <label className="block text-sm font-medium text-surface-700 mb-2">
              Mata Pelajaran Diampu
            </label>
            <div className="grid grid-cols-2 gap-2 max-h-40 overflow-y-auto p-3 rounded-xl border border-surface-200 bg-surface-50">
              {allLessons.length === 0 ? (
                <p className="text-xs text-surface-400 col-span-2">Belum ada mata pelajaran.</p>
              ) : (
                allLessons.map((lesson) => (
                  <label key={lesson.id} className="flex items-center gap-2 text-sm text-surface-700 cursor-pointer">
                    <input
                      type="checkbox"
                      checked={form.lesson_ids.includes(lesson.id)}
                      onChange={() => toggleLesson(lesson.id)}
                      className="rounded border-surface-300 text-primary-600"
                    />
                    <span className="truncate">{lesson.title}</span>
                  </label>
                ))
              )}
            </div>
            {errors.lesson_ids && <p className="text-xs text-danger-600 mt-1">{errors.lesson_ids}</p>}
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
    </AdminLayout>
  );
}
