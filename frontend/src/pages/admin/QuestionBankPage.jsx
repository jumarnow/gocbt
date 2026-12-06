import { useMemo, useState } from 'react';
import { Link } from 'react-router-dom';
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
import RichHtmlMath from '../../components/common/RichHtmlMath';
import { createBackofficeApi } from '../../api/endpoints';
import { useAuthStore } from '../../stores/useAuthStore';

const TYPE_LABELS = {
  pg: 'Pilihan Ganda',
  pg_kompleks: 'PG Kompleks',
  benar_salah: 'Benar / Salah',
  menjodohkan: 'Menjodohkan',
  isian: 'Isian',
  uraian: 'Uraian',
};

export default function QuestionBankPage() {
  const { user } = useAuthStore();
  const role = user?.role || 'admin';
  const basePath = role === 'guru' ? '/guru' : '/admin';
  const boApi = useMemo(() => createBackofficeApi(role), [role]);
  const queryClient = useQueryClient();

  const [q, setQ] = useState('');
  const [lessonId, setLessonId] = useState('');
  const [classroomId, setClassroomId] = useState('');
  const [typeFilter, setTypeFilter] = useState('');
  const [page, setPage] = useState(1);
  const [perPage, setPerPage] = useState(20);
  const [selectedIds, setSelectedIds] = useState([]);

  const [importMode, setImportMode] = useState(null); // null | 'excel' | 'word'
  const [importFile, setImportFile] = useState(null);
  const [importResult, setImportResult] = useState(null);

  const { data: lessons = [] } = useQuery({
    queryKey: ['bo-lessons', role],
    queryFn: boApi.listLessonsForSelect,
  });

  const { data: classrooms = [] } = useQuery({
    queryKey: ['bo-classrooms', role],
    queryFn: boApi.listClassroomsForSelect,
  });

  const { data, isLoading } = useQuery({
    queryKey: ['questions', role, q, lessonId, classroomId, typeFilter, page, perPage],
    queryFn: () =>
      boApi.listQuestions({
        q,
        lesson_id: lessonId || undefined,
        classroom_id: classroomId || undefined,
        type: typeFilter || undefined,
        page,
        per_page: perPage,
      }),
  });

  const deleteMutation = useMutation({
    mutationFn: (id) => boApi.deleteQuestion(id),
    onSuccess: (res) => {
      toast.success(res.message || 'Soal dihapus.');
      queryClient.invalidateQueries({ queryKey: ['questions'] });
    },
    onError: (err) => toast.error(err.response?.data?.message || 'Gagal menghapus soal.'),
  });

  const bulkDeleteMutation = useMutation({
    mutationFn: (ids) => boApi.bulkDeleteQuestions(ids),
    onSuccess: (res) => {
      toast.success(res.message || 'Soal terpilih dihapus.');
      setSelectedIds([]);
      queryClient.invalidateQueries({ queryKey: ['questions'] });
    },
    onError: (err) => toast.error(err.response?.data?.message || 'Gagal menghapus soal.'),
  });

  const importMutation = useMutation({
    mutationFn: () =>
      importMode === 'word'
        ? boApi.importQuestionsWord(importFile)
        : boApi.importQuestionsExcel(importFile),
    onSuccess: (res) => {
      setImportResult(res.data);
      toast.success(res.message || 'Import selesai.');
      queryClient.invalidateQueries({ queryKey: ['questions'] });
    },
    onError: (err) => toast.error(err.response?.data?.message || 'Import gagal.'),
  });

  const downloadTemplate = async (kind) => {
    try {
      const blob =
        kind === 'word'
          ? await boApi.exportQuestionWordFormat()
          : await boApi.exportQuestionExcelFormat();
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = kind === 'word' ? 'format-import-soal.docx' : 'format-import-bank-soal.xlsx';
      a.click();
      URL.revokeObjectURL(url);
    } catch {
      toast.error('Gagal mengunduh template.');
    }
  };

  const items = data?.data || [];
  const meta = data?.meta;

  const allChecked = items.length > 0 && items.every((it) => selectedIds.includes(it.id));
  const toggleAll = () => {
    if (allChecked) {
      setSelectedIds([]);
    } else {
      setSelectedIds(items.map((it) => it.id));
    }
  };
  const toggleOne = (id) => {
    setSelectedIds((prev) => (prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id]));
  };

  return (
    <AdminLayout title="Bank Soal">
      <div className="card overflow-hidden">
        <div className="p-4 border-b border-surface-200 bg-surface-50/40 space-y-3">
          {/* Row 1: Search & Actions */}
          <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3">
            <div className="flex items-center gap-2 flex-1 min-w-0">
              <div className="relative w-full sm:max-w-sm">
                <MagnifyingGlassIcon className="w-4 h-4 text-surface-400 absolute left-3 top-1/2 -translate-y-1/2" />
                <input
                  type="text"
                  value={q}
                  onChange={(e) => {
                    setQ(e.target.value);
                    setPage(1);
                  }}
                  placeholder="Cari teks soal..."
                  className="form-input pl-9 py-2"
                />
              </div>

              {(q || lessonId || classroomId || typeFilter) && (
                <button
                  type="button"
                  onClick={() => {
                    setQ('');
                    setLessonId('');
                    setClassroomId('');
                    setTypeFilter('');
                    setPage(1);
                  }}
                  className="text-xs font-medium text-primary-600 hover:text-primary-700 whitespace-nowrap cursor-pointer px-2 py-1 rounded-md hover:bg-primary-50 transition-colors"
                >
                  Reset Filter
                </button>
              )}
            </div>

            <div className="flex flex-wrap items-center gap-2 shrink-0">
              {selectedIds.length > 0 && (
                <button
                  type="button"
                  onClick={() => {
                    if (confirm(`Hapus ${selectedIds.length} soal terpilih?`)) {
                      bulkDeleteMutation.mutate(selectedIds);
                    }
                  }}
                  className="btn btn-danger btn-sm"
                >
                  <TrashIcon className="w-4 h-4" />
                  Hapus ({selectedIds.length})
                </button>
              )}

              <button
                type="button"
                onClick={() => {
                  setImportFile(null);
                  setImportResult(null);
                  setImportMode('excel');
                }}
                className="btn btn-outline btn-sm"
              >
                <ArrowUpTrayIcon className="w-4 h-4" />
                Import Excel
              </button>

              <button
                type="button"
                onClick={() => {
                  setImportFile(null);
                  setImportResult(null);
                  setImportMode('word');
                }}
                className="btn btn-outline btn-sm"
              >
                <ArrowUpTrayIcon className="w-4 h-4" />
                Import Word
              </button>

              <Link to={`${basePath}/questions/create`} className="btn btn-primary btn-sm">
                <PlusIcon className="w-4 h-4" />
                Tambah Soal
              </Link>
            </div>
          </div>

          {/* Row 2: Filter Grid */}
          <div className="grid grid-cols-2 sm:grid-cols-12 gap-2.5 items-center">
            <select
              value={lessonId}
              onChange={(e) => {
                setLessonId(e.target.value);
                setPage(1);
              }}
              className="form-select col-span-2 sm:col-span-4 py-2"
            >
              <option value="">Semua Mapel</option>
              {lessons.map((l) => (
                <option key={l.id} value={l.id}>
                  {l.title}
                </option>
              ))}
            </select>

            <select
              value={classroomId}
              onChange={(e) => {
                setClassroomId(e.target.value);
                setPage(1);
              }}
              className="form-select col-span-2 sm:col-span-4 py-2"
            >
              <option value="">Semua Kelas</option>
              <option value="general">Umum (Semua Kelas)</option>
              {classrooms.map((c) => (
                <option key={c.id} value={c.id}>
                  {c.title}
                </option>
              ))}
            </select>

            <select
              value={typeFilter}
              onChange={(e) => {
                setTypeFilter(e.target.value);
                setPage(1);
              }}
              className="form-select col-span-1 sm:col-span-2 py-2"
            >
              <option value="">Semua Tipe</option>
              {Object.entries(TYPE_LABELS).map(([k, label]) => (
                <option key={k} value={k}>
                  {label}
                </option>
              ))}
            </select>

            <select
              value={perPage}
              onChange={(e) => {
                setPerPage(Number(e.target.value));
                setPage(1);
              }}
              className="form-select col-span-1 sm:col-span-2 py-2"
            >
              {[20, 25, 50, 100].map((n) => (
                <option key={n} value={n}>
                  {n} / hal
                </option>
              ))}
            </select>
          </div>
        </div>

        <div className="overflow-x-auto">
          <table className="w-full text-left text-sm">
            <thead className="bg-surface-50 text-surface-600 border-b border-surface-200">
              <tr>
                <th className="px-4 py-3 w-10">
                  <input type="checkbox" checked={allChecked} onChange={toggleAll} />
                </th>
                <th className="px-4 py-3 font-semibold">Soal</th>
                <th className="px-4 py-3 font-semibold w-40">Mapel / Kelas</th>
                <th className="px-4 py-3 font-semibold w-36">Tipe & Level</th>
                <th className="px-4 py-3 font-semibold text-right w-28">Aksi</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-surface-100">
              {isLoading ? (
                <tr>
                  <td colSpan={5} className="px-4 py-8 text-center text-surface-400">
                    Memuat bank soal...
                  </td>
                </tr>
              ) : items.length === 0 ? (
                <tr>
                  <td colSpan={5} className="px-4 py-8 text-center text-surface-400">
                    Belum ada soal sesuai filter.
                  </td>
                </tr>
              ) : (
                items.map((item) => (
                  <tr key={item.id} className="hover:bg-surface-50/60 align-top">
                    <td className="px-4 py-3">
                      <input
                        type="checkbox"
                        checked={selectedIds.includes(item.id)}
                        onChange={() => toggleOne(item.id)}
                      />
                    </td>
                    <td className="px-4 py-3">
                      <RichHtmlMath html={item.question} className="line-clamp-3 text-surface-800" />
                      {item.image && (
                        <img
                          src={`/storage/questions/${item.image}`}
                          alt="soal"
                          className="mt-2 h-14 rounded border border-surface-200 object-contain"
                        />
                      )}
                      {item.kompetensi && (
                        <span className="inline-block mt-1 text-[11px] text-surface-500">
                          KD: {item.kompetensi}
                        </span>
                      )}
                    </td>
                    <td className="px-4 py-3 text-xs">
                      <div className="font-semibold text-surface-900">{item.lesson?.title || '-'}</div>
                      <div className="text-surface-500 mt-0.5">{item.classroom?.title || 'Umum'}</div>
                    </td>
                    <td className="px-4 py-3 text-xs space-y-1">
                      <span className="inline-flex px-2 py-0.5 rounded-full font-semibold bg-primary-50 text-primary-700 border border-primary-200">
                        {TYPE_LABELS[item.type] || item.type}
                      </span>
                      {item.difficulty && (
                        <div className="text-surface-500 capitalize">{item.difficulty}</div>
                      )}
                    </td>
                    <td className="px-4 py-3 text-right space-x-1">
                      <Link
                        to={`${basePath}/questions/${item.id}/edit`}
                        className="btn btn-outline btn-sm px-2"
                      >
                        <PencilSquareIcon className="w-4 h-4 text-primary-600" />
                      </Link>
                      <button
                        type="button"
                        onClick={() => {
                          if (confirm('Hapus soal ini?')) deleteMutation.mutate(item.id);
                        }}
                        className="btn btn-outline btn-sm px-2"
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

      {/* Import Excel / Word Modal */}
      <Modal
        open={Boolean(importMode)}
        onClose={() => setImportMode(null)}
        title={importMode === 'word' ? 'Import Soal dari Word (.docx)' : 'Import Soal dari Excel (.xlsx)'}
        maxWidth="max-w-xl"
      >
        <div className="space-y-4">
          <div className="p-4 rounded-xl bg-surface-50 border border-surface-200 flex items-center justify-between gap-3">
            <div>
              <p className="text-sm font-semibold text-surface-800">
                {importMode === 'word' ? 'Template Tabel Word (.docx)' : 'Template Excel Bank Soal (.xlsx)'}
              </p>
              <p className="text-xs text-surface-500">
                {importMode === 'word'
                  ? 'Mendukung rumus Equation (OMML → LaTeX) dan gambar di dalam sel tabel.'
                  : 'Mendukung 6 tipe soal (baris data dimulai dari baris ke-4).'}
              </p>
            </div>
            <button
              type="button"
              onClick={() => downloadTemplate(importMode)}
              className="btn btn-outline btn-sm shrink-0"
            >
              <ArrowDownTrayIcon className="w-4 h-4" />
              Download Format
            </button>
          </div>

          <form
            onSubmit={(e) => {
              e.preventDefault();
              if (!importFile) {
                toast.error('Pilih file terlebih dahulu.');
                return;
              }
              importMutation.mutate();
            }}
            className="space-y-4"
          >
            <input
              type="file"
              accept={importMode === 'word' ? '.docx' : '.xlsx'}
              onChange={(e) => setImportFile(e.target.files?.[0] || null)}
              className="block w-full text-sm text-surface-600 file:mr-4 file:py-2 file:px-4 file:rounded-lg file:border-0 file:text-sm file:font-semibold file:bg-primary-50 file:text-primary-700 hover:file:bg-primary-100"
            />

            {importResult && (
              <div className="p-4 rounded-xl border border-surface-200 bg-surface-50 space-y-2 text-sm">
                <p className="font-semibold text-surface-900">
                  Berhasil diimport: <span className="text-success-600">{importResult.imported}</span> soal
                </p>
                {importResult.errors?.length > 0 && (
                  <ul className="list-disc list-inside text-xs text-danger-700 max-h-40 overflow-y-auto space-y-0.5">
                    {importResult.errors.map((err, i) => (
                      <li key={i}>{err}</li>
                    ))}
                  </ul>
                )}
              </div>
            )}

            <div className="flex justify-end gap-2">
              <button type="button" onClick={() => setImportMode(null)} className="btn btn-outline">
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
