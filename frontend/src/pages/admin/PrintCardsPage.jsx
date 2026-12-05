import { useEffect, useMemo, useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { PrinterIcon, ArrowPathIcon, SwatchIcon } from '@heroicons/react/24/outline';
import { toast } from 'sonner';
import AdminLayout from '../../components/layout/AdminLayout';
import { createBackofficeApi } from '../../api/endpoints';
import { useAuthStore } from '../../stores/useAuthStore';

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

  const { data: classrooms = [] } = useQuery({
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

  const { data: students = [] } = useQuery({
    queryKey: ['print-cards-students', role, classroomId],
    queryFn: () => boApi.getPrintCardStudents(classroomId),
    enabled: Boolean(classroomId),
  });

  useEffect(() => {
    setSelectedStudentIds(students.map((s) => s.id));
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

  const printMut = useMutation({
    mutationFn: () =>
      boApi.buildPrintCardsData({
        student_ids: selectedStudentIds,
        paper_size: paperSize,
        card_overrides: cardConfig || {},
      }),
    onSuccess: (res) => {
      setPrintData(res);
      setTimeout(() => window.print(), 250);
    },
    onError: (err) => toast.error(err.response?.data?.message || 'Gagal menyiapkan data cetak.'),
  });

  const canEdit = Boolean(cfgData?.can_edit_template);
  const themes = cfgData?.card_metadata?.themes || {};
  const paperSizes = cfgData?.card_metadata?.paper_sizes || {};
  const allChecked = students.length > 0 && students.every((s) => selectedStudentIds.includes(s.id));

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

              <div className="flex items-center justify-between pt-2">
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
                        <label className="block font-semibold text-surface-600 mb-1">Logo Kedua</label>
                        <input
                          type="file"
                          accept="image/*"
                          onChange={(e) => setSecLogoFile(e.target.files?.[0] || null)}
                        />
                      </div>
                      <div>
                        <label className="block font-semibold text-surface-600 mb-1">Tanda Tangan</label>
                        <input
                          type="file"
                          accept="image/*"
                          onChange={(e) => setSigFile(e.target.files?.[0] || null)}
                        />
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
              </div>
            )}
          </div>
        </AdminLayout>
      </div>

      {/* Print-Only Layout */}
      {printData && (
        <div className="hidden print:block p-4 bg-white">
          <div className="grid grid-cols-2 gap-4">
            {printData.students.map((st) => {
              const design = printData.card_config?.design || {};
              const header = printData.card_config?.header || {};
              const extras = printData.card_config?.extras || {};
              return (
                <div
                  key={st.id}
                  style={{
                    border: `${design.border_width || 1}px ${design.border_style || 'solid'} ${design.border_color || '#333'}`,
                    borderRadius: `${design.border_radius || 8}px`,
                    breakInside: 'avoid',
                  }}
                  className="p-3 text-xs space-y-2"
                >
                  <div
                    style={{
                      backgroundColor: design.header_bg_color || '#fff',
                      color: design.header_text_color || '#111',
                    }}
                    className="p-2 rounded text-center border-b border-surface-200"
                  >
                    <div className="font-bold text-sm">{printData.setting?.app_name}</div>
                    <div className="font-bold">{header.card_title}</div>
                    <div className="text-[10px]">{header.exam_subtitle}</div>
                  </div>

                  <div className="flex justify-between items-center gap-3">
                    <div className="space-y-1 flex-1">
                      <div><strong>Nama:</strong> {st.name}</div>
                      <div><strong>NISN:</strong> <span className="font-mono">{st.nisn}</span></div>
                      <div><strong>Kelas:</strong> {st.classroom}</div>
                      <div><strong>Password:</strong> <span className="font-mono">{st.password}</span></div>
                    </div>
                    {extras.show_qr && printData.qr_codes?.[st.id] && (
                      <img src={printData.qr_codes[st.id]} alt="QR" className="w-16 h-16 shrink-0" />
                    )}
                  </div>

                  {extras.footer_note && (
                    <div className="text-[10px] text-surface-500 border-t pt-1">
                      {extras.footer_note}
                    </div>
                  )}
                </div>
              );
            })}
          </div>
        </div>
      )}
    </>
  );
}
