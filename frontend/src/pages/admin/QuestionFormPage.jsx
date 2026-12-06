import { useEffect, useMemo, useState } from 'react';
import { Link, useNavigate, useParams } from 'react-router-dom';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  ArrowLeftIcon,
  CheckIcon,
  EyeIcon,
  PhotoIcon,
  PlusIcon,
  TrashIcon,
  XMarkIcon,
} from '@heroicons/react/24/outline';
import { toast } from 'sonner';
import AdminLayout from '../../components/layout/AdminLayout';
import RichTextEditor from '../../components/editor/RichTextEditor';
import Modal from '../../components/common/Modal';
import RichHtmlMath from '../../components/common/RichHtmlMath';
import AnswerOptions from '../../components/exam/AnswerOptions';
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
  const [previewOpen, setPreviewOpen] = useState(false);
  const [previewAns, setPreviewAns] = useState(null);

  const mainImagePreview = useMemo(
    () => (imageFile ? URL.createObjectURL(imageFile) : null),
    [imageFile]
  );
  useEffect(() => {
    return () => {
      if (mainImagePreview) URL.revokeObjectURL(mainImagePreview);
    };
  }, [mainImagePreview]);

  const optImagePreviews = useMemo(
    () => optFiles.map((f) => (f ? URL.createObjectURL(f) : null)),
    [optFiles]
  );
  useEffect(() => {
    return () => {
      optImagePreviews.forEach((url) => {
        if (url) URL.revokeObjectURL(url);
      });
    };
  }, [optImagePreviews]);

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

  const openPreview = () => {
    setPreviewAns(type === 'pg_kompleks' || type === 'menjodohkan' ? [] : '');
    setPreviewOpen(true);
  };

  const activeMainImageSrc =
    mainImagePreview || (existingImage && !removeImage ? `/storage/questions/${existingImage}` : null);

  const previewQuestion = useMemo(() => {
    const mappedOptions = options
      .map((text, idx) => {
        const imgSrc =
          optImagePreviews[idx] ||
          (existingOptImgs[idx] && !removeOptImgs[idx] ? existingOptImgs[idx] : null);
        return {
          index: idx + 1,
          text,
          image: imgSrc,
        };
      })
      .filter((o) => o.text.trim() !== '' || Boolean(o.image));

    const validPairs = pairs.filter((p) => p.premis.trim() || p.respon.trim());
    return {
      type,
      options: mappedOptions,
      premises: validPairs.map((p) => p.premis),
      responses: validPairs.map((p) => p.respon),
    };
  }, [type, options, optImagePreviews, existingOptImgs, removeOptImgs, pairs]);

  const selectedLessonTitle =
    lessons.find((l) => String(l.id) === String(lessonId))?.title || 'Belum dipilih';
  const selectedClassroomTitle =
    classrooms.find((c) => String(c.id) === String(classroomId))?.title || 'Umum';
  const typeLabelMap = {
    pg: 'Pilihan Ganda',
    pg_kompleks: 'PG Kompleks',
    benar_salah: 'Benar / Salah',
    menjodohkan: 'Menjodohkan',
    isian: 'Isian Singkat',
    uraian: 'Uraian / Esai',
  };

  const keySummary = useMemo(() => {
    if (type === 'pg') {
      const idx = Number(pgAns) - 1;
      return idx >= 0 ? `Opsi ${String.fromCharCode(65 + idx)}` : '-';
    }
    if (type === 'pg_kompleks') {
      return pgKompleksAns.length > 0
        ? [...pgKompleksAns]
            .sort()
            .map((v) => `Opsi ${String.fromCharCode(64 + Number(v))}`)
            .join(', ')
        : '-';
    }
    if (type === 'benar_salah') return bsAns === 'salah' ? 'Salah' : 'Benar';
    if (type === 'menjodohkan') {
      const valid = pairs.filter((p) => p.premis.trim() && p.respon.trim());
      return valid.length > 0 ? valid.map((p) => `${p.premis} = ${p.respon}`).join(' | ') : '-';
    }
    return textAns.trim() || '-';
  }, [type, pgAns, pgKompleksAns, bsAns, pairs, textAns]);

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
        className="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start"
      >
        {/* Left Column: Question Content & Options */}
        <div className="lg:col-span-8 space-y-6">
          <div className="card p-6 space-y-5">
            <div>
              <div className="flex items-center justify-between mb-1.5">
                <label className="block text-sm font-bold text-surface-900">Pertanyaan / Soal</label>
                <span className="text-xs text-surface-400">Mendukung format teks &amp; rumus LaTeX</span>
              </div>
              <RichTextEditor value={questionHtml} onChange={setQuestionHtml} />
            </div>

            <div className="pt-2 border-t border-surface-100">
              <label className="block text-sm font-semibold text-surface-800 mb-2">
                Gambar Utama Soal <span className="font-normal text-surface-400">(Opsional)</span>
              </label>

              {(() => {
                const activeMainSrc =
                  mainImagePreview || (existingImage && !removeImage ? `/storage/questions/${existingImage}` : null);
                return (
                  <div className="flex flex-wrap items-center gap-4">
                    <label className="inline-flex items-center gap-2 px-3.5 py-2 rounded-xl border border-dashed border-surface-300 bg-surface-50 hover:bg-surface-100 hover:border-primary-400 text-sm font-medium text-surface-700 cursor-pointer transition-colors">
                      <PhotoIcon className="w-4 h-4 text-primary-600" />
                      <span>{activeMainSrc ? 'Ganti Gambar' : 'Pilih Gambar Soal'}</span>
                      <input
                        type="file"
                        accept="image/*"
                        className="hidden"
                        onClick={(e) => {
                          e.currentTarget.value = '';
                        }}
                        onChange={(e) => {
                          const file = e.target.files?.[0] || null;
                          if (file) {
                            setImageFile(file);
                            setRemoveImage(false);
                          }
                        }}
                      />
                    </label>

                    {activeMainSrc ? (
                      <div className="flex items-center gap-3 p-2 pr-3 rounded-xl border border-surface-200 bg-surface-50">
                        <img
                          src={activeMainSrc}
                          alt="Preview soal"
                          className="h-14 w-auto max-w-[140px] object-contain rounded-lg bg-white border border-surface-200"
                        />
                        <div className="text-xs space-y-1">
                          <p className="font-medium text-surface-700 truncate max-w-[180px]">
                            {imageFile ? imageFile.name : 'Gambar terpasang'}
                          </p>
                          <button
                            type="button"
                            onClick={() => {
                              setImageFile(null);
                              if (existingImage) setRemoveImage(true);
                            }}
                            className="inline-flex items-center gap-1 text-danger-600 hover:text-danger-700 font-medium cursor-pointer"
                          >
                            <TrashIcon className="w-3.5 h-3.5" />
                            Hapus Gambar
                          </button>
                        </div>
                      </div>
                    ) : (
                      <span className="text-xs text-surface-400">Format JPG, PNG, atau WebP.</span>
                    )}
                  </div>
                );
              })()}
            </div>
          </div>

          {/* Dynamic Answer / Options Section */}
          <div className="card p-6">
            {(type === 'pg' || type === 'pg_kompleks') && (
              <div className="space-y-3">
                <div className="flex flex-wrap items-center justify-between gap-2 pb-2 border-b border-surface-100">
                  <div>
                    <h3 className="text-sm font-bold text-surface-900">Pilihan Jawaban &amp; Kunci</h3>
                    <p className="text-xs text-surface-500">
                      {type === 'pg'
                        ? 'Klik huruf opsi (A–E) untuk menandai 1 jawaban benar.'
                        : 'Klik huruf opsi untuk menandai satu atau lebih jawaban benar.'}
                    </p>
                  </div>
                  <span className="text-xs font-medium px-2.5 py-1 rounded-full bg-surface-100 text-surface-600">
                    {type === 'pg' ? 'Pilihan Tunggal' : `${pgKompleksAns.length} Kunci Dipilih`}
                  </span>
                </div>

                <div className="space-y-2.5 pt-1">
                  {options.map((opt, idx) => {
                    const numStr = String(idx + 1);
                    const labelChar = String.fromCharCode(65 + idx);
                    const checked =
                      type === 'pg' ? pgAns === numStr : pgKompleksAns.includes(numStr);
                    const activeOptSrc =
                      optImagePreviews[idx] ||
                      (existingOptImgs[idx] && !removeOptImgs[idx]
                        ? `/storage/questions/${existingOptImgs[idx]}`
                        : null);

                    return (
                      <div
                        key={idx}
                        className={`p-3 rounded-xl border transition-all ${
                          checked
                            ? 'border-success-500 bg-success-50/40 ring-1 ring-success-500/20'
                            : 'border-surface-200 bg-white hover:border-surface-300'
                        }`}
                      >
                        <div className="flex items-center gap-2.5">
                          <button
                            type="button"
                            onClick={() =>
                              type === 'pg' ? setPgAns(numStr) : toggleKompleks(numStr)
                            }
                            title={`Jadikan Opsi ${labelChar} sebagai kunci jawaban`}
                            className={`h-9 w-9 shrink-0 rounded-lg font-bold text-sm flex items-center justify-center border transition-all cursor-pointer ${
                              checked
                                ? 'bg-success-600 border-success-600 text-white shadow-xs'
                                : 'bg-surface-50 border-surface-300 text-surface-600 hover:border-primary-400 hover:text-primary-600'
                            }`}
                          >
                            {checked ? <CheckIcon className="w-4 h-4 stroke-[2.5]" /> : labelChar}
                          </button>

                          <div className="flex-1 min-w-0">
                            <input
                              type="text"
                              className="form-input py-2"
                              value={opt}
                              onChange={(e) => {
                                const next = [...options];
                                next[idx] = e.target.value;
                                setOptions(next);
                              }}
                              placeholder={`Teks pilihan ${labelChar}...`}
                            />
                          </div>

                          {checked && (
                            <span className="hidden sm:inline-flex items-center px-2 py-0.5 rounded-md text-[11px] font-semibold bg-success-100 text-success-700 shrink-0">
                              Kunci
                            </span>
                          )}

                          <label
                            title={`Upload gambar untuk Opsi ${labelChar}`}
                            className="inline-flex items-center gap-1.5 px-2.5 py-2 rounded-lg border border-surface-200 bg-surface-50 hover:bg-surface-100 text-xs font-medium text-surface-600 hover:text-surface-900 cursor-pointer shrink-0 transition-colors"
                          >
                            <PhotoIcon className="w-4 h-4 text-surface-500" />
                            <span className="hidden md:inline">
                              {activeOptSrc ? 'Ganti' : 'Gambar'}
                            </span>
                            <input
                              type="file"
                              accept="image/*"
                              className="hidden"
                              onClick={(e) => {
                                e.currentTarget.value = '';
                              }}
                              onChange={(e) => {
                                const file = e.target.files?.[0] || null;
                                if (file) {
                                  const nextFiles = [...optFiles];
                                  nextFiles[idx] = file;
                                  setOptFiles(nextFiles);
                                  const nextRem = [...removeOptImgs];
                                  nextRem[idx] = false;
                                  setRemoveOptImgs(nextRem);
                                }
                              }}
                            />
                          </label>
                        </div>

                        {activeOptSrc && (
                          <div className="mt-2.5 pl-11 flex items-center gap-3">
                            <img
                              src={activeOptSrc}
                              alt={`Opsi ${labelChar}`}
                              className="h-14 w-auto max-w-[140px] object-contain rounded-lg border border-surface-200 bg-white"
                            />
                            <div className="text-xs space-y-0.5">
                              <p className="text-surface-600 truncate max-w-[200px]">
                                {optFiles[idx] ? optFiles[idx].name : `Gambar Opsi ${labelChar}`}
                              </p>
                              <button
                                type="button"
                                onClick={() => {
                                  const nextFiles = [...optFiles];
                                  nextFiles[idx] = null;
                                  setOptFiles(nextFiles);
                                  if (existingOptImgs[idx]) {
                                    const nextRem = [...removeOptImgs];
                                    nextRem[idx] = true;
                                    setRemoveOptImgs(nextRem);
                                  }
                                }}
                                className="inline-flex items-center gap-1 text-danger-600 hover:text-danger-700 font-medium cursor-pointer"
                              >
                                <XMarkIcon className="w-3.5 h-3.5" />
                                Hapus gambar
                              </button>
                            </div>
                          </div>
                        )}
                      </div>
                    );
                  })}
                </div>
              </div>
            )}

            {type === 'benar_salah' && (
              <div className="space-y-3">
                <label className="block text-sm font-bold text-surface-900">Kunci Jawaban</label>
                <div className="grid grid-cols-2 gap-3 max-w-md">
                  {['benar', 'salah'].map((v) => (
                    <label
                      key={v}
                      className={`flex items-center justify-center gap-2 px-4 py-3 rounded-xl border cursor-pointer capitalize transition-all ${
                        bsAns === v
                          ? 'border-success-500 bg-success-50/50 text-success-800 font-semibold ring-1 ring-success-500/20'
                          : 'border-surface-200 hover:border-surface-300 text-surface-700'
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
              <div className="space-y-3">
                <div className="flex items-center justify-between pb-2 border-b border-surface-100">
                  <div>
                    <h3 className="text-sm font-bold text-surface-900">Pasangan Premis &amp; Respon</h3>
                    <p className="text-xs text-surface-500">Isi pasangan kiri (premis) dan padanannya di kanan (respon).</p>
                  </div>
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
                  <div key={idx} className="grid grid-cols-1 sm:grid-cols-12 gap-2 items-center">
                    <span className="hidden sm:flex sm:col-span-1 h-8 w-8 items-center justify-center rounded-lg bg-surface-100 text-xs font-bold text-surface-600">
                      {idx + 1}
                    </span>
                    <input
                      type="text"
                      className="form-input sm:col-span-5 py-2"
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
                      className="form-input sm:col-span-5 py-2"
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
                      className="btn btn-outline btn-sm px-2 sm:col-span-1 justify-center"
                    >
                      <TrashIcon className="w-4 h-4 text-danger-600" />
                    </button>
                  </div>
                ))}
              </div>
            )}

            {(type === 'isian' || type === 'uraian') && (
              <div className="space-y-2">
                <label className="block text-sm font-bold text-surface-900">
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
          </div>
        </div>

        {/* Right Column: Sticky Metadata & Actions */}
        <div className="lg:col-span-4 lg:sticky lg:top-20 space-y-5">
          <div className="card p-5 space-y-4">
            <h3 className="text-sm font-bold text-surface-900 pb-2 border-b border-surface-100">
              Pengaturan Soal
            </h3>

            <div>
              <label className="block text-xs font-semibold text-surface-600 mb-1">Mata Pelajaran</label>
              <select
                className="form-select py-2"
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
              <label className="block text-xs font-semibold text-surface-600 mb-1">Kelas (Opsional)</label>
              <select
                className="form-select py-2"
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

            <div className="grid grid-cols-2 lg:grid-cols-1 gap-3">
              <div>
                <label className="block text-xs font-semibold text-surface-600 mb-1">Tipe Soal</label>
                <select className="form-select py-2" value={type} onChange={(e) => setType(e.target.value)}>
                  <option value="pg">Pilihan Ganda</option>
                  <option value="pg_kompleks">PG Kompleks</option>
                  <option value="benar_salah">Benar / Salah</option>
                  <option value="menjodohkan">Menjodohkan</option>
                  <option value="isian">Isian Singkat</option>
                  <option value="uraian">Uraian / Esai</option>
                </select>
              </div>

              <div>
                <label className="block text-xs font-semibold text-surface-600 mb-1">Tingkat Kesulitan</label>
                <select
                  className="form-select py-2"
                  value={difficulty}
                  onChange={(e) => setDifficulty(e.target.value)}
                >
                  <option value="">Tidak ditentukan</option>
                  <option value="mudah">Mudah</option>
                  <option value="sedang">Sedang</option>
                  <option value="sulit">Sulit</option>
                </select>
              </div>
            </div>

            <div>
              <label className="block text-xs font-semibold text-surface-600 mb-1">Kompetensi / KD</label>
              <input
                type="text"
                className="form-input py-2"
                value={kompetensi}
                onChange={(e) => setKompetensi(e.target.value)}
                placeholder="Contoh: KD 3.1"
              />
            </div>

            <div className="pt-3 border-t border-surface-100 space-y-3">
              {!isEdit && (
                <label className="flex items-center gap-2 text-sm text-surface-600 cursor-pointer">
                  <input
                    type="checkbox"
                    checked={addMore}
                    onChange={(e) => setAddMore(e.target.checked)}
                  />
                  Simpan &amp; Tambah Soal Lagi
                </label>
              )}

              <div className="flex flex-col gap-2">
                <button
                  type="button"
                  onClick={openPreview}
                  className="btn btn-outline w-full justify-center"
                >
                  <EyeIcon className="w-4 h-4" />
                  Preview Soal
                </button>
                <button type="submit" disabled={saveMutation.isPending} className="btn btn-primary w-full justify-center">
                  {saveMutation.isPending ? 'Menyimpan...' : 'Simpan Soal'}
                </button>
                <Link to={`${basePath}/questions`} className="btn btn-outline w-full justify-center">
                  Batal
                </Link>
              </div>
            </div>
          </div>
        </div>
      </form>

      <Modal
        open={previewOpen}
        onClose={() => setPreviewOpen(false)}
        title="Preview Tampilan Soal (Siswa)"
        maxWidth="max-w-3xl"
      >
        <div className="space-y-5">
          <div className="flex flex-wrap items-center gap-2 text-xs">
            <span className="px-2.5 py-1 rounded-full bg-primary-50 text-primary-700 font-semibold">
              {selectedLessonTitle}
            </span>
            <span className="px-2.5 py-1 rounded-full bg-surface-100 text-surface-700 font-medium">
              {selectedClassroomTitle}
            </span>
            <span className="px-2.5 py-1 rounded-full bg-surface-100 text-surface-700 font-medium">
              {typeLabelMap[type] || type}
            </span>
            {difficulty && (
              <span className="px-2.5 py-1 rounded-full bg-surface-100 text-surface-700 capitalize font-medium">
                {difficulty}
              </span>
            )}
            {kompetensi.trim() && (
              <span className="px-2.5 py-1 rounded-full bg-surface-100 text-surface-600">
                {kompetensi.trim()}
              </span>
            )}
          </div>

          <div className="p-5 rounded-xl border border-surface-200 bg-white space-y-4">
            {questionHtml?.trim() ? (
              <RichHtmlMath html={questionHtml} className="text-surface-900" />
            ) : (
              <p className="text-sm italic text-surface-400">Belum ada teks pertanyaan.</p>
            )}

            {activeMainImageSrc && (
              <img
                src={activeMainImageSrc}
                alt="Gambar utama soal"
                className="max-h-72 rounded-xl border border-surface-200"
              />
            )}
          </div>

          <AnswerOptions question={previewQuestion} value={previewAns} onChange={setPreviewAns} />

          <div className="p-3.5 rounded-xl border border-success-200 bg-success-50/70 flex flex-wrap items-center justify-between gap-2 text-xs">
            <div>
              <span className="font-bold text-success-800">Kunci Jawaban Form: </span>
              <span className="text-success-700">{keySummary}</span>
            </div>
            <button
              type="button"
              onClick={() => setPreviewOpen(false)}
              className="btn btn-outline btn-sm bg-white"
            >
              Tutup Preview
            </button>
          </div>
        </div>
      </Modal>
    </AdminLayout>
  );
}
