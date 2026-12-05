import { useMemo, useState } from 'react';
import { Link, useParams } from 'react-router-dom';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { ArrowLeftIcon, PlusIcon, SparklesIcon, TrashIcon } from '@heroicons/react/24/outline';
import { toast } from 'sonner';
import AdminLayout from '../../components/layout/AdminLayout';
import Modal from '../../components/common/Modal';
import Pagination from '../../components/common/Pagination';
import RichHtmlMath from '../../components/common/RichHtmlMath';
import { createBackofficeApi } from '../../api/endpoints';
import { useAuthStore } from '../../stores/useAuthStore';

export default function ExamDetailPage() {
  const { id } = useParams();
  const { user } = useAuthStore();
  const role = user?.role || 'admin';
  const basePath = role === 'guru' ? '/guru' : '/admin';
  const boApi = useMemo(() => createBackofficeApi(role), [role]);
  const queryClient = useQueryClient();

  const [page, setPage] = useState(1);
  const [randomOpen, setRandomOpen] = useState(false);
  const [manualOpen, setManualOpen] = useState(false);

  const [questionCount, setQuestionCount] = useState(10);
  const [classroomFilter, setClassroomFilter] = useState('');
  const [includeGeneral, setIncludeGeneral] = useState(true);
  const [selectedQuestionIds, setSelectedQuestionIds] = useState([]);

  const { data, isLoading } = useQuery({
    queryKey: ['exam-detail', role, id, page],
    queryFn: () => boApi.getExam(id, { page, per_page: 10 }),
  });

  const { data: classrooms = [] } = useQuery({
    queryKey: ['bo-classrooms', role],
    queryFn: boApi.listClassroomsForSelect,
  });

  const randomMutation = useMutation({
    mutationFn: () =>
      boApi.assignQuestionsRandom(id, {
        question_count: Number(questionCount),
        classroom_id: classroomFilter,
        include_general: includeGeneral,
      }),
    onSuccess: (res) => {
      toast.success(res.message || 'Soal acak ditambahkan.');
      setRandomOpen(false);
      queryClient.invalidateQueries({ queryKey: ['exam-detail', role, id] });
    },
    onError: (err) => toast.error(err.response?.data?.message || 'Gagal menambahkan soal acak.'),
  });

  const manualMutation = useMutation({
    mutationFn: () => boApi.assignQuestionsManual(id, selectedQuestionIds),
    onSuccess: (res) => {
      toast.success(res.message || 'Soal ditambahkan.');
      setSelectedQuestionIds([]);
      setManualOpen(false);
      queryClient.invalidateQueries({ queryKey: ['exam-detail', role, id] });
    },
    onError: (err) => toast.error(err.response?.data?.message || 'Gagal menambahkan soal.'),
  });

  const removeMutation = useMutation({
    mutationFn: (qId) => boApi.removeExamQuestion(id, qId),
    onSuccess: (res) => {
      toast.success(res.message || 'Soal dilepas dari ujian.');
      queryClient.invalidateQueries({ queryKey: ['exam-detail', role, id] });
    },
    onError: (err) => toast.error(err.response?.data?.message || 'Gagal melepas soal.'),
  });

  const exam = data?.exam;
  const assigned = data?.assigned_questions || [];
  const available = data?.available_questions || [];
  const meta = data
    ? {
        current_page: data.assigned_page,
        per_page: data.assigned_per_page,
        total: data.assigned_total,
        last_page: Math.max(1, Math.ceil(data.assigned_total / data.assigned_per_page)),
      }
    : null;

  return (
    <AdminLayout title={exam ? `Kelola Soal: ${exam.title}` : 'Detail Paket Ujian'}>
      <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
        <Link
          to={`${basePath}/exams`}
          className="inline-flex items-center gap-1.5 text-sm font-medium text-surface-500 hover:text-surface-900"
        >
          <ArrowLeftIcon className="w-4 h-4" />
          Kembali ke Paket Ujian
        </Link>

        <div className="flex gap-2">
          <button
            type="button"
            onClick={() => setRandomOpen(true)}
            className="btn btn-outline btn-sm"
          >
            <SparklesIcon className="w-4 h-4 text-accent-600" />
            Tambah Soal Acak
          </button>
          <button
            type="button"
            onClick={() => {
              setSelectedQuestionIds([]);
              setManualOpen(true);
            }}
            className="btn btn-primary btn-sm"
          >
            <PlusIcon className="w-4 h-4" />
            Pilih Soal Manual ({available.length})
          </button>
        </div>
      </div>

      {exam && (
        <div className="card p-4 mb-6 grid grid-cols-2 sm:grid-cols-4 gap-4 text-sm">
          <div>
            <span className="text-surface-500 block text-xs">Mata Pelajaran</span>
            <span className="font-semibold text-surface-900">{exam.lesson?.title}</span>
          </div>
          <div>
            <span className="text-surface-500 block text-xs">Durasi</span>
            <span className="font-semibold text-surface-900">{exam.duration} Menit</span>
          </div>
          <div>
            <span className="text-surface-500 block text-xs">Total Soal Terpasang</span>
            <span className="font-semibold text-primary-600">{exam.questions_count} Soal</span>
          </div>
          <div>
            <span className="text-surface-500 block text-xs">Pengacakan</span>
            <span className="font-semibold text-surface-900">
              Soal: {exam.random_question} | Opsi: {exam.random_answer}
            </span>
          </div>
        </div>
      )}

      <div className="card overflow-hidden">
        <div className="overflow-x-auto">
          <table className="w-full text-left text-sm">
            <thead className="bg-surface-50 text-surface-600 border-b border-surface-200">
              <tr>
                <th className="px-4 py-3 font-semibold w-14">No</th>
                <th className="px-4 py-3 font-semibold">Soal Terpasang</th>
                <th className="px-4 py-3 font-semibold w-32">Tipe</th>
                <th className="px-4 py-3 font-semibold w-32">Kelas</th>
                <th className="px-4 py-3 font-semibold text-right w-24">Lepas</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-surface-100">
              {isLoading ? (
                <tr>
                  <td colSpan={5} className="px-4 py-8 text-center text-surface-400">
                    Memuat soal...
                  </td>
                </tr>
              ) : assigned.length === 0 ? (
                <tr>
                  <td colSpan={5} className="px-4 py-8 text-center text-surface-400">
                    Belum ada soal terpasang pada ujian ini.
                  </td>
                </tr>
              ) : (
                assigned.map((q, idx) => (
                  <tr key={q.id} className="hover:bg-surface-50/60 align-top">
                    <td className="px-4 py-3 text-surface-500">{(page - 1) * 10 + idx + 1}</td>
                    <td className="px-4 py-3">
                      <RichHtmlMath html={q.question} className="line-clamp-3" />
                    </td>
                    <td className="px-4 py-3 text-xs font-semibold uppercase text-primary-700">{q.type}</td>
                    <td className="px-4 py-3 text-xs text-surface-600">{q.classroom?.title || 'Umum'}</td>
                    <td className="px-4 py-3 text-right">
                      <button
                        type="button"
                        onClick={() => removeMutation.mutate(q.id)}
                        className="btn btn-outline btn-sm px-2"
                        title="Lepas dari ujian"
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

      {/* Random Assign Modal */}
      <Modal open={randomOpen} onClose={() => setRandomOpen(false)} title="Tambah Soal Acak dari Bank Soal">
        <form
          onSubmit={(e) => {
            e.preventDefault();
            randomMutation.mutate();
          }}
          className="space-y-4"
        >
          <div>
            <label className="block text-sm font-medium text-surface-700 mb-1">Jumlah Soal</label>
            <input
              type="number"
              min={1}
              className="form-input"
              value={questionCount}
              onChange={(e) => setQuestionCount(e.target.value)}
              required
            />
          </div>

          <div>
            <label className="block text-sm font-medium text-surface-700 mb-1">Filter Kelas Soal</label>
            <select
              className="form-select"
              value={classroomFilter}
              onChange={(e) => setClassroomFilter(e.target.value)}
            >
              <option value="">Semua Kelas</option>
              <option value="general">Hanya Soal Umum</option>
              {classrooms.map((c) => (
                <option key={c.id} value={c.id}>
                  {c.title}
                </option>
              ))}
            </select>
          </div>

          {classroomFilter && classroomFilter !== 'general' && (
            <label className="flex items-center gap-2 text-sm text-surface-700 cursor-pointer">
              <input
                type="checkbox"
                checked={includeGeneral}
                onChange={(e) => setIncludeGeneral(e.target.checked)}
              />
              Sertakan soal Umum (tanpa kelas spesifik)
            </label>
          )}

          <div className="flex justify-end gap-2 pt-2">
            <button type="button" onClick={() => setRandomOpen(false)} className="btn btn-outline">
              Batal
            </button>
            <button type="submit" disabled={randomMutation.isPending} className="btn btn-primary">
              {randomMutation.isPending ? 'Memproses...' : 'Tambahkan Acak'}
            </button>
          </div>
        </form>
      </Modal>

      {/* Manual Assign Modal */}
      <Modal
        open={manualOpen}
        onClose={() => setManualOpen(false)}
        title="Pilih Soal Manual"
        maxWidth="max-w-2xl"
      >
        <div className="space-y-4">
          <div className="max-h-96 overflow-y-auto divide-y divide-surface-100 border border-surface-200 rounded-xl">
            {available.length === 0 ? (
              <p className="p-6 text-center text-sm text-surface-400">
                Semua soal untuk mata pelajaran ini sudah terpasang.
              </p>
            ) : (
              available.map((q) => (
                <label
                  key={q.id}
                  className="flex items-start gap-3 p-3 hover:bg-surface-50 cursor-pointer text-sm"
                >
                  <input
                    type="checkbox"
                    checked={selectedQuestionIds.includes(q.id)}
                    onChange={() =>
                      setSelectedQuestionIds((prev) =>
                        prev.includes(q.id) ? prev.filter((x) => x !== q.id) : [...prev, q.id]
                      )
                    }
                    className="mt-1"
                  />
                  <div className="flex-1">
                    <RichHtmlMath html={q.question} className="line-clamp-2" />
                    <span className="text-xs text-surface-500">
                      Tipe: {q.type} • Kelas: {q.classroom?.title || 'Umum'}
                    </span>
                  </div>
                </label>
              ))
            )}
          </div>

          <div className="flex justify-end gap-2">
            <button type="button" onClick={() => setManualOpen(false)} className="btn btn-outline">
              Batal
            </button>
            <button
              type="button"
              disabled={selectedQuestionIds.length === 0 || manualMutation.isPending}
              onClick={() => manualMutation.mutate()}
              className="btn btn-primary"
            >
              Tambahkan ({selectedQuestionIds.length})
            </button>
          </div>
        </div>
      </Modal>
    </AdminLayout>
  );
}
