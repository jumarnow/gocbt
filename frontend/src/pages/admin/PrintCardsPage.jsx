import { useEffect, useMemo, useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  PrinterIcon,
  ArrowPathIcon,
  SwatchIcon,
  EyeIcon,
  PhotoIcon,
  QrCodeIcon,
} from '@heroicons/react/24/outline';
import { toast } from 'sonner';
import AdminLayout from '../../components/layout/AdminLayout';
import Modal from '../../components/common/Modal';
import { createBackofficeApi } from '../../api/endpoints';
import { useAuthStore } from '../../stores/useAuthStore';

const EMPTY_ARRAY = [];

function resolveSettingImage(val) {
  if (!val) return null;
  if (/^(https?:|blob:|data:|\/)/i.test(val)) return val;
  return `/storage/settings/${val}`;
}

function ExamCardView({
  student,
  cardConfig,
  setting,
  qrUri,
  secLogoUrl,
  sigUrl,
  fontFamilies = {},
}) {
  const design = cardConfig?.design || {};
  const header = cardConfig?.header || {};
  const fields = cardConfig?.fields || {};
  const extras = cardConfig?.extras || {};

  const appLogoSrc = setting?.app_logo ? `/storage/settings/${setting.app_logo}` : '/logo_yume.png';
  const secondaryLogoSrc = secLogoUrl || resolveSettingImage(design.secondary_logo);
  const signatureSrc = sigUrl || resolveSettingImage(extras.signature_image);
  const fontCss = fontFamilies[design.font_family]?.css || 'Arial, Helvetica, sans-serif';

  return (
    <div
      style={{
        border: `${design.border_width || 1}px ${design.border_style || 'solid'} ${design.border_color || '#333333'}`,
        borderRadius: `${design.border_radius ?? 8}px`,
        fontFamily: fontCss,
        fontSize: `${design.font_size || 11}px`,
        breakInside: 'avoid',
      }}
      className="bg-white overflow-hidden shadow-xs text-surface-900"
    >
      {/* Header Instansi & Logo */}
      <div
        style={{
          backgroundColor: design.header_bg_color || '#ffffff',
          color: design.header_text_color || '#111827',
        }}
        className="px-3 py-2 flex items-center justify-between gap-2 border-b border-surface-200"
      >
        {header.show_logo !== false ? (
          <img src={appLogoSrc} alt="Logo" className="h-7 w-7 object-contain shrink-0" />
        ) : (
          <div className="w-7 shrink-0" />
        )}
        <div className="text-center min-w-0 flex-1">
          <div className="font-bold text-xs uppercase tracking-wide truncate">
            {setting?.app_name || 'YUME CBT'}
          </div>
        </div>
        {secondaryLogoSrc ? (
          <img src={secondaryLogoSrc} alt="Logo Kedua" className="h-7 w-7 object-contain shrink-0" />
        ) : (
          <div className="w-7 shrink-0" />
        )}
      </div>

      {/* Sub-header Judul Kartu */}
      <div
        style={{
          backgroundColor: design.title_bg_color || '#e5e7eb',
          color: design.title_text_color || '#111827',
        }}
        className="px-3 py-1 text-center border-b border-surface-200"
      >
        <div className="font-bold text-[11px] leading-tight">
          {header.card_title || 'KARTU PESERTA UJIAN'}
        </div>
        {header.exam_subtitle && (
          <div className="text-[9.5px] opacity-85 leading-tight">{header.exam_subtitle}</div>
        )}
      </div>

      {/* Body Data Siswa & QR */}
      <div className="p-3 flex justify-between items-center gap-3 text-[11px]">
        <div className="space-y-1 flex-1 min-w-0">
          {fields.show_name !== false && (
            <div className="truncate">
              <span className="font-semibold text-surface-600">Nama:</span>{' '}
              <span className="font-bold text-surface-900">{student.name}</span>
            </div>
          )}
          {fields.show_nisn !== false && (
            <div>
              <span className="font-semibold text-surface-600">NISN:</span>{' '}
              <span className="font-mono font-semibold">{student.nisn}</span>
            </div>
          )}
          {fields.show_class !== false && (
            <div>
              <span className="font-semibold text-surface-600">Kelas:</span>{' '}
              <span>{student.classroom || '-'}</span>
            </div>
          )}
          {fields.show_password !== false && (
            <div>
              <span className="font-semibold text-surface-600">Password:</span>{' '}
              <span className="font-mono">{student.password || '********'}</span>
            </div>
          )}
        </div>

        {extras.show_qr && (
          <div className="shrink-0 flex flex-col items-center">
            {qrUri ? (
              <img src={qrUri} alt="QR" className="w-16 h-16 border border-surface-200 rounded bg-white p-0.5" />
            ) : (
              <div className="w-16 h-16 border border-dashed border-surface-300 rounded bg-surface-50 flex flex-col items-center justify-center text-surface-400">
                <QrCodeIcon className="w-8 h-8" />
                <span className="text-[8px] font-medium">QR</span>
              </div>
            )}
          </div>
        )}
      </div>

      {/* Footer & Optional Signature */}
      {(extras.footer_note || extras.show_signature) && (
        <div className="px-3 pb-2.5 pt-1.5 border-t border-surface-100 flex items-end justify-between gap-2 text-[9.5px] text-surface-500">
          <div className="flex-1 leading-snug">{extras.footer_note || ''}</div>
          {extras.show_signature && (
            <div className="text-center shrink-0 min-w-[90px]">
              <div>{extras.signature_label || 'Panitia Ujian'}</div>
              {signatureSrc ? (
                <img src={signatureSrc} alt="TTD" className="h-7 mx-auto my-0.5 object-contain" />
              ) : (
                <div className="h-6" />
              )}
              {extras.signature_name && (
                <div className="font-semibold text-surface-800">{extras.signature_name}</div>
              )}
            </div>
          )}
        </div>
      )}
    </div>
  );
}

