import { ExclamationCircleIcon, ExclamationTriangleIcon } from '@heroicons/react/24/outline';

export default function AuthAlert({ message, variant = 'error' }) {
  if (!message) return null;

  const isWarning = variant === 'warning';
  const Icon = isWarning ? ExclamationTriangleIcon : ExclamationCircleIcon;

  return (
    <div
      role="alert"
      aria-live="polite"
      className={`mb-6 flex items-start gap-3 rounded-lg border px-4 py-3.5 text-sm ${
        isWarning
          ? 'border-warning-300 bg-warning-50 text-warning-900'
          : 'border-danger-300 bg-danger-50 text-danger-800'
      }`}
    >
      <Icon
        aria-hidden="true"
        className={`h-5 w-5 shrink-0 mt-0.5 ${isWarning ? 'text-warning-700' : 'text-danger-700'}`}
      />
      <div className="min-w-0 flex-1">
        <p className="font-semibold leading-5">{isWarning ? 'Sesi Diakhiri' : 'Gagal Masuk'}</p>
        <p className="mt-0.5 leading-5">{message}</p>
      </div>
    </div>
  );
}
