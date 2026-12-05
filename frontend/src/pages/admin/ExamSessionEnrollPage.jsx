import { useMemo, useState } from 'react';
import { Link, useParams } from 'react-router-dom';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { ArrowLeftIcon, PlusIcon, TrashIcon } from '@heroicons/react/24/outline';
import { toast } from 'sonner';
import AdminLayout from '../../components/layout/AdminLayout';
import Modal from '../../components/common/Modal';
import Pagination from '../../components/common/Pagination';
import { createBackofficeApi } from '../../api/endpoints';
import { useAuthStore } from '../../stores/useAuthStore';

export default function ExamSessionEnrollPage() {
  const { id } = useParams();
  const { user } = useAuthStore();
  const role = user?.role || 'admin';
  const basePath = role === 'guru' ? '/guru' : '/admin';
  const boApi = useMemo(() => createBackofficeApi(role), [role]);
  const queryClient = useQueryClient();

  const [page, setPage] = useState(1);
  const [modalOpen, setModalOpen] = useState(false);
  const [selectedStudentIds, setSelectedStudentIds] = useState([]);

  const { data, isLoading } = useQuery({
    queryKey: ['session-detail', role, id, page],
    queryFn: () => boApi.getSession(id, { page, per_page: 20 }),
  });

  const { data: enrollableData } = useQuery({
    queryKey: ['session-enrollable', role, id],
    queryFn: () => boApi.listEnrollable(id),
    enabled: modalOpen,
  });

  const enrollMutation = useMutation({
    mutationFn: () => boApi.enrollStudents(id, selectedStudentIds),
    onSuccess: (res) => {
      toast.success(res.message || 'Peserta ditambahkan.');
      setSelectedStudentIds([]);
      setModalOpen(false);
      queryClient.invalidateQueries({ queryKey: ['session-detail', role, id] });
      queryClient.invalidateQueries({ queryKey: ['session-enrollable', role, id] });
    },
    onError: (err) => toast.error(err.response?.data?.message || 'Gagal mendaftarkan peserta.'),
  });

  const unenrollMutation = useMutation({
    mutationFn: (groupId) => boApi.unenrollStudent(id, groupId),
    onSuccess: (res) => {
      toast.success(res.message || 'Peserta dikeluarkan.');
      queryClient.invalidateQueries({ queryKey: ['session-detail', role, id] });
      queryClient.invalidateQueries({ queryKey: ['session-enrollable', role, id] });
    },
    onError: (err) => toast.error(err.response?.data?.message || 'Gagal mengeluarkan peserta.'),
  });

  const session = data?.session;
  const enrolled = data?.enrolled || [];
  const meta = data
    ? {
        current_page: data.enrolled_page,
        per_page: data.enrolled_per_page,
        total: data.enrolled_total,
        last_page: Math.max(1, Math.ceil(data.enrolled_total / data.enrolled_per_page)),
      }
    : null;

  const enrollable = enrollableData?.students || [];
  const allChecked =
    enrollable.length > 0 && enrollable.every((st) => selectedStudentIds.includes(st.id));

  return (
    <AdminLayout title={session ? `Peserta Sesi: ${session.title}` : 'Peserta Sesi Ujian'}>
      <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
        <Link
          to={`${basePath}/sessions`}
          className="inline-flex items-center gap-1.5 text-sm font-medium text-surface-500 hover:text-surface-900"
        >
          <ArrowLeftIcon className="w-4 h-4" />
          Kembali ke Sesi Ujian
        </Link>

        <button
          type="button"
          onClick={() => {
            setSelectedStudentIds([]);
            setModalOpen(true);
          }}
          className="btn btn-primary btn-sm"
        >
          <PlusIcon className="w-4 h-4" />
          Tambah Peserta (Enroll)
        </button>
      </div>

      {session && (
        <div className="card p-4 mb-6 flex flex-wrap items-center justify-between gap-4 text-sm">
          <div>
            <span className="text-xs text-surface-500 block">Paket Ujian</span>
            <span className="font-semibold text-surface-900">{session.exam?.title}</span>
          </div>
          <div>
            <span className="text-xs text-surface-500 block">Token Sesi</span>
            <span className="font-mono font-bold tracking-widest text-primary-700">{session.token}</span>
          </div>
          <div>
            <span className="text-xs text-surface-500 block">Total Peserta Terdaftar</span>
            <span className="font-semibold text-surface-900">{session.exam_groups_count} Peserta</span>
          </div>
        </div>
      )}

      <div className="card overflow-hidden">
        <div className="overflow-x-auto">
          <table className="w-full text-left text-sm">
            <thead className="bg-surface-50 text-surface-600 border-b border-surface-200">
              <tr>
                <th className="px-4 py-3 font-semibold w-14">No</th>
                <th className="px-4 py-3 font-semibold">NISN</th>
                <th className="px-4 py-3 font-semibold">Nama Siswa</th>
                <th className="px-4 py-3 font-semibold">Kelas</th>
                <th className="px-4 py-3 font-semibold text-right w-24">Hapus</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-surface-100">
              {isLoading ? (
                <tr>
                  <td colSpan={5} className="px-4 py-8 text-center text-surface-400">
                    Memuat peserta...
                  </td>
                </tr>
              ) : enrolled.length === 0 ? (
                <tr>
                  <td colSpan={5} className="px-4 py-8 text-center text-surface-400">
                    Belum ada peserta didaftarkan ke sesi ini.
                  </td>
                </tr>
              ) : (
                enrolled.map((g, idx) => (
                  <tr key={g.id} className="hover:bg-surface-50/60">
                    <td className="px-4 py-3 text-surface-500">{(page - 1) * 20 + idx + 1}</td>
                    <td className="px-4 py-3 font-mono">{g.student?.nisn}</td>
                    <td className="px-4 py-3 font-semibold text-surface-900">{g.student?.name}</td>
                    <td className="px-4 py-3 text-surface-600">{g.student?.classroom?.title || '-'}</td>
                    <td className="px-4 py-3 text-right">
                      <button
                        type="button"
                        onClick={() => unenrollMutation.mutate(g.id)}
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

      <Modal
        open={modalOpen}
        onClose={() => setModalOpen(false)}
        title="Daftarkan Peserta ke Sesi"
        maxWidth="max-w-2xl"
      >
        <div className="space-y-4">
          <div className="flex items-center justify-between text-sm">
            <label className="inline-flex items-center gap-2 font-semibold text-surface-700 cursor-pointer">
              <input
                type="checkbox"
                checked={allChecked}
                onChange={() =>
                  setSelectedStudentIds(allChecked ? [] : enrollable.map((st) => st.id))
                }
              />
              Pilih Semua ({enrollable.length} siswa tersedia)
            </label>
          </div>

          <div className="max-h-80 overflow-y-auto divide-y divide-surface-100 border border-surface-200 rounded-xl">
            {enrollable.length === 0 ? (
              <p className="p-6 text-center text-sm text-surface-400">
                Tidak ada siswa tersisa di kelas peserta ujian ini.
              </p>
            ) : (
              enrollable.map((st) => (
                <label
                  key={st.id}
                  className="flex items-center justify-between p-3 hover:bg-surface-50 cursor-pointer text-sm"
                >
                  <span className="flex items-center gap-3">
                    <input
                      type="checkbox"
                      checked={selectedStudentIds.includes(st.id)}
                      onChange={() =>
                        setSelectedStudentIds((prev) =>
                          prev.includes(st.id) ? prev.filter((x) => x !== st.id) : [...prev, st.id]
                        )
                      }
                    />
                    <span className="font-semibold text-surface-900">{st.name}</span>
                    <span className="font-mono text-xs text-surface-500">({st.nisn})</span>
                  </span>
                  <span className="text-xs px-2 py-0.5 rounded bg-surface-100 text-surface-700">
                    {st.classroom?.title}
                  </span>
                </label>
              ))
            )}
          </div>

          <div className="flex justify-end gap-2">
            <button type="button" onClick={() => setModalOpen(false)} className="btn btn-outline">
              Batal
            </button>
            <button
              type="button"
              disabled={selectedStudentIds.length === 0 || enrollMutation.isPending}
              onClick={() => enrollMutation.mutate()}
              className="btn btn-primary"
            >
              Daftarkan ({selectedStudentIds.length})
            </button>
          </div>
        </div>
      </Modal>
    </AdminLayout>
  );
}
