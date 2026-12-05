import { useMemo } from 'react';
import { Link } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import {
  UsersIcon,
  BookOpenIcon,
  DocumentTextIcon,
  SignalIcon,
  ClockIcon,
  ClipboardDocumentListIcon,
} from '@heroicons/react/24/outline';
import {
  Chart as ChartJS,
  CategoryScale,
  LinearScale,
  BarElement,
  ArcElement,
  Tooltip,
  Legend,
} from 'chart.js';
import { Bar, Doughnut } from 'react-chartjs-2';
import AdminLayout from '../../components/layout/AdminLayout';
import { createBackofficeApi } from '../../api/endpoints';
import { useAuthStore } from '../../stores/useAuthStore';

ChartJS.register(CategoryScale, LinearScale, BarElement, ArcElement, Tooltip, Legend);

export default function DashboardPage() {
  const { user } = useAuthStore();
  const role = user?.role || 'admin';
  const isAdmin = role === 'admin';
  const basePath = isAdmin ? '/admin' : '/guru';
  const boApi = useMemo(() => createBackofficeApi(role), [role]);

  const { data } = useQuery({
    queryKey: ['dashboard-stats', role],
    queryFn: boApi.getDashboard,
  });

  const stats = isAdmin
    ? [
        { name: 'Total Peserta', value: data?.students ?? 0, icon: UsersIcon, color: 'text-primary-600', bg: 'bg-primary-100', to: '/admin/students' },
        { name: 'Paket Ujian', value: data?.exams ?? 0, icon: ClipboardDocumentListIcon, color: 'text-accent-600', bg: 'bg-accent-100', to: '/admin/exams' },
        { name: 'Bank Soal', value: data?.questions ?? 0, icon: DocumentTextIcon, color: 'text-success-600', bg: 'bg-success-100', to: '/admin/questions' },
        { name: 'Sesi Aktif (Live)', value: data?.active_sessions ?? 0, icon: SignalIcon, color: 'text-danger-600', bg: 'bg-danger-100', to: '/admin/monitoring' },
      ]
    : [
        { name: 'Mapel Diampu', value: data?.lesson_count ?? 0, icon: BookOpenIcon, color: 'text-primary-600', bg: 'bg-primary-100', to: '/guru/lessons' },
        { name: 'Bank Soal', value: data?.question_count ?? 0, icon: DocumentTextIcon, color: 'text-success-600', bg: 'bg-success-100', to: '/guru/questions' },
        { name: 'Paket Ujian', value: data?.exam_count ?? 0, icon: ClipboardDocumentListIcon, color: 'text-accent-600', bg: 'bg-accent-100', to: '/guru/exams' },
        { name: 'Sesi Ujian', value: data?.session_count ?? 0, icon: ClockIcon, color: 'text-warning-600', bg: 'bg-warning-100', to: '/guru/sessions' },
      ];

  const liveSessions = data?.live_sessions || [];
  const examStats = data?.exam_stats || [];
  const gradeDist = data?.grade_distribution || {};
  const license = data?.license;

  const barData = {
    labels: examStats.map((e) => e.title),
    datasets: [
      {
        label: 'Jumlah Peserta',
        data: examStats.map((e) => e.total_students),
        backgroundColor: '#2563EB',
        borderRadius: 6,
      },
    ],
  };

  const doughnutData = {
    labels: ['0–20', '21–40', '41–60', '61–80', '81–100'],
    datasets: [
      {
        data: [
          gradeDist['0-20'] || 0,
          gradeDist['21-40'] || 0,
          gradeDist['41-60'] || 0,
          gradeDist['61-80'] || 0,
          gradeDist['81-100'] || 0,
        ],
        backgroundColor: ['#EF4444', '#F59E0B', '#3B82F6', '#7C3AED', '#22C55E'],
      },
    ],
  };

  return (
    <AdminLayout title={isAdmin ? 'Dashboard Admin' : 'Dashboard Guru'}>
      <p className="text-surface-500 -mt-4 mb-6">
        Ringkasan aktivitas, metrik ujian, dan pemantauan sesi CBT.
      </p>

      <div className="grid grid-cols-1 gap-6 sm:grid-cols-2 lg:grid-cols-4 mb-8">
        {stats.map((stat) => {
          const Icon = stat.icon;
          return (
            <Link key={stat.name} to={stat.to} className="card p-6 flex items-center gap-4">
              <div className={`${stat.bg} ${stat.color} w-12 h-12 rounded-xl flex items-center justify-center shrink-0`}>
                <Icon className="w-6 h-6" />
              </div>
              <div>
                <p className="text-sm font-medium text-surface-500">{stat.name}</p>
                <p className="text-2xl font-bold text-surface-900">{stat.value}</p>
              </div>
            </Link>
          );
        })}
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6 mb-8">
        <div className="card p-6 lg:col-span-2">
          <div className="flex items-center justify-between mb-4">
            <h2 className="text-lg font-bold text-surface-900">Sesi Ujian Berjalan (Live)</h2>
            <Link to={`${basePath}/monitoring`} className="text-xs font-semibold text-primary-600 hover:underline">
              Buka Live Monitoring →
            </Link>
          </div>
          <div className="overflow-x-auto">
            <table className="w-full text-left text-sm">
              <thead className="bg-surface-50 text-surface-600 border-b border-surface-200">
                <tr>
                  <th className="px-4 py-3 font-semibold">Sesi / Ujian</th>
                  <th className="px-4 py-3 font-semibold">Token</th>
                  <th className="px-4 py-3 font-semibold">Peserta</th>
                  <th className="px-4 py-3 font-semibold">Status</th>
                  <th className="px-4 py-3 font-semibold text-right">Aksi</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-surface-100">
                {liveSessions.length === 0 ? (
                  <tr>
                    <td colSpan={5} className="px-4 py-8 text-center text-surface-400">
                      Tidak ada sesi ujian yang sedang berlangsung saat ini.
                    </td>
                  </tr>
                ) : (
                  liveSessions.map((s) => (
                    <tr key={s.id}>
                      <td className="px-4 py-3">
                        <div className="font-semibold text-surface-900">{s.title}</div>
                        <div className="text-xs text-surface-500">{s.exam_title} • {s.lesson_title}</div>
                      </td>
                      <td className="px-4 py-3 font-mono font-bold text-primary-700">{s.token}</td>
                      <td className="px-4 py-3">{s.participants_count} Peserta</td>
                      <td className="px-4 py-3">
                        <span className="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full text-xs font-semibold bg-danger-50 text-danger-700 border border-danger-200">
                          <span className="w-1.5 h-1.5 bg-danger-500 rounded-full animate-pulse" />
                          Live
                        </span>
                      </td>
                      <td className="px-4 py-3 text-right">
                        <Link
                          to={`${basePath}/monitoring?session=${s.id}`}
                          className="text-primary-600 font-semibold hover:underline"
                        >
                          Monitor
                        </Link>
                      </td>
                    </tr>
                  ))
                )}
              </tbody>
            </table>
          </div>
        </div>

        <div className="card p-6 space-y-4">
          <h2 className="text-lg font-bold text-surface-900">Aksi Cepat</h2>
          <div className="space-y-2.5">
            <Link to={`${basePath}/questions/create`} className="btn btn-outline w-full justify-start">
              + Tambah Soal Baru
            </Link>
            <Link to={`${basePath}/exams`} className="btn btn-outline w-full justify-start">
              + Kelola Paket Ujian
            </Link>
            <Link to={`${basePath}/sessions`} className="btn btn-outline w-full justify-start">
              + Kelola Sesi & Token
            </Link>
            <Link to={`${basePath}/reports`} className="btn btn-outline w-full justify-start">
              + Laporan & Koreksi Nilai
            </Link>
          </div>
          {isAdmin && license && (
            <div className="pt-3 border-t border-surface-200 text-xs text-surface-500 space-y-1">
              <div>
                Kuota Peserta: <strong>{license.current_students}</strong>
                {license.max_students ? ` / ${license.max_students}` : ' (Unlimited)'}
              </div>
              <div>Masa Aktif: <strong>{license.expired_at_formatted || 'Unlimited'}</strong></div>
            </div>
          )}
        </div>
      </div>

      {isAdmin && (
        <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
          <div className="card p-6 lg:col-span-2">
            <h2 className="text-base font-bold text-surface-900 mb-4">Top 10 Partisipasi Ujian</h2>
            {examStats.length === 0 ? (
              <p className="text-sm text-surface-400 py-12 text-center">Belum ada data partisipasi.</p>
            ) : (
              <Bar data={barData} options={{ responsive: true, plugins: { legend: { display: false } } }} />
            )}
          </div>

          <div className="card p-6">
            <h2 className="text-base font-bold text-surface-900 mb-4">Distribusi Nilai Akhir</h2>
            <Doughnut data={doughnutData} options={{ responsive: true }} />
          </div>
        </div>
      )}
    </AdminLayout>
  );
}
