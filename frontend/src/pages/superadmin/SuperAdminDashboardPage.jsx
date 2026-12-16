import { Link } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import {
  BuildingLibraryIcon,
  CheckBadgeIcon,
  ShieldCheckIcon,
  UsersIcon,
  PlusIcon,
} from '@heroicons/react/24/outline';
import AdminLayout from '../../components/layout/AdminLayout';
import { superadminApi } from '../../api/endpoints';

function formatDate(iso) {
  if (!iso) return 'Unlimited';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return '-';
  return d.toLocaleDateString('id-ID', {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
  });
}

function SchoolStatusBadge({ school }) {
  if (!school.is_active) {
    return (
      <span className="inline-flex px-2.5 py-0.5 rounded-full text-xs font-semibold bg-surface-100 text-surface-700 border border-surface-300">
        Nonaktif
      </span>
    );
  }
  if (school.is_expired) {
    return (
      <span className="inline-flex px-2.5 py-0.5 rounded-full text-xs font-semibold bg-danger-50 text-danger-700 border border-danger-200">
        Kedaluwarsa
      </span>
    );
  }
  return (
    <span className="inline-flex px-2.5 py-0.5 rounded-full text-xs font-semibold bg-success-50 text-success-700 border border-success-200">
      Aktif
    </span>
  );
}

export default function SuperAdminDashboardPage() {
  const { data, isLoading, isError, refetch } = useQuery({
    queryKey: ['superadmin-dashboard'],
    queryFn: superadminApi.getDashboard,
  });

  const stats = [
    {
      name: 'Total Sekolah',
      value: data?.total_schools ?? 0,
      icon: BuildingLibraryIcon,
      color: 'text-primary-600',
      bg: 'bg-primary-100',
      to: '/superadmin/schools',
    },
    {
      name: 'Sekolah Aktif',
      value: data?.active_schools ?? 0,
      icon: CheckBadgeIcon,
      color: 'text-success-600',
      bg: 'bg-success-100',
      to: '/superadmin/schools',
    },
    {
      name: 'Admin Sekolah',
      value: data?.total_school_admins ?? 0,
      icon: ShieldCheckIcon,
      color: 'text-accent-600',
      bg: 'bg-accent-100',
      to: '/superadmin/school-admins',
    },
    {
      name: 'Total Peserta',
      value: data?.total_students ?? 0,
      icon: UsersIcon,
      color: 'text-warning-600',
      bg: 'bg-warning-100',
      to: '/superadmin/schools',
    },
  ];

  const schools = data?.schools || [];

  return (
    <AdminLayout title="Dashboard Back-Office">
      <p className="text-surface-500 -mt-4 mb-6">
        Kelola daftar sekolah, administrator sekolah, batas siswa, dan masa aktif langganan CBT.
      </p>

      {isError && (
        <div className="card p-4 mb-6 border-danger-200 bg-danger-50 flex items-center justify-between gap-4">
          <p className="text-sm text-danger-700 font-medium">
            Gagal memuat ringkasan back-office.
          </p>
          <button type="button" onClick={() => refetch()} className="btn btn-outline btn-sm">
            Coba Lagi
          </button>
        </div>
      )}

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
                <p className="text-2xl font-bold text-surface-900 tabular-nums">{stat.value}</p>
              </div>
            </Link>
          );
        })}
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        <div className="card p-6 lg:col-span-2">
          <div className="flex items-center justify-between mb-4">
            <h2 className="text-lg font-bold text-surface-900">Ringkasan Sekolah Terdaftar</h2>
            <Link to="/superadmin/schools" className="text-xs font-semibold text-primary-600 hover:underline">
              Lihat Semua Sekolah
            </Link>
          </div>
          <div className="overflow-x-auto">
            <table className="w-full text-left text-sm">
              <thead className="bg-surface-50 text-surface-600 border-b border-surface-200">
                <tr>
                  <th className="px-4 py-3 font-semibold">Sekolah</th>
                  <th className="px-4 py-3 font-semibold">Admin</th>
                  <th className="px-4 py-3 font-semibold">Kuota Siswa</th>
                  <th className="px-4 py-3 font-semibold">Masa Aktif</th>
                  <th className="px-4 py-3 font-semibold">Status</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-surface-100">
                {isLoading ? (
                  <tr>
                    <td colSpan={5} className="px-4 py-8 text-center text-surface-400">
                      Memuat data sekolah...
                    </td>
                  </tr>
                ) : schools.length === 0 ? (
                  <tr>
                    <td colSpan={5} className="px-4 py-8 text-center text-surface-400">
                      Belum ada sekolah terdaftar.
                    </td>
                  </tr>
                ) : (
                  schools.map((sc) => (
                    <tr key={sc.id} className="hover:bg-surface-50/60">
                      <td className="px-4 py-3">
                        <div className="font-semibold text-surface-900">{sc.name}</div>
                        {sc.code && (
                          <div className="text-xs text-surface-500">Kode: {sc.code}</div>
                        )}
                      </td>
                      <td className="px-4 py-3 tabular-nums text-surface-700">{sc.admins_count ?? 0}</td>
                      <td className="px-4 py-3 tabular-nums text-surface-700">
                        {sc.students_count ?? 0} / {sc.max_students ?? 'Unlimited'}
                      </td>
                      <td className="px-4 py-3 text-surface-600">{formatDate(sc.expired_at)}</td>
                      <td className="px-4 py-3">
                        <SchoolStatusBadge school={sc} />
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
            <Link to="/superadmin/schools" className="btn btn-primary w-full justify-start">
              <PlusIcon className="w-4 h-4" />
              Kelola &amp; Tambah Sekolah
            </Link>
            <Link to="/superadmin/school-admins" className="btn btn-outline w-full justify-start">
              <PlusIcon className="w-4 h-4" />
              Kelola Admin Sekolah
            </Link>
          </div>
          <div className="pt-3 border-t border-surface-200 text-xs text-surface-500 space-y-1.5">
            <div>
              Sekolah Nonaktif: <strong className="text-surface-800">{data?.inactive_schools ?? 0}</strong>
            </div>
            <div>
              Sekolah Kedaluwarsa: <strong className="text-danger-700">{data?.expired_schools ?? 0}</strong>
            </div>
            <div>
              Total Akun Guru: <strong className="text-surface-800">{data?.total_teachers ?? 0}</strong>
            </div>
          </div>
        </div>
      </div>
    </AdminLayout>
  );
}
