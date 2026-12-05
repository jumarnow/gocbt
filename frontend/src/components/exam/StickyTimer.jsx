import { ClockIcon } from '@heroicons/react/24/outline';

export default function StickyTimer({ remainingMs = 0 }) {
  const totalSeconds = Math.max(0, Math.floor(remainingMs / 1000));
  const h = Math.floor(totalSeconds / 3600);
  const m = Math.floor((totalSeconds % 3600) / 60);
  const s = totalSeconds % 60;

  const formatted = `${String(h).padStart(2, '0')}:${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`;

  let variant = '';
  if (totalSeconds <= 60) {
    variant = 'timer-badge--danger';
  } else if (totalSeconds <= 300) {
    variant = 'timer-badge--warning';
  }

  return (
    <div className={`timer-badge ${variant}`}>
      <ClockIcon className="w-5 h-5" />
      <span>{formatted}</span>
    </div>
  );
}
