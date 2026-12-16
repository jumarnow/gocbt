import { useEffect, useState } from 'react';
import { Link, useSearchParams } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import { ExclamationTriangleIcon, LockClosedIcon } from '@heroicons/react/24/outline';
import StudentLayout from '../../components/layout/StudentLayout';
import ExamTokenModal from '../../components/exam/ExamTokenModal';
import { studentApi } from '../../api/student.api';
import { useAuthStore } from '../../stores/useAuthStore';

const PRE_EXAM_NOTES = [
  'Pastikan internet stabil',
  'Isi daya perangkat atau sambungkan charger',
  'Jangan menutup tab selama ujian',
  'Ada kendala? Hubungi pengawas',
];

function startOfLocalDay(date) {
  return new Date(date.getFullYear(), date.getMonth(), date.getDate()).getTime();
}

function formatFullDate(date) {
  return date.toLocaleDateString('id-ID', {
    weekday: 'long',
    day: 'numeric',
    month: 'long',
    year: 'numeric',
  });
}

function formatTimeDot(iso) {
  return new Date(iso).toLocaleTimeString('id-ID', {
    hour: '2-digit',
    minute: '2-digit',
  });
}

function formatClosingTime(iso, nowMs) {
  const target = new Date(iso);
  const nowDate = new Date(nowMs);
  const diffDays = Math.round((startOfLocalDay(target) - startOfLocalDay(nowDate)) / 86400000);
  const timeStr = formatTimeDot(iso);

  if (diffDays === 0) return `Ditutup hari ini pukul ${timeStr}`;
  if (diffDays === 1) return `Ditutup besok pukul ${timeStr}`;

  const datePart = target.toLocaleDateString('id-ID', { day: 'numeric', month: 'short' });
  return `Ditutup ${datePart} pukul ${timeStr}`;
}

function formatRelativeDay(iso, nowMs) {
  const target = new Date(iso);
  const nowDate = new Date(nowMs);
  const diffDays = Math.round((startOfLocalDay(target) - startOfLocalDay(nowDate)) / 86400000);

  if (diffDays <= 0) return 'Hari ini';
  if (diffDays === 1) return 'Besok';
  return `${diffDays} hari lagi`;
}

function formatUpcomingMeta(item) {
  const { exam, exam_session } = item;
  const start = new Date(exam_session.start_time);
  const datePart = start.toLocaleDateString('id-ID', {
    weekday: 'long',
    day: 'numeric',
    month: 'short',
  });
  const timePart = formatTimeDot(exam_session.start_time);
  const parts = [datePart, timePart, `${exam.duration} menit`];
  if (exam.questions_count > 0) {
    parts.push(`${exam.questions_count} soal`);
  }
  return parts.join(', ');
}

function formatHistoryRange(startIso, endIso) {
  const start = new Date(startIso);
  const end = new Date(endIso);

  const sameDay = startOfLocalDay(start) === startOfLocalDay(end);
  if (sameDay) {
    return start.toLocaleDateString('id-ID', {
      day: '2-digit',
      month: 'short',
      year: 'numeric',
    });
  }

  const sameMonth =
    start.getMonth() === end.getMonth() && start.getFullYear() === end.getFullYear();

  if (sameMonth) {
    const startDay = String(start.getDate()).padStart(2, '0');
    const endFull = end.toLocaleDateString('id-ID', {
      day: '2-digit',
      month: 'short',
      year: 'numeric',
    });
    return `${startDay}\u2013${endFull}`;
  }

  const startShort = start.toLocaleDateString('id-ID', { day: '2-digit', month: 'short' });
  const endFull = end.toLocaleDateString('id-ID', {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
  });
  return `${startShort}\u2013${endFull}`;
}

function formatDisplayTitle(exam) {
  const lesson = exam.lesson?.title?.trim();
  const title = exam.title?.trim();
  if (lesson && title && lesson.toLowerCase() !== title.toLowerCase()) {
    return `${lesson}: ${title}`;
  }
  return title || lesson || 'Ujian';
}

function DashboardSkeleton() {
  return (
    <div className="space-y-6 animate-pulse motion-reduce:animate-none" aria-label="Memuat dashboard ujian">
      <div>
        <div className="h-8 w-72 max-w-full rounded-lg bg-surface-200" />
        <div className="mt-2 h-4 w-44 rounded bg-surface-200" />
      </div>
      <div className="h-32 rounded-2xl bg-primary-200/70" />
      <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
        <div className="space-y-6 lg:col-span-8">
          <div className="h-48 rounded-2xl border border-surface-200 bg-white" />
          <div className="h-40 rounded-2xl border border-surface-200 bg-white" />
        </div>
        <div className="lg:col-span-4">
          <div className="h-48 rounded-2xl border border-surface-200 bg-white" />
        </div>
      </div>
    </div>
  );
}

