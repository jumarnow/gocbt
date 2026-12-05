import { useEffect, useMemo, useState } from 'react';
import { Link, useNavigate, useParams } from 'react-router-dom';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { ArrowLeftIcon, PlusIcon, TrashIcon } from '@heroicons/react/24/outline';
import { toast } from 'sonner';
import AdminLayout from '../../components/layout/AdminLayout';
import RichTextEditor from '../../components/editor/RichTextEditor';
import { createBackofficeApi } from '../../api/endpoints';
import { useAuthStore } from '../../stores/useAuthStore';

export default function QuestionFormPage() {
  const { id } = useParams();
  const isEdit = Boolean(id);
  const navigate = useNavigate();
  const queryClient = useQueryClient();

  const { user } = useAuthStore();
  const role = user?.role || 'admin';
  const basePath = role === 'guru' ? '/guru' : '/admin';
  const boApi = useMemo(() => createBackofficeApi(role), [role]);

  const [lessonId, setLessonId] = useState('');
  const [classroomId, setClassroomId] = useState('');
  const [type, setType] = useState('pg');
  const [difficulty, setDifficulty] = useState('mudah');
  const [kompetensi, setKompetensi] = useState('');
  const [questionHtml, setQuestionHtml] = useState('');

  const [imageFile, setImageFile] = useState(null);
  const [existingImage, setExistingImage] = useState(null);
  const [removeImage, setRemoveImage] = useState(false);

  const [options, setOptions] = useState(['', '', '', '', '']);
  const [optFiles, setOptFiles] = useState([null, null, null, null, null]);
  const [existingOptImgs, setExistingOptImgs] = useState([null, null, null, null, null]);
  const [removeOptImgs, setRemoveOptImgs] = useState([false, false, false, false, false]);

  // Dynamic answers per type
  const [pgAns, setPgAns] = useState('1');
  const [pgKompleksAns, setPgKompleksAns] = useState(['1']);
  const [bsAns, setBsAns] = useState('benar');
  const [pairs, setPairs] = useState([
    { premis: '', respon: '' },
    { premis: '', respon: '' },
  ]);
  const [textAns, setTextAns] = useState('');
  const [addMore, setAddMore] = useState(false);

  const { data: lessons = [] } = useQuery({
    queryKey: ['bo-lessons', role],
    queryFn: boApi.listLessonsForSelect,
  });

  const { data: classrooms = [] } = useQuery({
    queryKey: ['bo-classrooms', role],
    queryFn: boApi.listClassroomsForSelect,
  });

  const { data: existingQuestion } = useQuery({
    queryKey: ['question-detail', role, id],
    queryFn: () => boApi.getQuestion(id),
    enabled: isEdit,
  });

  useEffect(() => {
    if (!isEdit && lessons.length > 0 && !lessonId) {
      setLessonId(String(lessons[0].id));
    }
  }, [isEdit, lessons, lessonId]);

  useEffect(() => {
    if (!existingQuestion) return;
    setLessonId(existingQuestion.lesson_id ? String(existingQuestion.lesson_id) : '');
    setClassroomId(existingQuestion.classroom_id ? String(existingQuestion.classroom_id) : '');
    setType(existingQuestion.type || 'pg');
    setDifficulty(existingQuestion.difficulty || '');
    setKompetensi(existingQuestion.kompetensi || '');
    setQuestionHtml(existingQuestion.question || '');
    setExistingImage(existingQuestion.image || null);
    setOptions([
      existingQuestion.option_1 || '',
      existingQuestion.option_2 || '',
      existingQuestion.option_3 || '',
      existingQuestion.option_4 || '',
      existingQuestion.option_5 || '',
    ]);
    setExistingOptImgs([
      existingQuestion.option_1_image || null,
      existingQuestion.option_2_image || null,
      existingQuestion.option_3_image || null,
      existingQuestion.option_4_image || null,
      existingQuestion.option_5_image || null,
    ]);

    let ans = existingQuestion.answer;
    if (typeof ans === 'string') {
      try {
        ans = JSON.parse(ans);
      } catch {
        // ignore
      }
    }
    if (existingQuestion.type === 'pg' && Array.isArray(ans) && ans[0]) {
      setPgAns(String(ans[0]));
    } else if (existingQuestion.type === 'pg_kompleks' && Array.isArray(ans)) {
      setPgKompleksAns(ans.map(String));
    } else if (existingQuestion.type === 'benar_salah' && Array.isArray(ans) && ans[0]) {
      setBsAns(String(ans[0]).toLowerCase());
    } else if (existingQuestion.type === 'menjodohkan' && Array.isArray(ans) && ans.length > 0) {
      setPairs(ans.map((p) => ({ premis: p.premis || '', respon: p.respon || '' })));
    } else if (Array.isArray(ans) && ans[0]) {
      setTextAns(String(ans[0]));
    }
  }, [existingQuestion]);

  const saveMutation = useMutation({
    mutationFn: () => {
      const fd = new FormData();
      fd.append('lesson_id', lessonId);
      if (classroomId) fd.append('classroom_id', classroomId);
      fd.append('type', type);
      if (difficulty) fd.append('difficulty', difficulty);
      if (kompetensi.trim()) fd.append('kompetensi', kompetensi.trim());
      fd.append('question', questionHtml);

      if (imageFile) fd.append('image', imageFile);
      if (removeImage) fd.append('remove_image', '1');

      for (let i = 0; i < 5; i++) {
        fd.append(`option_${i + 1}`, options[i] || '');
        if (optFiles[i]) fd.append(`option_${i + 1}_image`, optFiles[i]);
        if (removeOptImgs[i]) fd.append(`remove_option_${i + 1}_image`, '1');
      }

      let answerPayload = [];
      if (type === 'pg') answerPayload = [pgAns];
      else if (type === 'pg_kompleks') answerPayload = pgKompleksAns;
      else if (type === 'benar_salah') answerPayload = [bsAns];
      else if (type === 'menjodohkan') {
        answerPayload = pairs.filter((p) => p.premis.trim() && p.respon.trim());
      } else if (type === 'isian' || type === 'uraian') {
        answerPayload = textAns.trim() ? [textAns.trim()] : [];
      }
      fd.append('answer', JSON.stringify(answerPayload));

      return isEdit ? boApi.updateQuestion(id, fd) : boApi.createQuestion(fd);
    },
    onSuccess: (res) => {
      toast.success(res.message || 'Soal disimpan.');
      queryClient.invalidateQueries({ queryKey: ['questions'] });
      if (!isEdit && addMore) {
        setQuestionHtml('');
        setOptions(['', '', '', '', '']);
        setImageFile(null);
        setOptFiles([null, null, null, null, null]);
        setTextAns('');
      } else {
        navigate(`${basePath}/questions`);
      }
    },
    onError: (err) => {
      toast.error(err.response?.data?.message || 'Gagal menyimpan soal.');
    },
  });

  const toggleKompleks = (val) => {
    setPgKompleksAns((prev) =>
      prev.includes(val) ? prev.filter((x) => x !== val) : [...prev, val]
    );
  };

  return (
    <AdminLayout title={isEdit ? 'Edit Soal' : 'Tambah Soal Baru'}>
      <div className="mb-4">
        <Link
          to={`${basePath}/questions`}
          className="inline-flex items-center gap-1.5 text-sm font-medium text-surface-500 hover:text-surface-900"
        >
          <ArrowLeftIcon className="w-4 h-4" />
          Kembali ke Bank Soal
        </Link>
      </div>

      <form
        onSubmit={(e) => {
          e.preventDefault();
          saveMutation.mutate();
        }}
        className="card p-6 space-y-6"
      >
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-5 gap-4">
          <div>
            <label className="block text-sm font-medium text-surface-700 mb-1">Mata Pelajaran</label>
            <select
              className="form-select"
              value={lessonId}
              onChange={(e) => setLessonId(e.target.value)}
              required
            >
              <option value="">Pilih Mapel</option>
              {lessons.map((l) => (
                <option key={l.id} value={l.id}>
                  {l.title}
                </option>
              ))}
            </select>
          </div>

          <div>
            <label className="block text-sm font-medium text-surface-700 mb-1">Kelas (Opsional)</label>
            <select
              className="form-select"
              value={classroomId}
              onChange={(e) => setClassroomId(e.target.value)}
            >
              <option value="">Umum (Semua Kelas)</option>
              {classrooms.map((c) => (
                <option key={c.id} value={c.id}>
                  {c.title}
                </option>
              ))}
            </select>
          </div>

          <div>
            <label className="block text-sm font-medium text-surface-700 mb-1">Tipe Soal</label>
            <select className="form-select" value={type} onChange={(e) => setType(e.target.value)}>
              <option value="pg">Pilihan Ganda</option>
              <option value="pg_kompleks">PG Kompleks</option>
              <option value="benar_salah">Benar / Salah</option>
              <option value="menjodohkan">Menjodohkan</option>
              <option value="isian">Isian Singkat</option>
              <option value="uraian">Uraian / Esai</option>
            </select>
          </div>

          <div>
            <label className="block text-sm font-medium text-surface-700 mb-1">Tingkat Kesulitan</label>
            <select
              className="form-select"
              value={difficulty}
              onChange={(e) => setDifficulty(e.target.value)}
            >
              <option value="">Tidak ditentukan</option>
              <option value="mudah">Mudah</option>
              <option value="sedang">Sedang</option>
              <option value="sulit">Sulit</option>
            </select>
          </div>

          <div>
            <label className="block text-sm font-medium text-surface-700 mb-1">Kompetensi / KD</label>
            <input
              type="text"
              className="form-input"
              value={kompetensi}
              onChange={(e) => setKompetensi(e.target.value)}
              placeholder="Contoh: KD 3.1"
            />
          </div>
        </div>

        <div>
          <label className="block text-sm font-medium text-surface-700 mb-1">Pertanyaan / Soal</label>
          <RichTextEditor value={questionHtml} onChange={setQuestionHtml} />
        </div>

        <div>
          <label className="block text-sm font-medium text-surface-700 mb-1">
            Gambar Utama Soal (Opsional)
          </label>
          <div className="flex flex-wrap items-center gap-4">
            <input
              type="file"
              accept="image/*"
              onChange={(e) => {
                setImageFile(e.target.files?.[0] || null);
                setRemoveImage(false);
              }}
              className="text-sm text-surface-600"
            />
            {existingImage && !removeImage && (
              <div className="flex items-center gap-2">
                <img
                  src={`/storage/questions/${existingImage}`}
                  alt="soal"
                  className="h-14 rounded border border-surface-200"
                />
                <button
                  type="button"
                  onClick={() => setRemoveImage(true)}
                  className="text-xs text-danger-600 hover:underline"
                >
                  Hapus Gambar
                </button>
              </div>
            )}
          </div>
        </div>

        {/* Dynamic Answer / Options Section */}
        {(type === 'pg' || type === 'pg_kompleks') && (
          <div className="space-y-3 border-t border-surface-200 pt-5">
            <h3 className="text-sm font-bold text-surface-900">
              Pilihan Jawaban & Kunci ({type === 'pg' ? 'Pilih 1 benar' : 'Centang semua yang benar'})
            </h3>
            {options.map((opt, idx) => {
              const numStr = String(idx + 1);
              const labelChar = String.fromCharCode(65 + idx);
              const checked =
                type === 'pg' ? pgAns === numStr : pgKompleksAns.includes(numStr);

              return (
                <div key={idx} className="p-3 rounded-xl border border-surface-200 bg-surface-50/50 space-y-2">
                  <div className="flex items-center gap-3">
                    <label className="inline-flex items-center gap-2 cursor-pointer shrink-0">
                      <input
                        type={type === 'pg' ? 'radio' : 'checkbox'}
                        name="pg_key"
                        checked={checked}
                        onChange={() => (type === 'pg' ? setPgAns(numStr) : toggleKompleks(numStr))}
                      />
                      <span className="font-bold text-sm text-surface-800">Opsi {labelChar}</span>
                    </label>
                    <input
                      type="text"
                      className="form-input flex-1"
                      value={opt}
                      onChange={(e) => {
                        const next = [...options];
                        next[idx] = e.target.value;
                        setOptions(next);
                      }}
                      placeholder={`Teks pilihan ${labelChar}...`}
                    />
                  </div>
                  <div className="flex items-center gap-3 pl-16 text-xs">
                    <input
                      type="file"
                      accept="image/*"
                      onChange={(e) => {
                        const nextFiles = [...optFiles];
                        nextFiles[idx] = e.target.files?.[0] || null;
                        setOptFiles(nextFiles);
                      }}
                    />
                    {existingOptImgs[idx] && !removeOptImgs[idx] && (
                      <div className="flex items-center gap-2">
                        <img
                          src={`/storage/questions/${existingOptImgs[idx]}`}
                          alt={labelChar}
                          className="h-10 rounded border"
                        />
                        <button
                          type="button"
                          onClick={() => {
                            const next = [...removeOptImgs];
                            next[idx] = true;
                            setRemoveOptImgs(next);
                          }}
                          className="text-danger-600 hover:underline"
                        >
                          Hapus
                        </button>
                      </div>
                    )}
                  </div>
                </div>
              );
            })}
          </div>
        )}

        {type === 'benar_salah' && (
          <div className="border-t border-surface-200 pt-5">
            <label className="block text-sm font-bold text-surface-900 mb-2">Kunci Jawaban</label>
            <div className="flex gap-4">
              {['benar', 'salah'].map((v) => (
                <label
                  key={v}
                  className={`flex items-center gap-2 px-4 py-2.5 rounded-xl border cursor-pointer capitalize ${
                    bsAns === v ? 'border-primary-500 bg-primary-50 font-semibold' : 'border-surface-200'
                  }`}
                >
                  <input type="radio" name="bs" checked={bsAns === v} onChange={() => setBsAns(v)} />
                  {v}
                </label>
              ))}
            </div>
          </div>
        )}

        {type === 'menjodohkan' && (
          <div className="border-t border-surface-200 pt-5 space-y-3">
            <div className="flex items-center justify-between">
              <h3 className="text-sm font-bold text-surface-900">Pasangan Premis & Respon</h3>
              <button
                type="button"
                onClick={() => setPairs([...pairs, { premis: '', respon: '' }])}
                className="btn btn-outline btn-sm"
              >
                <PlusIcon className="w-4 h-4" />
                Tambah Pasangan
              </button>
            </div>
            {pairs.map((p, idx) => (
              <div key={idx} className="grid grid-cols-1 sm:grid-cols-11 gap-2 items-center">
                <input
                  type="text"
                  className="form-input sm:col-span-5"
                  placeholder="Premis (kiri)"
                  value={p.premis}
                  onChange={(e) => {
                    const next = [...pairs];
                    next[idx].premis = e.target.value;
                    setPairs(next);
                  }}
                />
                <input
                  type="text"
                  className="form-input sm:col-span-5"
                  placeholder="Respon (kanan)"
                  value={p.respon}
                  onChange={(e) => {
                    const next = [...pairs];
                    next[idx].respon = e.target.value;
                    setPairs(next);
                  }}
                />
                <button
                  type="button"
                  disabled={pairs.length <= 2}
                  onClick={() => setPairs(pairs.filter((_, i) => i !== idx))}
                  className="btn btn-outline btn-sm px-2 sm:col-span-1"
                >
                  <TrashIcon className="w-4 h-4 text-danger-600" />
                </button>
              </div>
            ))}
          </div>
        )}

        {(type === 'isian' || type === 'uraian') && (
          <div className="border-t border-surface-200 pt-5">
            <label className="block text-sm font-bold text-surface-900 mb-1">
              {type === 'isian' ? 'Kunci Jawaban Singkat' : 'Rubrik Penilaian / Referensi Jawaban (Opsional)'}
            </label>
            <textarea
              rows={3}
              className="form-input"
              value={textAns}
              onChange={(e) => setTextAns(e.target.value)}
              placeholder={
                type === 'isian'
                  ? 'Contoh: bit'
                  : 'Contoh: Rubrik penilaian untuk panduan koreksi manual guru...'
              }
            />
          </div>
        )}

        <div className="flex flex-wrap items-center justify-between gap-3 pt-4 border-t border-surface-200">
          {!isEdit ? (
            <label className="inline-flex items-center gap-2 text-sm text-surface-600 cursor-pointer">
              <input
                type="checkbox"
                checked={addMore}
                onChange={(e) => setAddMore(e.target.checked)}
              />
              Simpan & Tambah Soal Lagi
            </label>
          ) : (
            <div />
          )}

          <div className="flex gap-2">
            <Link to={`${basePath}/questions`} className="btn btn-outline">
              Batal
            </Link>
            <button type="submit" disabled={saveMutation.isPending} className="btn btn-primary">
              {saveMutation.isPending ? 'Menyimpan...' : 'Simpan Soal'}
            </button>
          </div>
        </div>
      </form>
    </AdminLayout>
  );
}