export default function PrintCardsPage() {
  const { user } = useAuthStore();
  const role = user?.role || 'admin';
  const boApi = useMemo(() => createBackofficeApi(role), [role]);
  const queryClient = useQueryClient();

  const [classroomId, setClassroomId] = useState('');
  const [selectedStudentIds, setSelectedStudentIds] = useState([]);
  const [paperSize, setPaperSize] = useState('A4');
  const [cardConfig, setCardConfig] = useState(null);
  const [secLogoFile, setSecLogoFile] = useState(null);
  const [sigFile, setSigFile] = useState(null);
  const [printData, setPrintData] = useState(null);
  const [previewOpen, setPreviewOpen] = useState(false);

  const secLogoPreview = useMemo(
    () => (secLogoFile ? URL.createObjectURL(secLogoFile) : null),
    [secLogoFile]
  );
  useEffect(() => {
    return () => {
      if (secLogoPreview) URL.revokeObjectURL(secLogoPreview);
    };
  }, [secLogoPreview]);

  const sigPreview = useMemo(
    () => (sigFile ? URL.createObjectURL(sigFile) : null),
    [sigFile]
  );
  useEffect(() => {
    return () => {
      if (sigPreview) URL.revokeObjectURL(sigPreview);
    };
  }, [sigPreview]);

  const { data: classrooms = EMPTY_ARRAY } = useQuery({
    queryKey: ['bo-classrooms', role],
    queryFn: boApi.listClassroomsForSelect,
  });

  const { data: cfgData } = useQuery({
    queryKey: ['print-cards-config', role],
    queryFn: boApi.getPrintCardsConfig,
  });

  useEffect(() => {
    if (cfgData?.card_config && !cardConfig) {
      setCardConfig(cfgData.card_config);
      setPaperSize(cfgData.card_config.layout?.paper_size || 'A4');
    }
  }, [cfgData, cardConfig]);

  useEffect(() => {
    if (!classroomId && classrooms.length > 0) {
      setClassroomId(String(classrooms[0].id));
    }
  }, [classroomId, classrooms]);

  const { data: students = EMPTY_ARRAY } = useQuery({
    queryKey: ['print-cards-students', role, classroomId],
    queryFn: () => boApi.getPrintCardStudents(classroomId),
    enabled: Boolean(classroomId),
  });

  useEffect(() => {
    const nextIds = students.map((s) => s.id);
    setSelectedStudentIds((prev) =>
      prev.length === nextIds.length && prev.every((id, i) => id === nextIds[i])
        ? prev
        : nextIds
    );
  }, [students]);

  const saveTemplateMut = useMutation({
    mutationFn: () => {
      const fd = new FormData();
      fd.append('card_config', JSON.stringify(cardConfig));
      if (secLogoFile) fd.append('secondary_logo', secLogoFile);
      if (sigFile) fd.append('signature_image', sigFile);
      return boApi.updatePrintCardTemplate(fd);
    },
    onSuccess: (res) => {
      toast.success(res.message || 'Desain kartu disimpan.');
      setCardConfig(res.data?.card_config);
      setSecLogoFile(null);
      setSigFile(null);
      queryClient.invalidateQueries({ queryKey: ['print-cards-config'] });
    },
    onError: (err) => toast.error(err.response?.data?.message || 'Gagal menyimpan desain.'),
  });

  const resetTemplateMut = useMutation({
    mutationFn: boApi.resetPrintCardTemplate,
    onSuccess: (res) => {
      toast.success(res.message || 'Desain dikembalikan ke default.');
      setCardConfig(res.data?.card_config);
      queryClient.invalidateQueries({ queryKey: ['print-cards-config'] });
    },
  });

  const buildPayload = () => ({
    student_ids: selectedStudentIds,
    paper_size: paperSize,
    card_overrides: cardConfig || {},
  });

  const previewMut = useMutation({
    mutationFn: () => boApi.buildPrintCardsData(buildPayload()),
    onSuccess: (res) => {
      setPrintData(res);
      setPreviewOpen(true);
    },
    onError: (err) => toast.error(err.response?.data?.message || 'Gagal memuat preview kartu.'),
  });

  const printMut = useMutation({
    mutationFn: () => boApi.buildPrintCardsData(buildPayload()),
    onSuccess: (res) => {
      setPrintData(res);
      setPreviewOpen(false);
      setTimeout(() => window.print(), 250);
    },
    onError: (err) => toast.error(err.response?.data?.message || 'Gagal menyiapkan data cetak.'),
  });

  const canEdit = Boolean(cfgData?.can_edit_template);
  const themes = cfgData?.card_metadata?.themes || {};
  const paperSizes = cfgData?.card_metadata?.paper_sizes || {};
  const fontFamilies = cfgData?.card_metadata?.font_families || {};
  const allChecked = students.length > 0 && students.every((s) => selectedStudentIds.includes(s.id));

  const selectedClassroomTitle =
    classrooms.find((c) => String(c.id) === String(classroomId))?.title || 'X IPA 1';
  const liveSampleStudent = useMemo(() => {
    const picked =
      students.find((s) => selectedStudentIds.includes(s.id)) || students[0];
    if (picked) {
      return {
        ...picked,
        classroom: picked.classroom || selectedClassroomTitle,
      };
    }
    return {
      id: 0,
      name: 'Contoh Peserta Ujian',
      nisn: '20260001',
      classroom: selectedClassroomTitle,
      password: 'password123',
    };
  }, [students, selectedStudentIds, selectedClassroomTitle]);

  const applyTheme = (themeKey) => {
    const t = themes[themeKey];
    if (!t || !cardConfig) return;
    setCardConfig({
      ...cardConfig,
      design: { ...cardConfig.design, ...t.design },
    });
  };

  return (
    <>
      <div className="print:hidden">
        <AdminLayout title="Cetak Kartu Peserta Ujian">
          <div className="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
            {/* Left: Selection */}
            <div className="lg:col-span-7 card p-6 space-y-4">
              <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
                <div>
                  <label className="block text-sm font-medium text-surface-700 mb-1">Pilih Kelas</label>
                  <select
                    value={classroomId}
                    onChange={(e) => setClassroomId(e.target.value)}
                    className="form-select"
                  >
                    {classrooms.map((c) => (
                      <option key={c.id} value={c.id}>
                        {c.title}
                      </option>
                    ))}
                  </select>
                </div>
                <div>
                  <label className="block text-sm font-medium text-surface-700 mb-1">Ukuran Kertas</label>
                  <select
                    value={paperSize}
                    onChange={(e) => setPaperSize(e.target.value)}
                    className="form-select"
                  >
                    {Object.entries(paperSizes).map(([k, v]) => (
                      <option key={k} value={k}>
                        {v.label}
                      </option>
                    ))}
                  </select>
                </div>
              </div>

              <div className="flex flex-wrap items-center justify-between gap-2 pt-2">
                <label className="inline-flex items-center gap-2 text-sm font-semibold text-surface-700 cursor-pointer">
                  <input
                    type="checkbox"
                    checked={allChecked}
                    onChange={() =>
                      setSelectedStudentIds(allChecked ? [] : students.map((s) => s.id))
                    }
                  />
                  Pilih Semua ({students.length} siswa)
                </label>

                <div className="flex items-center gap-2">
                  <button
                    type="button"
                    disabled={selectedStudentIds.length === 0 || previewMut.isPending}
                    onClick={() => previewMut.mutate()}
                    className="btn btn-outline"
                  >
                    <EyeIcon className="w-4 h-4" />
                    {previewMut.isPending ? 'Memuat...' : 'Preview'}
                  </button>
                  <button
                    type="button"
                    disabled={selectedStudentIds.length === 0 || printMut.isPending}
                    onClick={() => printMut.mutate()}
                    className="btn btn-primary"
                  >
                    <PrinterIcon className="w-4 h-4" />
                    Cetak ({selectedStudentIds.length} Kartu)
                  </button>
                </div>
              </div>

              <div className="max-h-96 overflow-y-auto divide-y divide-surface-100 border border-surface-200 rounded-xl">
                {students.length === 0 ? (
                  <p className="p-6 text-center text-sm text-surface-400">
                    Tidak ada siswa pada kelas ini.
                  </p>
                ) : (
                  students.map((st) => (
                    <label
                      key={st.id}
                      className="flex items-center justify-between p-3 hover:bg-surface-50 cursor-pointer text-sm"
                    >
                      <span className="flex items-center gap-3">
                        <input
                          type="checkbox"
                          checked={selectedStudentIds.includes(st.id)}
                          onChange={() =>
                            setSelectedStudentIds((prev) =>
                              prev.includes(st.id)
                                ? prev.filter((x) => x !== st.id)
                                : [...prev, st.id]
                            )
                          }
                        />
                        <span className="font-semibold text-surface-900">{st.name}</span>
                      </span>
                      <span className="font-mono text-xs text-surface-500">{st.nisn}</span>
                    </label>
                  ))
                )}
              </div>
            </div>

            {/* Right: Template Settings (Admin) */}
            {cardConfig && (
              <div className="lg:col-span-5 card p-6 space-y-4">
                <div className="flex items-center justify-between">
                  <h2 className="text-base font-bold text-surface-900 flex items-center gap-2">
                    <SwatchIcon className="w-5 h-5 text-primary-600" />
                    Desain Kartu Peserta
                  </h2>
                  {canEdit && (
                    <button
                      type="button"
                      onClick={() => resetTemplateMut.mutate()}
                      className="btn btn-outline btn-sm"
                    >
                      <ArrowPathIcon className="w-4 h-4" />
                      Reset
                    </button>
                  )}
                </div>

                <div>
                  <label className="block text-xs font-semibold text-surface-600 mb-1.5">Tema Kartu</label>
                  <div className="grid grid-cols-2 gap-2">
                    {Object.entries(themes).map(([key, t]) => (
                      <button
                        key={key}
                        type="button"
                        disabled={!canEdit}
                        onClick={() => applyTheme(key)}
                        className={`p-2.5 rounded-xl border text-left text-xs transition-all ${
                          cardConfig.design?.theme === key
                            ? 'border-primary-500 bg-primary-50 font-bold text-primary-800'
                            : 'border-surface-200 hover:bg-surface-50'
                        }`}
                      >
                        {t.label}
                      </button>
                    ))}
                  </div>
                </div>

                <div className="grid grid-cols-2 gap-3 text-xs">
                  <div>
                    <label className="block font-semibold text-surface-600 mb-1">Judul Kartu</label>
                    <input
                      type="text"
                      disabled={!canEdit}
                      className="form-input py-1.5"
                      value={cardConfig.header?.card_title || ''}
                      onChange={(e) =>
                        setCardConfig({
                          ...cardConfig,
                          header: { ...cardConfig.header, card_title: e.target.value },
                        })
                      }
                    />
                  </div>
                  <div>
                    <label className="block font-semibold text-surface-600 mb-1">Subjudul</label>
                    <input
                      type="text"
                      disabled={!canEdit}
                      className="form-input py-1.5"
                      value={cardConfig.header?.exam_subtitle || ''}
                      onChange={(e) =>
                        setCardConfig({
                          ...cardConfig,
                          header: { ...cardConfig.header, exam_subtitle: e.target.value },
                        })
                      }
                    />
                  </div>
                </div>

                <div className="grid grid-cols-2 gap-3 text-xs">
                  <div>
                    <label className="block font-semibold text-surface-600 mb-1">Konten QR Code</label>
                    <select
                      disabled={!canEdit}
                      className="form-select py-1.5"
                      value={cardConfig.extras?.qr_content || 'nisn'}
                      onChange={(e) =>
                        setCardConfig({
                          ...cardConfig,
                          extras: { ...cardConfig.extras, qr_content: e.target.value },
                        })
                      }
                    >
                      <option value="nisn">NISN Saja</option>
                      <option value="login_info">Info Login Lengkap (JSON)</option>
                    </select>
                  </div>
                  <div className="flex items-end pb-1">
                    <label className="inline-flex items-center gap-2 cursor-pointer">
                      <input
                        type="checkbox"
                        disabled={!canEdit}
                        checked={Boolean(cardConfig.extras?.show_qr)}
                        onChange={(e) =>
                          setCardConfig({
                            ...cardConfig,
                            extras: { ...cardConfig.extras, show_qr: e.target.checked },
                          })
                        }
                      />
                      Tampilkan QR Code
                    </label>
                  </div>
                </div>

                {canEdit && (
                  <>
                    <div className="grid grid-cols-1 sm:grid-cols-2 gap-3 text-xs pt-2 border-t border-surface-200">
                      <div>
                        <label className="block font-semibold text-surface-600 mb-1.5">Logo Kedua</label>
                        <label className="inline-flex w-full items-center justify-center gap-1.5 px-3 py-2 rounded-xl border border-dashed border-surface-300 bg-surface-50 hover:bg-surface-100 cursor-pointer text-surface-700 font-medium transition-colors">
                          <PhotoIcon className="w-4 h-4 text-primary-600 shrink-0" />
                          <span className="truncate">
                            {secLogoFile ? secLogoFile.name : 'Pilih Logo Kedua'}
                          </span>
                          <input
                            type="file"
                            accept="image/*"
                            className="hidden"
                            onChange={(e) => setSecLogoFile(e.target.files?.[0] || null)}
                          />
                        </label>
                      </div>
                      <div>
                        <label className="block font-semibold text-surface-600 mb-1.5">Tanda Tangan</label>
                        <label className="inline-flex w-full items-center justify-center gap-1.5 px-3 py-2 rounded-xl border border-dashed border-surface-300 bg-surface-50 hover:bg-surface-100 cursor-pointer text-surface-700 font-medium transition-colors">
                          <PhotoIcon className="w-4 h-4 text-primary-600 shrink-0" />
                          <span className="truncate">
                            {sigFile ? sigFile.name : 'Pilih Gambar TTD'}
                          </span>
                          <input
                            type="file"
                            accept="image/*"
                            className="hidden"
                            onChange={(e) => setSigFile(e.target.files?.[0] || null)}
                          />
                        </label>
                      </div>
                    </div>

                    <button
                      type="button"
                      disabled={saveTemplateMut.isPending}
                      onClick={() => saveTemplateMut.mutate()}
                      className="btn btn-primary w-full"
                    >
                      {saveTemplateMut.isPending ? 'Menyimpan...' : 'Simpan Desain Kartu'}
                    </button>
                  </>
                )}

                {/* Live Card Preview */}
                <div className="pt-3 border-t border-surface-200 space-y-2">
                  <div className="flex items-center justify-between text-xs">
                    <span className="font-semibold text-surface-600">Preview Kartu (Live)</span>
                    <span className="text-[11px] text-surface-400">
                      {paperSizes[paperSize]?.label || paperSize}
                    </span>
                  </div>
                  <div className="p-3 rounded-xl bg-surface-100/80 border border-surface-200">
                    <ExamCardView
                      student={liveSampleStudent}
                      cardConfig={cardConfig}
                      setting={cfgData?.setting}
                      secLogoUrl={secLogoPreview}
                      sigUrl={sigPreview}
                      fontFamilies={fontFamilies}
                    />
                  </div>
                </div>
              </div>
            )}
          </div>
        </AdminLayout>
      </div>

      {/* Print Preview Modal */}
      <Modal
        open={previewOpen && Boolean(printData)}
        onClose={() => setPreviewOpen(false)}
        title={`Preview Cetak (${printData?.students?.length || 0} Kartu — ${paperSizes[paperSize]?.label || paperSize})`}
        maxWidth="max-w-4xl"
      >
        {printData && (
          <div className="space-y-4">
            <div className="flex flex-wrap items-center justify-between gap-2 pb-3 border-b border-surface-200">
              <p className="text-xs text-surface-500">
                Tampilan berikut sesuai konfigurasi desain, ukuran kertas, dan QR Code yang akan dicetak.
              </p>
              <button
                type="button"
                onClick={() => {
                  setPreviewOpen(false);
                  setTimeout(() => window.print(), 200);
                }}
                className="btn btn-primary btn-sm"
              >
                <PrinterIcon className="w-4 h-4" />
                Cetak Sekarang
              </button>
            </div>

            <div className="p-4 rounded-xl bg-surface-100 border border-surface-200">
              <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                {printData.students.map((st) => (
                  <ExamCardView
                    key={st.id}
                    student={st}
                    cardConfig={printData.card_config}
                    setting={printData.setting}
                    qrUri={printData.qr_codes?.[st.id]}
                    secLogoUrl={secLogoPreview}
                    sigUrl={sigPreview}
                    fontFamilies={fontFamilies}
                  />
                ))}
              </div>
            </div>
          </div>
        )}
      </Modal>

      {/* Print-Only Layout */}
      {printData && (
        <div className="hidden print:block p-4 bg-white">
          <div className="grid grid-cols-2 gap-4">
            {printData.students.map((st) => (
              <ExamCardView
                key={st.id}
                student={st}
                cardConfig={printData.card_config}
                setting={printData.setting}
                qrUri={printData.qr_codes?.[st.id]}
                secLogoUrl={secLogoPreview}
                sigUrl={sigPreview}
                fontFamilies={fontFamilies}
              />
            ))}
          </div>
        </div>
      )}
    </>
  );
}
