import { ExclamationTriangleIcon } from '@heroicons/react/24/outline';

export default function CheatWarningModal({ open, message, leaveCount, onClose }) {
  if (!open) return null;

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-surface-900/70 backdrop-blur-xs p-4">
      <div className="bg-white rounded-2xl shadow-2xl max-w-md w-full p-6 border border-danger-200 text-center">
        <div className="w-14 h-14 rounded-full bg-danger-100 text-danger-600 flex items-center justify-center mx-auto mb-4">
          <ExclamationTriangleIcon className="w-8 h-8" />
        </div>
        <h3 className="text-lg font-bold text-surface-900 mb-2">Peringatan Pelanggaran Ujian</h3>
        <p className="text-sm text-surface-600 mb-3">{message}</p>
        <p className="text-xs font-semibold text-danger-600 mb-5">
          Tercatat meninggalkan halaman: {leaveCount}x
        </p>
        <button type="button" onClick={onClose} className="btn btn-danger w-full">
          Saya Mengerti, Kembali ke Ujian
        </button>
      </div>
    </div>
  );
}
