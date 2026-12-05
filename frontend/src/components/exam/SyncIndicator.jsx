import { CloudArrowUpIcon, CheckCircleIcon, ExclamationTriangleIcon } from '@heroicons/react/24/outline';

export default function SyncIndicator({ syncStatus = 'synced', pendingCount = 0, onRetry }) {
  if (syncStatus === 'syncing') {
    return (
      <div className="sync-badge bg-primary-100 text-primary-700">
        <CloudArrowUpIcon className="w-4 h-4 animate-bounce" />
        <span>Menyimpan ({pendingCount})...</span>
      </div>
    );
  }

  if (syncStatus === 'error' || pendingCount > 0) {
    return (
      <button
        type="button"
        onClick={onRetry}
        className="sync-badge sync-badge--unsynced cursor-pointer"
        title="Klik untuk coba sinkronisasi ulang"
      >
        <ExclamationTriangleIcon className="w-4 h-4" />
        <span>{pendingCount} jawaban belum tersinkron</span>
      </button>
    );
  }

  return (
    <div className="sync-badge sync-badge--synced">
      <CheckCircleIcon className="w-4 h-4" />
      <span>Tersinkron</span>
    </div>
  );
}
