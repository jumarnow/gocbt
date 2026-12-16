import { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { PlusIcon, PencilSquareIcon, TrashIcon, MagnifyingGlassIcon } from '@heroicons/react/24/outline';
import { toast } from 'sonner';
import AdminLayout from '../../components/layout/AdminLayout';
import Modal from '../../components/common/Modal';
import Pagination from '../../components/common/Pagination';
import { adminApi, teacherApi } from '../../api/endpoints';
import { useAuthStore } from '../../stores/useAuthStore';

export default function LessonsPage() {
  const { user } = useAuthStore();
  const isAdmin = user?.role === 'admin';
  const queryClient = useQueryClient();

  const [q, setQ] = useState('');
  const [page, setPage] = useState(1);
  const [perPage, setPerPage] = useState(20);
  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState(null);
  const [title, setTitle] = useState('');
  const [errors, setErrors] = useState({});

  const { data, isLoading } = useQuery({
    queryKey: ['lessons', user?.role, q, page, perPage],
    queryFn: () =>
      isAdmin
        ? adminApi.listLessons({ q, page, per_page: perPage })
        : teacherApi.listLessons({ q, page, per_page: perPage }),
  });

  const saveMutation = useMutation({
    mutationFn: () =>
      editing ? adminApi.updateLesson(editing.id, { title }) : adminApi.createLesson({ title }),
    onSuccess: (res) => {
      toast.success(res.message || 'Berhasil disimpan.');
      queryClient.invalidateQueries({ queryKey: ['lessons'] });
      closeModal();
    },
    onError: (err) => {
      if (err.response?.data?.errors) {
        setErrors(err.response.data.errors);
      } else {
        toast.error(err.response?.data?.message || 'Gagal menyimpan mata pelajaran.');
      }
    },
  });

  const deleteMutation = useMutation({
    mutationFn: (id) => adminApi.deleteLesson(id),
    onSuccess: (res) => {
      toast.success(res.message || 'Mata pelajaran dihapus.');
      queryClient.invalidateQueries({ queryKey: ['lessons'] });
    },
    onError: (err) => toast.error(err.response?.data?.message || 'Gagal menghapus.'),
  });

  const openCreate = () => {
    setEditing(null);
    setTitle('');
    setErrors({});
    setModalOpen(true);
  };

  const openEdit = (item) => {
    setEditing(item);
    setTitle(item.title);
    setErrors({});
    setModalOpen(true);
  };

  const closeModal = () => {
    setModalOpen(false);
    setEditing(null);
    setTitle('');
    setErrors({});
  };

  const items = data?.data || [];
  const meta = data?.meta;

  return (
    <AdminLayout title={isAdmin ? 'Mata Pelajaran' : 'Mata Pelajaran Saya'}>
      <div className="card overflow-hidden">
        <div className="p-4 border-b border-surface-200 flex flex-col sm:flex-row gap-3 justify-between items-stretch sm:items-center">
          <div className="flex items-center gap-2 flex-1 max-w-md">
            <div className="relative flex-1">
              <MagnifyingGlassIcon className="w-4 h-4 text-surface-400 absolute left-3 top-1/2 -translate-y-1/2" />
              <input
                type="text"
                value={q}
                onChange={(e) => {
                  setQ(e.target.value);
                  setPage(1);
                }}
                placeholder="Cari mata pelajaran..."
                className="form-input pl-9 py-2"
              />
            </div>
            <select
              value={perPage}
              onChange={(e) => {
                setPerPage(Number(e.target.value));
                setPage(1);
              }}
              className="form-select w-24 py-2"
            >
              {[20, 25, 50, 100].map((n) => (
                <option key={n} value={n}>
                  {n}
                </option>
              ))}
            </select>
          </div>

          {isAdmin && (
            <button type="button" onClick={openCreate} className="btn btn-primary">
              <PlusIcon className="w-4 h-4" />
              Tambah Mapel
            </button>
          )}
        </div>

        <div className="overflow-x-auto">
          <table className="w-full text-left text-sm">
            <thead className="bg-surface-50 text-surface-600 border-b border-surface-200">
              <tr>
                <th className="px-4 py-3 font-semibold w-16">No</th>
                <th className="px-4 py-3 font-semibold">Nama Mata Pelajaran</th>
                {isAdmin && <th className="px-4 py-3 font-semibold text-right w-36">Aksi</th>}
              </tr>
            </thead>
            <tbody className="divide-y divide-surface-100">
              {isLoading ? (
                <tr>
                  <td colSpan={isAdmin ? 3 : 2} className="px-4 py-8 text-center text-surface-400">
                    Memuat data...
                  </td>
                </tr>
              ) : items.length === 0 ? (
                <tr>
                  <td colSpan={isAdmin ? 3 : 2} className="px-4 py-8 text-center text-surface-400">
                    Belum ada data mata pelajaran.
                  </td>
                </tr>
              ) : (
                items.map((item, idx) => (
                  <tr key={item.id} className="hover:bg-surface-50/60">
                    <td className="px-4 py-3 text-surface-500">{(page - 1) * perPage + idx + 1}</td>
                    <td className="px-4 py-3 font-semibold text-surface-900">{item.title}</td>
                    {isAdmin && (
                      <td className="px-4 py-3 text-right space-x-1.5">
                        <button
                          type="button"
                          onClick={() => openEdit(item)}
                          className="btn btn-outline btn-sm px-2.5"
                          title="Edit"
                          aria-label={`Edit ${item.title}`}
                        >
                          <PencilSquareIcon className="w-4 h-4 text-primary-600" />
                        </button>
                        <button
                          type="button"
                          onClick={() => {
                            if (confirm(`Hapus mata pelajaran "${item.title}"?`)) {
                              deleteMutation.mutate(item.id);
                            }
                          }}
                          className="btn btn-outline btn-sm px-2.5"
                          title="Hapus"
                          aria-label={`Hapus ${item.title}`}
                        >
                          <TrashIcon className="w-4 h-4 text-danger-600" />
                        </button>
                      </td>
                    )}
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>

        <Pagination meta={meta} onPageChange={setPage} />
      </div>

      <Modal
        open={modalOpen}
        onClose={closeModal}
        title={editing ? 'Edit Mata Pelajaran' : 'Tambah Mata Pelajaran'}
      >
        <form
          onSubmit={(e) => {
            e.preventDefault();
            saveMutation.mutate();
          }}
          className="space-y-4"
        >
          <div>
            <label className="block text-sm font-medium text-surface-700 mb-1">Nama Mata Pelajaran</label>
            <input
              type="text"
              className="form-input"
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              placeholder="Contoh: Informatika"
              required
            />
            {errors.title && <p className="text-xs text-danger-600 mt-1">{errors.title}</p>}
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