export default function StudentDashboardPage() {
  const { user, publicSetting } = useAuthStore();
  const [searchParams, setSearchParams] = useSearchParams();
  const [now, setNow] = useState(() => Date.now());
  const [selectedExamGroupId, setSelectedExamGroupId] = useState(null);

  useEffect(() => {
    const verifyParam = searchParams.get('verify');
    if (verifyParam) {
      setSelectedExamGroupId(verifyParam);
      const next = new URLSearchParams(searchParams);
      next.delete('verify');
      setSearchParams(next, { replace: true });
    }
  }, [searchParams, setSearchParams]);

  const appName = publicSetting?.app_name || 'YUME CBT';

  useEffect(() => {
    document.title = `Dashboard Ujian - ${appName}`;
  }, [appName]);

  useEffect(() => {
    const id = setInterval(() => setNow(Date.now()), 30000);
    return () => clearInterval(id);
  }, []);

  const {
    data: items = [],
    isLoading,
    isError,
    refetch,
  } = useQuery({
    queryKey: ['student-dashboard'],
    queryFn: studentApi.getDashboard,
  });

  const firstName = (user?.name || 'Peserta').trim().split(/\s+/)[0];
  const todayLabel = formatFullDate(new Date(now));

  const blockedExams = [];
  const activeExams = [];
  const upcomingExams = [];
  const historyExams = [];

  for (const item of items) {
    const start = new Date(item.exam_session.start_time).getTime();
    const end = new Date(item.exam_session.end_time).getTime();
    const isBlocked = Boolean(item.grade?.is_blocked);
    const isEnded = Boolean(item.grade?.end_time);
    const isInProgress = Boolean(item.grade?.start_time) && !isEnded;
    const isWindowOpen = now >= start && now <= end;
    const isExpiredWindow = now > end;

    if (isBlocked && !isEnded) {
      blockedExams.push(item);
    } else if (isEnded || isExpiredWindow) {
      historyExams.push(item);
    } else if (isInProgress || isWindowOpen) {
      activeExams.push({ ...item, isInProgress });
    } else {
      upcomingExams.push(item);
    }
  }

  activeExams.sort((a, b) => {
    if (a.isInProgress !== b.isInProgress) return a.isInProgress ? -1 : 1;
    return new Date(a.exam_session.end_time) - new Date(b.exam_session.end_time);
  });

  upcomingExams.sort(
    (a, b) => new Date(a.exam_session.start_time) - new Date(b.exam_session.start_time)
  );

  historyExams.sort(
    (a, b) => new Date(b.exam_session.end_time) - new Date(a.exam_session.end_time)
  );

  let greetingLine = `Halo, ${firstName}. Belum ada ujian yang dijadwalkan.`;
  if (activeExams.length > 0) {
    greetingLine = `Halo, ${firstName}. Ada ${activeExams.length} ujian yang bisa dikerjakan.`;
  } else if (blockedExams.length > 0) {
    greetingLine = `Halo, ${firstName}. Ada ujian yang memerlukan perhatian pengawas.`;
  } else if (upcomingExams.length > 0) {
    greetingLine = `Halo, ${firstName}. Belum ada ujian aktif saat ini.`;
  } else if (historyExams.length > 0) {
    greetingLine = `Halo, ${firstName}. Semua jadwal ujian Anda telah selesai.`;
  }

  return (
    <StudentLayout>
      {isLoading ? (
        <DashboardSkeleton />
      ) : isError ? (
        <div
          role="alert"
          className="rounded-2xl border border-danger-300 bg-danger-50 p-6 text-danger-900"
        >
          <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
            <div className="flex items-start gap-3">
              <ExclamationTriangleIcon aria-hidden="true" className="mt-0.5 h-6 w-6 shrink-0 text-danger-700" />
              <div>
                <h1 className="text-base font-bold">Gagal memuat jadwal ujian</h1>
                <p className="mt-1 text-sm text-danger-800">
                  Periksa koneksi jaringan Anda lalu coba muat ulang halaman ini.
                </p>
              </div>
            </div>
            <button
              type="button"
              onClick={() => refetch()}
              className="btn btn-danger min-h-[44px] shrink-0"
            >
              Muat Ulang
            </button>
          </div>
        </div>
      ) : (
        <div className="space-y-6">
          {/* Greeting Header */}
          <header>
            <h1 className="text-2xl font-bold tracking-[-0.02em] text-surface-900 sm:text-[1.75rem]">
              {greetingLine}
            </h1>
            <p className="mt-1 text-sm text-surface-600">{todayLabel}</p>
          </header>

          {/* Blocked Exam Alerts (if any) */}
          {blockedExams.length > 0 && (
            <section aria-label="Peringatan ujian diblokir" className="space-y-3">
              {blockedExams.map((item) => (
                <div
                  key={item.exam_group.id}
                  role="alert"
                  className="flex flex-col gap-3 rounded-2xl border border-danger-300 bg-danger-50 p-5 text-danger-900 sm:flex-row sm:items-center sm:justify-between"
                >
                  <div className="flex items-start gap-3">
                    <LockClosedIcon aria-hidden="true" className="mt-0.5 h-5 w-5 shrink-0 text-danger-700" />
                    <div>
                      <p className="font-bold text-sm sm:text-base">
                        {formatDisplayTitle(item.exam)} diblokir
                      </p>
                      <p className="mt-0.5 text-sm text-danger-800">
                        Sesi ujian terkunci karena terdeteksi meninggalkan halaman. Silakan hubungi pengawas.
                      </p>
                    </div>
                  </div>
                  <span className="inline-flex shrink-0 items-center self-start rounded-full border border-danger-300 bg-white px-3 py-1 text-xs font-semibold text-danger-800 sm:self-center">
                    Menunggu Buka Blokir
                  </span>
                </div>
              ))}
            </section>
          )}

          {/* Active Exam Hero Banner(s) */}
          {activeExams.length > 0 && (
            <section aria-label="Ujian sedang berlangsung" className="space-y-4">
              {activeExams.map((item) => {
                const { exam_group, exam, exam_session, isInProgress } = item;
                const metaParts = [];
                if (exam.questions_count > 0) {
                  metaParts.push(`${exam.questions_count} soal`);
                }
                metaParts.push(`${exam.duration} menit`);
                const metaLine = `${metaParts.join(', ')}. ${formatClosingTime(exam_session.end_time, now)}`;

                return (
                  <div
                    key={exam_group.id}
                    className="flex flex-col gap-5 rounded-2xl bg-primary-700 px-6 py-6 text-white sm:flex-row sm:items-center sm:justify-between sm:px-8 sm:py-7"
                  >
                    <div className="min-w-0">
                      <p className="text-sm font-medium text-primary-100">
                        {isInProgress ? 'Sedang dikerjakan' : 'Sedang berlangsung'}
                      </p>
                      <h2 className="mt-1 text-2xl font-bold tracking-[-0.02em] text-white sm:text-[1.75rem]">
                        {formatDisplayTitle(exam)}
                      </h2>
                      <p className="mt-1.5 text-sm text-primary-100">{metaLine}</p>
                    </div>

                    <button
                      type="button"
                      onClick={() => setSelectedExamGroupId(exam_group.id)}
                      className="inline-flex min-h-[44px] shrink-0 items-center justify-center rounded-xl bg-warning-400 px-6 py-3 text-sm font-semibold text-surface-900 transition-colors hover:bg-warning-500 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-white"
                    >
                      {isInProgress ? 'Lanjutkan ujian' : 'Mulai ujian'}
                    </button>
                  </div>
                );
              })}
            </section>
          )}

          {/* Two-Column Schedule, History & Pre-Exam Notes */}
          <div className="grid grid-cols-1 items-start gap-6 lg:grid-cols-12">
            <div className="space-y-6 lg:col-span-8">
              {items.length === 0 ? (
                <section className="rounded-2xl border border-surface-200 bg-white px-6 py-10 text-center">
                  <h2 className="text-base font-bold text-surface-900">Belum Ada Jadwal Ujian</h2>
                  <p className="mt-1.5 text-sm text-surface-600">
                    Saat ini belum ada sesi ujian yang ditugaskan untuk akun Anda.
                  </p>
                </section>
              ) : (
                <>
                  {/* Upcoming Exams */}
                  <section
                    aria-labelledby="upcoming-heading"
                    className="rounded-2xl border border-surface-200 bg-white"
                  >
                    <div className="border-b border-surface-200 px-6 py-4">
                      <h2 id="upcoming-heading" className="text-base font-bold text-surface-900">
                        Jadwal berikutnya
                      </h2>
                    </div>

                    {upcomingExams.length === 0 ? (
                      <p className="px-6 py-5 text-sm text-surface-600">
                        Tidak ada jadwal ujian mendatang.
                      </p>
                    ) : (
                      <ul className="divide-y divide-surface-200">
                        {upcomingExams.map((item) => (
                          <li
                            key={item.exam_group.id}
                            className="flex flex-col gap-1.5 px-6 py-4 sm:flex-row sm:items-center sm:justify-between sm:gap-4"
                          >
                            <div className="min-w-0">
                              <p className="text-sm font-semibold text-surface-900">
                                {formatDisplayTitle(item.exam)}
                              </p>
                              <p className="mt-0.5 text-xs text-surface-600 sm:text-sm">
                                {formatUpcomingMeta(item)}
                              </p>
                            </div>
                            <span className="shrink-0 text-xs font-medium text-surface-600 sm:text-sm">
                              {formatRelativeDay(item.exam_session.start_time, now)}
                            </span>
                          </li>
                        ))}
                      </ul>
                    )}
                  </section>

                  {/* Exam History */}
                  <section
                    aria-labelledby="history-heading"
                    className="rounded-2xl border border-surface-200 bg-white"
                  >
                    <div className="border-b border-surface-200 px-6 py-4">
                      <h2 id="history-heading" className="text-base font-bold text-surface-900">
                        Riwayat ujian
                      </h2>
                    </div>

                    {historyExams.length === 0 ? (
                      <p className="px-6 py-5 text-sm text-surface-600">
                        Belum ada riwayat ujian yang selesai atau berakhir.
                      </p>
                    ) : (
                      <ul className="divide-y divide-surface-200">
                        {historyExams.map((item) => {
                          const { exam_group, exam, exam_session, grade, manual_pending_count } = item;
                          const isEnded = Boolean(grade?.end_time);
                          const rangeStr = formatHistoryRange(
                            exam_session.start_time,
                            exam_session.end_time
                          );

                          return (
                            <li
                              key={exam_group.id}
                              className="flex flex-col gap-3 px-6 py-4 sm:flex-row sm:items-center sm:justify-between sm:gap-4"
                            >
                              <div className="min-w-0">
                                <p className="text-sm font-semibold text-surface-900">
                                  {formatDisplayTitle(exam)}
                                </p>
                                <p className="mt-0.5 text-xs text-surface-600 sm:text-sm">
                                  {rangeStr}, {exam.duration} menit
                                </p>
                              </div>

                              <div className="flex flex-wrap items-center gap-2 shrink-0">
                                {isEnded ? (
                                  <>
                                    {exam.show_answer === 'Y' && grade.grade !== null && (
                                      <span className="inline-flex items-center rounded-full border border-success-200 bg-success-50 px-3 py-1 text-xs font-semibold text-success-800 tabular-nums">
                                        Nilai {grade.grade}
                                      </span>
                                    )}
                                    {manual_pending_count > 0 && (
                                      <span className="inline-flex items-center rounded-full border border-warning-200 bg-warning-50 px-3 py-1 text-xs font-medium text-warning-800">
                                        Menunggu koreksi
                                      </span>
                                    )}
                                    <Link
                                      to={`/student/exams/${exam_group.id}/result`}
                                      className="inline-flex min-h-[44px] items-center justify-center rounded-lg border border-surface-300 bg-white px-3.5 text-xs font-semibold text-surface-800 transition-colors hover:bg-surface-50"
                                    >
                                      Lihat hasil
                                    </Link>
                                  </>
                                ) : (
                                  <span className="inline-flex items-center rounded-full bg-surface-100 px-3 py-1.5 text-xs font-medium text-surface-700">
                                    Sesi berakhir
                                  </span>
                                )}
                              </div>
                            </li>
                          );
                        })}
                      </ul>
                    )}
                  </section>
                </>
              )}
            </div>

            {/* Right Sidebar Notes */}
            <aside
              aria-labelledby="tips-heading"
              className="rounded-2xl border border-surface-200 bg-white lg:col-span-4"
            >
              <div className="border-b border-surface-200 px-6 py-4">
                <h2 id="tips-heading" className="text-base font-bold text-surface-900">
                  Sebelum mulai
                </h2>
              </div>
              <ul className="space-y-3 px-6 py-4 text-sm text-surface-700 list-disc pl-10">
                {PRE_EXAM_NOTES.map((note) => (
                  <li key={note} className="leading-relaxed">
                    {note}
                  </li>
                ))}
              </ul>
            </aside>
          </div>
        </div>
      )}

      <ExamTokenModal
        examGroupId={selectedExamGroupId}
        open={Boolean(selectedExamGroupId)}
        onClose={() => setSelectedExamGroupId(null)}
      />
    </StudentLayout>
  );
}
