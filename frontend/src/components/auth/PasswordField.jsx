import { useState } from 'react';
import {
  EyeIcon,
  EyeSlashIcon,
  ExclamationTriangleIcon,
  LockClosedIcon,
} from '@heroicons/react/24/outline';

export default function PasswordField({
  id = 'password',
  label = 'Password',
  value,
  onChange,
  placeholder = 'Masukkan password',
  disabled = false,
  required = true,
  inputRef,
  hasError = false,
  errorText = '',
  autoComplete = 'current-password',
}) {
  const [visible, setVisible] = useState(false);
  const [capsLockOn, setCapsLockOn] = useState(false);

  const handleKeyEvent = (e) => {
    if (typeof e.getModifierState === 'function') {
      setCapsLockOn(e.getModifierState('CapsLock'));
    }
  };

  const errorId = errorText ? `${id}-error` : undefined;
  const capsId = capsLockOn ? `${id}-capslock` : undefined;
  const describedBy = [errorId, capsId].filter(Boolean).join(' ') || undefined;

  return (
    <div>
      <label htmlFor={id} className="block text-sm font-medium text-surface-800 mb-1.5">
        {label}
      </label>
      <div className="relative">
        <div className="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3.5">
          <LockClosedIcon aria-hidden="true" className="h-5 w-5 text-surface-500" />
        </div>
        <input
          ref={inputRef}
          id={id}
          name={id}
          type={visible ? 'text' : 'password'}
          value={value}
          onChange={onChange}
          onKeyDown={handleKeyEvent}
          onKeyUp={handleKeyEvent}
          onBlur={() => setCapsLockOn(false)}
          disabled={disabled}
          required={required}
          autoComplete={autoComplete}
          placeholder={placeholder}
          aria-invalid={hasError || Boolean(errorText) || undefined}
          aria-describedby={describedBy}
          className={`auth-input pl-11 pr-12 ${hasError || errorText ? 'auth-input--error' : ''}`}
        />
        <button
          type="button"
          onClick={() => setVisible((prev) => !prev)}
          disabled={disabled}
          aria-label={visible ? 'Sembunyikan password' : 'Tampilkan password'}
          aria-pressed={visible}
          title={visible ? 'Sembunyikan password' : 'Tampilkan password'}
          className="absolute right-1 top-1/2 -translate-y-1/2 flex h-11 w-11 items-center justify-center rounded-lg text-surface-600 hover:bg-surface-100 hover:text-surface-900 transition-colors disabled:opacity-50"
        >
          {visible ? (
            <EyeSlashIcon aria-hidden="true" className="h-5 w-5" />
          ) : (
            <EyeIcon aria-hidden="true" className="h-5 w-5" />
          )}
        </button>
      </div>

      {errorText && (
        <p id={errorId} className="mt-1.5 text-xs font-medium text-danger-700">
          {errorText}
        </p>
      )}

      {capsLockOn && (
        <p
          id={capsId}
          className="mt-1.5 inline-flex items-center gap-1.5 text-xs font-medium text-warning-700"
        >
          <ExclamationTriangleIcon aria-hidden="true" className="h-4 w-4 shrink-0" />
          Caps Lock sedang aktif.
        </p>
      )}
    </div>
  );
}
