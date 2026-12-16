import { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { PlusIcon, PencilSquareIcon, TrashIcon, MagnifyingGlassIcon } from '@heroicons/react/24/outline';
import { toast } from 'sonner';
import AdminLayout from '../../components/layout/AdminLayout';
import Modal from '../../components/common/Modal';
import Pagination from '../../components/common/Pagination';
import { adminApi } from '../../api/endpoints';

export default function ClassroomsPage() {
  const queryClient = useQueryClient();

  const [q, setQ] = useState('');
  const [page, setPage] = useState(1);
  const [perPage, setPerPage] = useState(20);
  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState(null);
  const [title, setTitle] = useState('');
  const [errors, setErrors] = useState({});

  const { data, isLoading } = useQuery({
    queryKey: ['classrooms', q, page, perPage],
    queryFn: () => adminApi.listClassrooms({ q, page, per_page: perPage }),
  });

  const saveMutation = useMutation({
    mutationFn: () =>
      editing ? adminApi.updateClassroom(editing.id, { title }) : adminApi.createClassroom({ title }),
    onSuccess: (res) => {
      toast.success(res.message || 'Kelas disimpan.');
      queryClient.invalidateQueries({ queryKey: ['classrooms'] });
      closeModal();
    },
    onError: (err) => {
      if (err.response?.data?.errors) {
        setErrors(err.response.data.errors);
      } else {
        toast.error(err.response?.data?.message || 'Gagal menyimpan kelas.');
      }
    },
  });

  const deleteMutation = useMutation({
    mutationFn: (id) => adminApi.deleteClassroom(id),
    onSuccess: (res) => {
      toast.success(res.message || 'Kelas dihapus.');
      queryClient.invalidateQueries({ queryKey: ['classrooms'] });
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
    <AdminLayout title="Manajemen Kelas">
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
                placeholder="Cari kelas..."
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

          <button type="button" onClick={openCreate} className="btn btn-primary">
            <PlusIcon className="w-4 h-4" />
            Tambah Kelas
          </button>
        </div>

        <div className="overflow-x-auto">
          <table className="w-full text-left text-sm">
            <thead className="bg-surface-50 text-surface-600 border-b border-surface-200">
              <tr>
                <th className="px-4 py-3 font-semibold w-16">No</th>
                <th className="px-4 py-3 font-semibold">Nama Kelas</th>
                <th className="px-4 py-3 font-semibold text-right w-36">Aksi</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-surface-100">
              {isLoading ? (
                <tr>
                  <td colSpan={3} className="px-4 py-8 text-center text-surface-400">
                    Memuat data...
                  </td>
                </tr>
              ) : items.length === 0 ? (
                <tr>
                  <td colSpan={3} className="px-4 py-8 text-center text-surface-400">
                    Belum ada data kelas.
                  </td>
                </tr>
              ) : (
                items.map((item, idx) => (
                  <tr key={item.id} className="hover:bg-surface-50/60">
                    <td className="px-4 py-3 text-surface-500">{(page - 1) * perPage + idx + 1}</td>
                    <td className="px-4 py-3 font-semibold text-surface-900">{item.title}</td>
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
                          if (confirm(`Hapus kelas "${item.title}"?`)) {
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
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>

        <Pagination meta={meta} onPageChange={setPage} />
      </div>

      <Modal open={modalOpen} onClose={closeModal} title={editing ? 'Edit Kelas' : 'Tambah Kelas'}>
        <form
          onSubmit={(e) => {
            e.preventDefault();
            saveMutation.mutate();
          }}
          className="space-y-4"
        >
          <div>
            <label className="block text-sm font-medium text-surface-700 mb-1">Nama Kelas</label>
            <input
              type="text"
              className="form-input"
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              placeholder="Contoh: X IPA 1"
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
