import { ChevronLeftIcon, ChevronRightIcon } from '@heroicons/react/24/outline';

export default function Pagination({ meta, onPageChange }) {
  if (!meta || meta.total === 0) return null;

  const { current_page, last_page, total, per_page } = meta;
  const start = (current_page - 1) * per_page + 1;
  const end = Math.min(current_page * per_page, total);

  return (
    <div className="flex flex-col sm:flex-row items-center justify-between gap-3 px-4 py-3 border-t border-surface-200 bg-surface-50/50 text-sm text-surface-600">
      <div>
        Menampilkan <span className="font-semibold text-surface-900">{start}</span>–
        <span className="font-semibold text-surface-900">{end}</span> dari{' '}
        <span className="font-semibold text-surface-900">{total}</span> data
      </div>

      <div className="flex items-center gap-1.5">
        <button
          type="button"
          disabled={current_page <= 1}
          onClick={() => onPageChange(current_page - 1)}
          className="btn btn-outline btn-sm px-2.5"
        >
          <ChevronLeftIcon className="w-4 h-4" />
        </button>
        <span className="px-3 py-1 text-xs font-semibold text-surface-700">
          Halaman {current_page} / {last_page}
        </span>
        <button
          type="button"
          disabled={current_page >= last_page}
          onClick={() => onPageChange(current_page + 1)}
          className="btn btn-outline btn-sm px-2.5"
        >
          <ChevronRightIcon className="w-4 h-4" />
        </button>
      </div>
    </div>
  );
}
