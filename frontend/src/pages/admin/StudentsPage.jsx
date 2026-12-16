import { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  PlusIcon,
  PencilSquareIcon,
  TrashIcon,
  MagnifyingGlassIcon,
  ArrowUpTrayIcon,
  ArrowDownTrayIcon,
} from '@heroicons/react/24/outline';
import { toast } from 'sonner';
import AdminLayout from '../../components/layout/AdminLayout';
import Modal from '../../components/common/Modal';
import Pagination from '../../components/common/Pagination';
import { adminApi, authApi } from '../../api/endpoints';

export default function StudentsPage() {
  const queryClient = useQueryClient();

  const [q, setQ] = useState('');
  const [classroomFilter, setClassroomFilter] = useState('');
  const [page, setPage] = useState(1);
  const [perPage, setPerPage] = useState(20);

  const [modalOpen, setModalOpen] = useState(false);
  const [importOpen, setImportOpen] = useState(false);
  const [editing, setEditing] = useState(null);
  const [form, setForm] = useState({
    name: '',
    nisn: '',
    gender: 'L',
    classroom_id: '',
    password: '',
    password_confirmation: '',
  });
  const [errors, setErrors] = useState({});

  const [importFile, setImportFile] = useState(null);
  const [importResult, setImportResult] = useState(null);

  const { data: license } = useQuery({
    queryKey: ['license'],
    queryFn: authApi.getLicense,
  });

  const { data: classrooms = [] } = useQuery({
    queryKey: ['classrooms-all'],
    queryFn: adminApi.listAllClassrooms,
  });

  const { data, isLoading } = useQuery({
    queryKey: ['students', q, classroomFilter, page, perPage],
    queryFn: () =>
      adminApi.listStudents({
        q,
        classroom_id: classroomFilter || undefined,
        page,
        per_page: perPage,
      }),
  });

  const saveMutation = useMutation({
    mutationFn: () => {
      const payload = { ...form, classroom_id: Number(form.classroom_id) };
      return editing ? adminApi.updateStudent(editing.id, payload) : adminApi.createStudent(payload);
    },
    onSuccess: (res) => {
      toast.success(res.message || 'Data siswa disimpan.');
      queryClient.invalidateQueries({ queryKey: ['students'] });
      queryClient.invalidateQueries({ queryKey: ['license'] });
      closeModal();
    },
    onError: (err) => {
      if (err.response?.data?.errors) {
        setErrors(err.response.data.errors);
      } else {
        toast.error(err.response?.data?.message || 'Gagal menyimpan siswa.');
      }
    },
  });

  const deleteMutation = useMutation({
    mutationFn: (id) => adminApi.deleteStudent(id),
    onSuccess: (res) => {
      toast.success(res.message || 'Siswa dihapus.');
      queryClient.invalidateQueries({ queryKey: ['students'] });
      queryClient.invalidateQueries({ queryKey: ['license'] });
    },
    onError: (err) => toast.error(err.response?.data?.message || 'Gagal menghapus.'),
  });

  const importMutation = useMutation({
    mutationFn: () => adminApi.importStudents(importFile),
    onSuccess: (res) => {
      setImportResult(res.data);
      toast.success(res.message || 'Import selesai.');
      queryClient.invalidateQueries({ queryKey: ['students'] });
      queryClient.invalidateQueries({ queryKey: ['license'] });
    },
    onError: (err) => {
      toast.error(err.response?.data?.message || 'Gagal mengimport file.');
    },
  });

  const downloadFormat = async () => {
    try {
      const blob = await adminApi.exportStudentFormat();
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = 'format-import-siswa.xlsx';
      a.click();
      URL.revokeObjectURL(url);
    } catch {
      toast.error('Gagal mengunduh format Excel.');
    }
  };

  const openCreate = () => {
    setEditing(null);
    setForm({
      name: '',
      nisn: '',
      gender: 'L',
      classroom_id: classrooms[0]?.id ? String(classrooms[0].id) : '',
      password: '',
      password_confirmation: '',
    });
    setErrors({});
    setModalOpen(true);
  };

  const openEdit = (item) => {
    setEditing(item);
    setForm({
      name: item.name,
      nisn: item.nisn,
      gender: item.gender,
      classroom_id: String(item.classroom_id),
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
  const quotaReached = Boolean(license?.is_student_limit_reached);

  return (
    <AdminLayout title="Manajemen Peserta / Siswa">
      {license?.max_students && (
        <div
          className={`mb-4 rounded-xl px-4 py-3 text-sm font-medium border ${
            quotaReached
              ? 'bg-danger-50 text-danger-700 border-danger-200'
              : 'bg-primary-50 text-primary-700 border-primary-200'
          }`}
        >
          Kuota Peserta: <strong>{license.current_students}</strong> / {license.max_students} siswa terdaftar.
          {quotaReached && ' Kuota penuh — tidak dapat menambah peserta baru.'}
        </div>
      )}

      <div className="card overflow-hidden">
        <div className="p-4 border-b border-surface-200 flex flex-col lg:flex-row gap-3 justify-between items-stretch lg:items-center">
          <div className="flex flex-wrap items-center gap-2 flex-1">
            <div className="relative flex-1 min-w-[200px] max-w-xs">
              <MagnifyingGlassIcon className="w-4 h-4 text-surface-400 absolute left-3 top-1/2 -translate-y-1/2" />
              <input
                type="text"
                value={q}
                onChange={(e) => {
                  setQ(e.target.value);
                  setPage(1);
                }}
                placeholder="Cari nama atau NISN..."
                className="form-input pl-9 py-2"
              />
            </div>

            <select
              value={classroomFilter}
              onChange={(e) => {
                setClassroomFilter(e.target.value);
                setPage(1);
              }}
              className="form-select w-44 py-2"
            >
              <option value="">Semua Kelas</option>
              {classrooms.map((c) => (
                <option key={c.id} value={c.id}>
                  {c.title}
                </option>
              ))}
            </select>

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

          <div className="flex flex-wrap items-center gap-2">
            <button
              type="button"
              disabled={quotaReached}
              onClick={() => {
                setImportFile(null);
                setImportResult(null);
                setImportOpen(true);
              }}
              className="btn btn-outline"
            >
              <ArrowUpTrayIcon className="w-4 h-4" />
              Import Excel
            </button>

            <button
              type="button"
              disabled={quotaReached}
              onClick={openCreate}
              className="btn btn-primary"
            >
              <PlusIcon className="w-4 h-4" />
              Tambah Siswa
            </button>
          </div>
        </div>

        <div className="overflow-x-auto">
          <table className="w-full text-left text-sm">
            <thead className="bg-surface-50 text-surface-600 border-b border-surface-200">
              <tr>
                <th className="px-4 py-3 font-semibold w-16">No</th>
                <th className="px-4 py-3 font-semibold">NISN</th>
                <th className="px-4 py-3 font-semibold">Nama Lengkap</th>
                <th className="px-4 py-3 font-semibold">L/P</th>
                <th className="px-4 py-3 font-semibold">Kelas</th>
                <th className="px-4 py-3 font-semibold text-right w-36">Aksi</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-surface-100">
              {isLoading ? (
                <tr>
                  <td colSpan={6} className="px-4 py-8 text-center text-surface-400">
                    Memuat data...
                  </td>
                </tr>
              ) : items.length === 0 ? (
                <tr>
                  <td colSpan={6} className="px-4 py-8 text-center text-surface-400">
                    Belum ada data siswa.
                  </td>
                </tr>
              ) : (
                items.map((item, idx) => (
                  <tr key={item.id} className="hover:bg-surface-50/60">
                    <td className="px-4 py-3 text-surface-500">{(page - 1) * perPage + idx + 1}</td>
                    <td className="px-4 py-3 font-mono text-surface-700">{item.nisn}</td>
                    <td className="px-4 py-3 font-semibold text-surface-900">{item.name}</td>
                    <td className="px-4 py-3">
                      <span
                        className={`inline-flex px-2 py-0.5 rounded-full text-xs font-semibold ${
                          item.gender === 'L'
                            ? 'bg-primary-50 text-primary-700'
                            : 'bg-accent-50 text-accent-700'
                        }`}
                      >
                        {item.gender}
                      </span>
                    </td>
                    <td className="px-4 py-3 text-surface-700">{item.classroom?.title || '-'}</td>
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
                          if (confirm(`Hapus siswa "${item.name}"?`)) {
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

      {/* Create / Edit Modal */}
      <Modal open={modalOpen} onClose={closeModal} title={editing ? 'Edit Siswa' : 'Tambah Siswa'}>
        <form
          onSubmit={(e) => {
            e.preventDefault();
            saveMutation.mutate();
          }}
          className="space-y-4"
        >
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <div>
              <label className="block text-sm font-medium text-surface-700 mb-1">NISN</label>
              <input
                type="text"
                className="form-input"
                value={form.nisn}
                onChange={(e) => setForm({ ...form, nisn: e.target.value })}
                required
              />
              {errors.nisn && <p className="text-xs text-danger-600 mt-1">{errors.nisn}</p>}
            </div>

            <div>
              <label className="block text-sm font-medium text-surface-700 mb-1">Jenis Kelamin</label>
              <select
                className="form-select"
                value={form.gender}
                onChange={(e) => setForm({ ...form, gender: e.target.value })}
              >
                <option value="L">Laki-laki (L)</option>
                <option value="P">Perempuan (P)</option>
              </select>
            </div>
          </div>

          <div>
            <label className="block text-sm font-medium text-surface-700 mb-1">Nama Lengkap</label>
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
            <label className="block text-sm font-medium text-surface-700 mb-1">Kelas</label>
            <select
              className="form-select"
              value={form.classroom_id}
              onChange={(e) => setForm({ ...form, classroom_id: e.target.value })}
              required
            >
              <option value="">Pilih Kelas</option>
              {classrooms.map((c) => (
                <option key={c.id} value={c.id}>
                  {c.title}
                </option>
              ))}
            </select>
            {errors.classroom_id && <p className="text-xs text-danger-600 mt-1">{errors.classroom_id}</p>}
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

      {/* Import Excel Modal */}
      <Modal
        open={importOpen}
        onClose={() => setImportOpen(false)}
        title="Import Peserta dari Excel (.xlsx)"
        maxWidth="max-w-xl"
      >
        <div className="space-y-4">
          <div className="p-4 rounded-xl bg-surface-50 border border-surface-200 flex items-center justify-between gap-3">
            <div>
              <p className="text-sm font-semibold text-surface-800">Template Excel Import Siswa</p>
              <p className="text-xs text-surface-500">
                Kolom wajib: nisn, name, password, gender (L/P), classroom.
              </p>
            </div>
            <button type="button" onClick={downloadFormat} className="btn btn-outline btn-sm shrink-0">
              <ArrowDownTrayIcon className="w-4 h-4" />
              Download Format
            </button>
          </div>

          <form
            onSubmit={(e) => {
              e.preventDefault();
              if (!importFile) {
                toast.error('Pilih file .xlsx terlebih dahulu.');
                return;
              }
              importMutation.mutate();
            }}
            className="space-y-4"
          >
            <div>
              <label className="block text-sm font-medium text-surface-700 mb-1">File Excel (.xlsx)</label>
              <input
                type="file"
                accept=".xlsx"
                onChange={(e) => setImportFile(e.target.files?.[0] || null)}
                className="block w-full text-sm text-surface-600 file:mr-4 file:py-2 file:px-4 file:rounded-lg file:border-0 file:text-sm file:font-semibold file:bg-primary-50 file:text-primary-700 hover:file:bg-primary-100"
              />
            </div>

            {importResult && (
              <div className="p-4 rounded-xl border border-surface-200 bg-surface-50 space-y-2 text-sm">
                <p className="font-semibold text-surface-900">
                  Berhasil diimport: <span className="text-success-600">{importResult.rows_imported}</span> siswa
                  {importResult.skipped_limit > 0 && (
                    <span className="text-warning-600"> ({importResult.skipped_limit} dilewati karena kuota)</span>
                  )}
                </p>
                {importResult.errors?.length > 0 && (
                  <ul className="list-disc list-inside text-xs text-danger-700 max-h-36 overflow-y-auto space-y-0.5">
                    {importResult.errors.map((err, i) => (
                      <li key={i}>{err}</li>
                    ))}
                  </ul>
                )}
              </div>
            )}

            <div className="flex justify-end gap-2">
              <button type="button" onClick={() => setImportOpen(false)} className="btn btn-outline">
                Tutup
              </button>
              <button type="submit" disabled={importMutation.isPending} className="btn btn-primary">
                {importMutation.isPending ? 'Mengimport...' : 'Upload & Import'}
              </button>
            </div>
          </form>
        </div>
      </Modal>
    </AdminLayout>
  );
}
