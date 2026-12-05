import { useMemo, useState } from 'react';
import { Link } from 'react-router-dom';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  PlusIcon,
  PencilSquareIcon,
  TrashIcon,
  MagnifyingGlassIcon,
  EyeIcon,
} from '@heroicons/react/24/outline';
import { toast } from 'sonner';
import AdminLayout from '../../components/layout/AdminLayout';
import Modal from '../../components/common/Modal';
import Pagination from '../../components/common/Pagination';
import { createBackofficeApi } from '../../api/endpoints';
import { useAuthStore } from '../../stores/useAuthStore';

const DEFAULT_WEIGHTS = {
  pg: 15,
  pg_kompleks: 20,
  benar_salah: 10,
  menjodohkan: 15,
  isian: 15,
  uraian: 25,
};

export default function ExamsPage() {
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
  const [errors, setErrors] = useState({});

  const [form, setForm] = useState({
    title: '',
    lesson_id: '',
    classroom_ids: [],
    duration: 60,
    description: '',
    random_question: 'Y',
    random_answer: 'Y',
    show_answer: 'N',
    question_weights: { ...DEFAULT_WEIGHTS },
  });

  const { data: lessons = [] } = useQuery({
    queryKey: ['bo-lessons', role],
    queryFn: boApi.listLessonsForSelect,
  });

  const { data: classrooms = [] } = useQuery({
    queryKey: ['bo-classrooms', role],
    queryFn: boApi.listClassroomsForSelect,
  });

  const { data, isLoading } = useQuery({
    queryKey: ['exams', role, q, page, perPage],
    queryFn: () => boApi.listExams({ q, page, per_page: perPage }),
  });

  const saveMutation = useMutation({
    mutationFn: () => {
      const payload = {
        ...form,
        lesson_id: Number(form.lesson_id),
        duration: Number(form.duration),
      };
      return editing ? boApi.updateExam(editing.id, payload) : boApi.createExam(payload);
    },
    onSuccess: (res) => {
      toast.success(res.message || 'Ujian berhasil disimpan.');
      queryClient.invalidateQueries({ queryKey: ['exams'] });
      closeModal();
    },
    onError: (err) => {
      if (err.response?.data?.errors) {
        setErrors(err.response.data.errors);
      } else {
        toast.error(err.response?.data?.message || 'Gagal menyimpan ujian.');
      }
    },
  });

  const deleteMutation = useMutation({
    mutationFn: (id) => boApi.deleteExam(id),
    onSuccess: (res) => {
      toast.success(res.message || 'Ujian dihapus.');
      queryClient.invalidateQueries({ queryKey: ['exams'] });
    },
    onError: (err) => toast.error(err.response?.data?.message || 'Gagal menghapus.'),
  });

  const openCreate = () => {
    setEditing(null);
    setForm({
      title: '',
      lesson_id: lessons[0]?.id ? String(lessons[0].id) : '',
      classroom_ids: [],
      duration: 60,
      description: '',
      random_question: 'Y',
      random_answer: 'Y',
      show_answer: 'N',
      question_weights: { ...DEFAULT_WEIGHTS },
    });
    setErrors({});
    setModalOpen(true);
  };

  const openEdit = (item) => {
    setEditing(item);
    setForm({
      title: item.title,
      lesson_id: String(item.lesson_id),
      classroom_ids: (item.classrooms || []).map((c) => c.id),
      duration: item.duration,
      description: item.description,
      random_question: item.random_question || 'Y',
      random_answer: item.random_answer || 'Y',
      show_answer: item.show_answer || 'N',
      question_weights: { ...DEFAULT_WEIGHTS, ...(item.question_weights || {}) },
    });
    setErrors({});
    setModalOpen(true);
  };

  const closeModal = () => {
    setModalOpen(false);
    setEditing(null);
    setErrors({});
  };

  const toggleClassroom = (id) => {
    setForm((prev) => ({
      ...prev,
      classroom_ids: prev.classroom_ids.includes(id)
        ? prev.classroom_ids.filter((x) => x !== id)
        : [...prev.classroom_ids, id],
    }));
  };

  const totalWeight = Object.values(form.question_weights).reduce((acc, v) => acc + (Number(v) || 0), 0);

  const items = data?.data || [];
  const meta = data?.meta;

  return (
    <AdminLayout title="Paket Ujian">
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
                placeholder="Cari judul ujian..."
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
            Buat Ujian
          </button>
        </div>

        <div className="overflow-x-auto">
          <table className="w-full text-left text-sm">
            <thead className="bg-surface-50 text-surface-600 border-b border-surface-200">
              <tr>
                <th className="px-4 py-3 font-semibold">Judul Ujian</th>
                <th className="px-4 py-3 font-semibold">Mapel</th>
                <th className="px-4 py-3 font-semibold">Kelas</th>
                <th className="px-4 py-3 font-semibold">Jumlah Soal</th>
                <th className="px-4 py-3 font-semibold">Durasi</th>
                <th className="px-4 py-3 font-semibold text-right w-40">Aksi</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-surface-100">
              {isLoading ? (
                <tr>
                  <td colSpan={6} className="px-4 py-8 text-center text-surface-400">
                    Memuat data ujian...
                  </td>
                </tr>
              ) : items.length === 0 ? (
                <tr>
                  <td colSpan={6} className="px-4 py-8 text-center text-surface-400">
                    Belum ada paket ujian.
                  </td>
                </tr>
              ) : (
                items.map((item) => (
                  <tr key={item.id} className="hover:bg-surface-50/60">
                    <td className="px-4 py-3 font-semibold text-surface-900">{item.title}</td>
                    <td className="px-4 py-3 text-surface-700">{item.lesson?.title || '-'}</td>
                    <td className="px-4 py-3">
                      <div className="flex flex-wrap gap-1">
                        {(item.classrooms || []).map((c) => (
                          <span
                            key={c.id}
                            className="px-2 py-0.5 rounded-full text-xs font-medium bg-surface-100 text-surface-700"
                          >
                            {c.title}
                          </span>
                        ))}
                      </div>
                    </td>
                    <td className="px-4 py-3">
                      <span className="inline-flex px-2.5 py-0.5 rounded-full text-xs font-semibold bg-primary-50 text-primary-700">
                        {item.questions_count} Soal
                      </span>
                    </td>
                    <td className="px-4 py-3 text-surface-600">{item.duration} Menit</td>
                    <td className="px-4 py-3 text-right space-x-1">
                      <Link
                        to={`${basePath}/exams/${item.id}`}
                        className="btn btn-outline btn-sm px-2.5"
                        title="Kelola Soal Ujian"
                      >
                        <EyeIcon className="w-4 h-4 text-accent-600" />
                      </Link>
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
                          if (confirm(`Hapus ujian "${item.title}"?`)) {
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

      <Modal
        open={modalOpen}
        onClose={closeModal}
        title={editing ? 'Edit Paket Ujian' : 'Buat Paket Ujian'}
        maxWidth="max-w-2xl"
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
              <label className="block text-sm font-medium text-surface-700 mb-1">Judul Ujian</label>
              <input
                type="text"
                className="form-input"
                value={form.title}
                onChange={(e) => setForm({ ...form, title: e.target.value })}
                required
              />
              {errors.title && <p className="text-xs text-danger-600 mt-1">{errors.title}</p>}
            </div>

            <div>
              <label className="block text-sm font-medium text-surface-700 mb-1">Mata Pelajaran</label>
              <select
                className="form-select"
                value={form.lesson_id}
                onChange={(e) => setForm({ ...form, lesson_id: e.target.value })}
                required
              >
                <option value="">Pilih Mapel</option>
                {lessons.map((l) => (
                  <option key={l.id} value={l.id}>
                    {l.title}
                  </option>
                ))}
              </select>
              {errors.lesson_id && <p className="text-xs text-danger-600 mt-1">{errors.lesson_id}</p>}
            </div>
          </div>

          <div className="grid grid-cols-1 sm:grid-cols-4 gap-3">
            <div>
              <label className="block text-sm font-medium text-surface-700 mb-1">Durasi (Menit)</label>
              <input
                type="number"
                min={1}
                className="form-input"
                value={form.duration}
                onChange={(e) => setForm({ ...form, duration: e.target.value })}
                required
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-surface-700 mb-1">Acak Soal</label>
              <select
                className="form-select"
                value={form.random_question}
                onChange={(e) => setForm({ ...form, random_question: e.target.value })}
              >
                <option value="Y">Ya</option>
                <option value="N">Tidak</option>
              </select>
            </div>
            <div>
              <label className="block text-sm font-medium text-surface-700 mb-1">Acak Opsi</label>
              <select
                className="form-select"
                value={form.random_answer}
                onChange={(e) => setForm({ ...form, random_answer: e.target.value })}
              >
                <option value="Y">Ya</option>
                <option value="N">Tidak</option>
              </select>
            </div>
            <div>
              <label className="block text-sm font-medium text-surface-700 mb-1">Tampil Hasil</label>
              <select
                className="form-select"
                value={form.show_answer}
                onChange={(e) => setForm({ ...form, show_answer: e.target.value })}
              >
                <option value="Y">Ya</option>
                <option value="N">Tidak</option>
              </select>
            </div>
          </div>

          <div>
            <label className="block text-sm font-medium text-surface-700 mb-1">Kelas Peserta</label>
            <div className="grid grid-cols-2 sm:grid-cols-3 gap-2 p-3 rounded-xl border border-surface-200 bg-surface-50 max-h-32 overflow-y-auto">
              {classrooms.map((c) => (
                <label key={c.id} className="flex items-center gap-2 text-sm cursor-pointer">
                  <input
                    type="checkbox"
                    checked={form.classroom_ids.includes(c.id)}
                    onChange={() => toggleClassroom(c.id)}
                  />
                  <span>{c.title}</span>
                </label>
              ))}
            </div>
            {errors.classroom_ids && <p className="text-xs text-danger-600 mt-1">{errors.classroom_ids}</p>}
          </div>

          <div>
            <label className="block text-sm font-medium text-surface-700 mb-1">Deskripsi Ujian</label>
            <textarea
              rows={3}
              className="form-input"
              value={form.description}
              onChange={(e) => setForm({ ...form, description: e.target.value })}
              required
            />
          </div>

          <div className="border-t border-surface-200 pt-3">
            <div className="flex items-center justify-between mb-2">
              <span className="text-sm font-bold text-surface-900">Bobot Nilai per Tipe Soal (%)</span>
              <span
                className={`text-xs font-bold ${
                  Math.abs(totalWeight - 100) < 0.01 ? 'text-success-600' : 'text-warning-600'
                }`}
              >
                Total: {totalWeight}%
              </span>
            </div>
            <div className="grid grid-cols-2 sm:grid-cols-3 gap-2 text-xs">
              {[
                ['pg', 'PG'],
                ['pg_kompleks', 'PG Kompleks'],
                ['benar_salah', 'Benar/Salah'],
                ['menjodohkan', 'Menjodohkan'],
                ['isian', 'Isian'],
                ['uraian', 'Uraian'],
              ].map(([key, label]) => (
                <div key={key}>
                  <label className="block text-surface-600 mb-1">{label}</label>
                  <input
                    type="number"
                    min={0}
                    max={100}
                    className="form-input py-1.5"
                    value={form.question_weights[key] ?? 0}
                    onChange={(e) =>
                      setForm({
                        ...form,
                        question_weights: {
                          ...form.question_weights,
                          [key]: Number(e.target.value),
                        },
                      })
                    }
                  />
                </div>
              ))}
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
