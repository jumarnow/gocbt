import { useMemo, useState } from 'react';
import { Link } from 'react-router-dom';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  PlusIcon,
  PencilSquareIcon,
  TrashIcon,
  MagnifyingGlassIcon,
  ArrowPathIcon,
  UsersIcon,
  ClipboardIcon,
} from '@heroicons/react/24/outline';
import { toast } from 'sonner';
import AdminLayout from '../../components/layout/AdminLayout';
import Modal from '../../components/common/Modal';
import Pagination from '../../components/common/Pagination';
import { createBackofficeApi } from '../../api/endpoints';
import { useAuthStore } from '../../stores/useAuthStore';

function toInputDateTime(iso) {
  if (!iso) return '';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return '';
  const pad = (n) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

function formatDateTime(iso) {
  if (!iso) return '-';
  return new Date(iso).toLocaleString('id-ID', {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  });
}

export default function ExamSessionsPage() {
  const { user } = useAuthStore();
  const role = user?.role || 'admin';
  const basePath = role === 'guru' ? '/guru' : '/admin';
  const boApi = useMemo(() => createBackofficeApi(role), [role]);
  const queryClient = useQueryClient();

  const [q, setQ] = useState('');
  const [page, setPage] = useState(1);
  const [perPage, setPerPage] = useState(20);
  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState(null);
  const [form, setForm] = useState({ title: '', exam_id: '', start_time: '', end_time: '' });
  const [errors, setErrors] = useState({});

  const { data: exams = [] } = useQuery({
    queryKey: ['bo-exams-all', role],
    queryFn: boApi.listAllExams,
  });

  const { data, isLoading } = useQuery({
    queryKey: ['exam-sessions', role, q, page, perPage],
    queryFn: () => boApi.listSessions({ q, page, per_page: perPage }),
  });

  const saveMutation = useMutation({
    mutationFn: () => {
      const payload = { ...form, exam_id: Number(form.exam_id) };
      return editing ? boApi.updateSession(editing.id, payload) : boApi.createSession(payload);
    },
    onSuccess: (res) => {
      toast.success(res.message || 'Sesi ujian disimpan.');
      queryClient.invalidateQueries({ queryKey: ['exam-sessions'] });
      closeModal();
    },
    onError: (err) => {
      if (err.response?.data?.errors) {
        setErrors(err.response.data.errors);
      } else {
        toast.error(err.response?.data?.message || 'Gagal menyimpan sesi.');
      }
    },
  });

  const deleteMutation = useMutation({
    mutationFn: (id) => boApi.deleteSession(id),
    onSuccess: (res) => {
      toast.success(res.message || 'Sesi dihapus.');
      queryClient.invalidateQueries({ queryKey: ['exam-sessions'] });
    },
    onError: (err) => toast.error(err.response?.data?.message || 'Gagal menghapus.'),
  });

  const refreshMutation = useMutation({
    mutationFn: (id) => boApi.refreshSessionToken(id),
    onSuccess: (res) => {
      toast.success(res.message || 'Token diperbarui.');
      queryClient.invalidateQueries({ queryKey: ['exam-sessions'] });
    },
    onError: (err) => toast.error(err.response?.data?.message || 'Gagal refresh token.'),
  });

  const openCreate = () => {
    setEditing(null);
    setForm({
      title: '',
      exam_id: exams[0]?.id ? String(exams[0].id) : '',
      start_time: '',
      end_time: '',
    });
    setErrors({});
    setModalOpen(true);
  };

  const openEdit = (item) => {
    setEditing(item);
    setForm({
      title: item.title,
      exam_id: String(item.exam_id),
      start_time: toInputDateTime(item.start_time),
      end_time: toInputDateTime(item.end_time),
    });
    setErrors({});
    setModalOpen(true);
  };

  const closeModal = () => {
    setModalOpen(false);
    setEditing(null);
    setErrors({});
  };

  const getStatusBadge = (s) => {
    const now = Date.now();
    const start = new Date(s.start_time).getTime();
    const end = new Date(s.end_time).getTime();
    if (now < start) {
      return <span className="px-2 py-0.5 rounded-full text-xs font-semibold bg-surface-100 text-surface-600">Akan Datang</span>;
    }
    if (now >= start && now <= end) {
      return <span className="px-2 py-0.5 rounded-full text-xs font-semibold bg-success-100 text-success-700">Berlangsung</span>;
    }
    return <span className="px-2 py-0.5 rounded-full text-xs font-semibold bg-danger-50 text-danger-700">Selesai</span>;
  };

  const items = data?.data || [];
  const meta = data?.meta;

  return (
    <AdminLayout title="Sesi Ujian & Token">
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
                placeholder="Cari sesi atau judul ujian..."
                className="form-input pl-9 py-2"
              />
            </div>
            <select
              value={perPage}
              onChange={(e) => {
                setPerPage(Number(e.target.value));
                setPage(1);
              }}
              className="form-select w-20 py-2"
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
            Buat Sesi
          </button>
        </div>

        <div className="overflow-x-auto">
          <table className="w-full text-left text-sm">
            <thead className="bg-surface-50 text-surface-600 border-b border-surface-200">
              <tr>
                <th className="px-4 py-3 font-semibold">Sesi & Paket Ujian</th>
                <th className="px-4 py-3 font-semibold">Token</th>
                <th className="px-4 py-3 font-semibold">Jadwal</th>
                <th className="px-4 py-3 font-semibold">Peserta</th>
                <th className="px-4 py-3 font-semibold">Status</th>
                <th className="px-4 py-3 font-semibold text-right w-40">Aksi</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-surface-100">
              {isLoading ? (
                <tr>
                  <td colSpan={6} className="px-4 py-8 text-center text-surface-400">
                    Memuat sesi ujian...
                  </td>
                </tr>
              ) : items.length === 0 ? (
                <tr>
                  <td colSpan={6} className="px-4 py-8 text-center text-surface-400">
                    Belum ada sesi ujian.
                  </td>
                </tr>
              ) : (
                items.map((item) => (
                  <tr key={item.id} className="hover:bg-surface-50/60">
                    <td className="px-4 py-3">
                      <div className="font-semibold text-surface-900">{item.title}</div>
                      <div className="text-xs text-surface-500">
                        {item.exam?.title} • {item.exam?.lesson?.title}
                      </div>
                    </td>
                    <td className="px-4 py-3">
                      <div className="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-primary-50 border border-primary-200">
                        <span className="font-mono font-bold tracking-widest text-primary-800">
                          {item.token}
                        </span>
                        <button
                          type="button"
                          onClick={() => {
                            navigator.clipboard?.writeText(item.token);
                            toast.success('Token disalin!');
                          }}
                          className="text-primary-600 hover:text-primary-900"
                          title="Salin token"
                        >
                          <ClipboardIcon className="w-4 h-4" />
                        </button>
                        <button
                          type="button"
                          onClick={() => refreshMutation.mutate(item.id)}
                          className="text-primary-600 hover:text-primary-900"
                          title="Generate token baru"
                        >
                          <ArrowPathIcon className="w-4 h-4" />
                        </button>
                      </div>
                    </td>
                    <td className="px-4 py-3 text-xs text-surface-600">
                      <div>Mulai: {formatDateTime(item.start_time)}</div>
                      <div>Selesai: {formatDateTime(item.end_time)}</div>
                    </td>
                    <td className="px-4 py-3">
                      <Link
                        to={`${basePath}/sessions/${item.id}/enroll`}
                        className="inline-flex items-center gap-1 text-xs font-semibold text-accent-700 hover:underline"
                      >
                        <UsersIcon className="w-4 h-4" />
                        {item.exam_groups_count} Peserta
                      </Link>
                    </td>
                    <td className="px-4 py-3">{getStatusBadge(item)}</td>
                    <td className="px-4 py-3 text-right space-x-1">
                      <button
                        type="button"
                        onClick={() => openEdit(item)}
                        className="btn btn-outline btn-sm px-2.5"
                      >
                        <PencilSquareIcon className="w-4 h-4 text-primary-600" />
                      </button>
                      <button
                        type="button"
                        onClick={() => {
                          if (confirm(`Hapus sesi "${item.title}"?`)) {
                            deleteMutation.mutate(item.id);
                          }
                        }}
                        className="btn btn-outline btn-sm px-2.5"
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

      <Modal open={modalOpen} onClose={closeModal} title={editing ? 'Edit Sesi Ujian' : 'Buat Sesi Ujian'}>
        <form
          onSubmit={(e) => {
            e.preventDefault();
            saveMutation.mutate();
          }}
          className="space-y-4"
        >
          <div>
            <label className="block text-sm font-medium text-surface-700 mb-1">Nama Sesi</label>
            <input
              type="text"
              className="form-input"
              value={form.title}
              onChange={(e) => setForm({ ...form, title: e.target.value })}
              placeholder="Contoh: Sesi 1 (Pagi)"
              required
            />
            {errors.title && <p className="text-xs text-danger-600 mt-1">{errors.title}</p>}
          </div>

          <div>
            <label className="block text-sm font-medium text-surface-700 mb-1">Paket Ujian</label>
            <select
              className="form-select"
              value={form.exam_id}
              onChange={(e) => setForm({ ...form, exam_id: e.target.value })}
              required
            >
              <option value="">Pilih Ujian</option>
              {exams.map((ex) => (
                <option key={ex.id} value={ex.id}>
                  {ex.title} ({ex.lesson?.title})
                </option>
              ))}
            </select>
            {errors.exam_id && <p className="text-xs text-danger-600 mt-1">{errors.exam_id}</p>}
          </div>

          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <div>
              <label className="block text-sm font-medium text-surface-700 mb-1">Waktu Mulai</label>
              <input
                type="datetime-local"
                className="form-input"
                value={form.start_time}
                onChange={(e) => setForm({ ...form, start_time: e.target.value })}
                required
              />
              {errors.start_time && <p className="text-xs text-danger-600 mt-1">{errors.start_time}</p>}
            </div>

            <div>
              <label className="block text-sm font-medium text-surface-700 mb-1">Waktu Selesai</label>
              <input
                type="datetime-local"
                className="form-input"
                value={form.end_time}
                onChange={(e) => setForm({ ...form, end_time: e.target.value })}
                required
              />
              {errors.end_time && <p className="text-xs text-danger-600 mt-1">{errors.end_time}</p>}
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
    </AdminLayout>
  );
}
