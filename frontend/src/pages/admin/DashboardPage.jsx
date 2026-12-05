import { Link } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import {
  UsersIcon,
  BookOpenIcon,
  BuildingOffice2Icon,
  AcademicCapIcon,
} from '@heroicons/react/24/outline';
import AdminLayout from '../../components/layout/AdminLayout';
import { adminApi, authApi, teacherApi } from '../../api/endpoints';
import { useAuthStore } from '../../stores/useAuthStore';

export default function DashboardPage() {
  const { user } = useAuthStore();
  const isAdmin = user?.role === 'admin';

  const { data: license } = useQuery({
    queryKey: ['license'],
    queryFn: authApi.getLicense,
  });

  const { data: lessonsRes } = useQuery({
    queryKey: ['dashboard-lessons', user?.role],
    queryFn: () => (isAdmin ? adminApi.listLessons({ per_page: 10 }) : teacherApi.listLessons({ per_page: 10 })),
  });

  const { data: classroomsRes } = useQuery({
    queryKey: ['dashboard-classrooms'],
    queryFn: () => adminApi.listClassrooms({ per_page: 10 }),
    enabled: isAdmin,
  });

  const { data: teachersRes } = useQuery({
    queryKey: ['dashboard-teachers'],
    queryFn: () => adminApi.listTeachers({ per_page: 10 }),
    enabled: isAdmin,
  });

  const stats = isAdmin
    ? [
        {
          name: 'Total Peserta',
          value: license?.current_students ?? 0,
          icon: UsersIcon,
          color: 'text-primary-600',
          bg: 'bg-primary-100',
          to: '/admin/students',
        },
        {
          name: 'Mata Pelajaran',
          value: lessonsRes?.meta?.total ?? 0,
          icon: BookOpenIcon,
          color: 'text-accent-600',
          bg: 'bg-accent-100',
          to: '/admin/lessons',
        },
        {
          name: 'Total Kelas',
          value: classroomsRes?.meta?.total ?? 0,
          icon: BuildingOffice2Icon,
          color: 'text-success-600',
          bg: 'bg-success-100',
          to: '/admin/classrooms',
        },
        {
          name: 'Total Guru',
          value: teachersRes?.meta?.total ?? 0,
          icon: AcademicCapIcon,
          color: 'text-warning-600',
          bg: 'bg-warning-100',
          to: '/admin/users',
        },
      ]
    : [
        {
          name: 'Mata Pelajaran Diampu',
          value: lessonsRes?.meta?.total ?? 0,
          icon: BookOpenIcon,
          color: 'text-primary-600',
          bg: 'bg-primary-100',
          to: '/guru/lessons',
        },
      ];

  return (
    <AdminLayout title={isAdmin ? 'Dashboard Admin' : 'Dashboard Guru'}>
      <p className="text-surface-500 -mt-4 mb-6">
        Ringkasan aktivitas, data master, dan status kuota aplikasi CBT.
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

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        <div className="card p-6 lg:col-span-2">
          <h2 className="text-lg font-bold text-surface-900 mb-3">Status Lisensi & Kuota</h2>
          <div className="grid grid-cols-1 sm:grid-cols-3 gap-4 text-sm">
            <div className="p-4 rounded-xl bg-surface-50 border border-surface-200">
              <p className="text-surface-500">Peserta Terdaftar</p>
              <p className="text-xl font-bold text-surface-900 mt-1">
                {license?.current_students ?? 0}
                {license?.max_students ? ` / ${license.max_students}` : ' (Unlimited)'}
              </p>
            </div>
            <div className="p-4 rounded-xl bg-surface-50 border border-surface-200">
              <p className="text-surface-500">Masa Aktif</p>
              <p className="text-xl font-bold text-surface-900 mt-1">
                {license?.expired_at_formatted || 'Unlimited'}
              </p>
            </div>
            <div className="p-4 rounded-xl bg-surface-50 border border-surface-200">
              <p className="text-surface-500">Status Sistem</p>
              <p className={`text-xl font-bold mt-1 ${license?.is_expired ? 'text-danger-600' : 'text-success-600'}`}>
                {license?.is_expired ? 'Expired' : 'Aktif'}
              </p>
            </div>
          </div>
        </div>

        {isAdmin && (
          <div className="card p-6">
            <h2 className="text-lg font-bold text-surface-900 mb-4">Aksi Cepat</h2>
            <div className="space-y-2.5">
              <Link to="/admin/lessons" className="btn btn-outline w-full justify-start">
                + Kelola Mata Pelajaran
              </Link>
              <Link to="/admin/classrooms" className="btn btn-outline w-full justify-start">
                + Kelola Kelas
              </Link>
              <Link to="/admin/users" className="btn btn-outline w-full justify-start">
                + Kelola Akun Guru
              </Link>
              <Link to="/admin/students" className="btn btn-outline w-full justify-start">
                + Kelola / Import Siswa
              </Link>
            </div>
          </div>
        )}
      </div>
    </AdminLayout>
  );
}
