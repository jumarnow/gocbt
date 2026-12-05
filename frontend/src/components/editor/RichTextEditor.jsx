import { useEffect, useRef, useState } from 'react';
import { PhotoIcon, CodeBracketIcon } from '@heroicons/react/24/outline';
import { toast } from 'sonner';
import { editorApi } from '../../api/endpoints';

export default function RichTextEditor({ value = '', onChange, placeholder = 'Tulis konten di sini...' }) {
  const editorRef = useRef(null);
  const fileRef = useRef(null);
  const [sourceMode, setSourceMode] = useState(false);
  const [uploading, setUploading] = useState(false);

  useEffect(() => {
    if (!sourceMode && editorRef.current && editorRef.current.innerHTML !== value) {
      editorRef.current.innerHTML = value || '';
    }
  }, [value, sourceMode]);

  const exec = (cmd, arg = null) => {
    document.execCommand(cmd, false, arg);
    if (editorRef.current) {
      onChange(editorRef.current.innerHTML);
    }
  };

  const insertLatex = () => {
    const tex = prompt('Masukkan rumus LaTeX (contoh: \\frac{a}{b} atau x^2 + y^2):');
    if (tex && tex.trim()) {
      exec('insertText', `$${tex.trim()}$`);
    }
  };

  const handleImageUpload = async (e) => {
    const file = e.target.files?.[0];
    e.target.value = '';
    if (!file) return;

    setUploading(true);
    try {
      const data = await editorApi.uploadImage(file);
      if (data?.url) {
        if (sourceMode) {
          onChange((value || '') + `<img src="${data.url}" alt="gambar soal" />`);
        } else {
          editorRef.current?.focus();
          exec('insertImage', data.url);
        }
        toast.success('Gambar berhasil disisipkan.');
      }
    } catch (err) {
      toast.error(err.response?.data?.message || 'Gagal mengunggah gambar.');
    } finally {
      setUploading(false);
    }
  };

  return (
    <div className="rounded-xl border border-surface-200 bg-white overflow-hidden">
      <div className="flex flex-wrap items-center gap-1 px-2.5 py-2 border-b border-surface-200 bg-surface-50 text-xs">
        {!sourceMode && (
          <>
            <button type="button" onClick={() => exec('bold')} className="px-2 py-1 rounded hover:bg-surface-200 font-bold">
              B
            </button>
            <button type="button" onClick={() => exec('italic')} className="px-2 py-1 rounded hover:bg-surface-200 italic">
              I
            </button>
            <button type="button" onClick={() => exec('underline')} className="px-2 py-1 rounded hover:bg-surface-200 underline">
              U
            </button>
            <button type="button" onClick={() => exec('insertUnorderedList')} className="px-2 py-1 rounded hover:bg-surface-200">
              • List
            </button>
            <button type="button" onClick={() => exec('insertOrderedList')} className="px-2 py-1 rounded hover:bg-surface-200">
              1. List
            </button>
            <button type="button" onClick={insertLatex} className="px-2 py-1 rounded hover:bg-surface-200 font-mono text-primary-700">
              ∑ LaTeX
            </button>
          </>
        )}

        <button
          type="button"
          disabled={uploading}
          onClick={() => fileRef.current?.click()}
          className="inline-flex items-center gap-1 px-2 py-1 rounded hover:bg-surface-200 text-surface-700"
        >
          <PhotoIcon className="w-4 h-4" />
          {uploading ? 'Mengunggah...' : 'Gambar'}
        </button>

        <input
          ref={fileRef}
          type="file"
          accept="image/jpeg,image/png,image/gif,image/webp"
          onChange={handleImageUpload}
          className="hidden"
        />

        <button
          type="button"
          onClick={() => setSourceMode((v) => !v)}
          className={`ml-auto inline-flex items-center gap-1 px-2 py-1 rounded ${
            sourceMode ? 'bg-primary-100 text-primary-700 font-semibold' : 'hover:bg-surface-200 text-surface-600'
          }`}
        >
          <CodeBracketIcon className="w-4 h-4" />
          HTML
        </button>
      </div>

      {sourceMode ? (
        <textarea
          value={value}
          onChange={(e) => onChange(e.target.value)}
          rows={6}
          placeholder={placeholder}
          className="w-full p-3 font-mono text-xs text-surface-800 outline-none resize-y"
        />
      ) : (
        <div
          ref={editorRef}
          contentEditable
          suppressContentEditableWarning
          onInput={(e) => onChange(e.currentTarget.innerHTML)}
          data-placeholder={placeholder}
          className="min-h-[140px] max-h-80 overflow-y-auto p-3 text-sm text-surface-800 outline-none [&_img]:max-h-48 [&_img]:rounded-lg [&_img]:my-2"
        />
      )}
    </div>
  );
}
