import RichHtmlMath from '../common/RichHtmlMath';

function resolveQuestionImageSrc(image) {
  if (!image) return '';
  if (/^(https?:|blob:|data:|\/)/i.test(image)) return image;
  return `/storage/questions/${image}`;
}

export default function AnswerOptions({ question, value, onChange }) {
  if (!question) return null;

  const type = question.type;

  // 1. Pilihan Ganda (pg)
  if (type === 'pg') {
    const selected = value ? String(value) : '';
    return (
      <div className="space-y-3">
        {(question.options || []).map((opt, idx) => {
          const valStr = String(opt.index);
          const isSelected = selected === valStr;
          const letter = String.fromCharCode(65 + idx);
          return (
            <button
              key={opt.index}
              type="button"
              onClick={() => onChange(valStr)}
              className={`answer-option w-full text-left ${isSelected ? 'answer-option--selected' : ''}`}
            >
              <span
                className={`w-8 h-8 rounded-lg flex items-center justify-center font-bold text-sm shrink-0 ${
                  isSelected
                    ? 'bg-primary-600 text-white'
                    : 'bg-surface-100 text-surface-700'
                }`}
              >
                {letter}
              </span>
              <div className="flex-1">
                {opt.text && <RichHtmlMath html={opt.text} />}
                {opt.image && (
                  <img
                    src={resolveQuestionImageSrc(opt.image)}
                    alt={`Opsi ${letter}`}
                    className="mt-2 max-h-40 rounded-lg border border-surface-200"
                  />
                )}
              </div>
            </button>
          );
        })}
      </div>
    );
  }

  // 2. PG Kompleks (pg_kompleks)
  if (type === 'pg_kompleks') {
    const selectedArr = Array.isArray(value) ? value.map(String) : [];
    const toggle = (valStr) => {
      const next = selectedArr.includes(valStr)
        ? selectedArr.filter((x) => x !== valStr)
        : [...selectedArr, valStr];
      onChange(next);
    };

    return (
      <div className="space-y-3">
        <p className="text-xs font-medium text-primary-700 bg-primary-50 px-3 py-1.5 rounded-lg inline-block">
          Pilih lebih dari satu jawaban yang benar
        </p>
        {(question.options || []).map((opt, idx) => {
          const valStr = String(opt.index);
          const isSelected = selectedArr.includes(valStr);
          const letter = String.fromCharCode(65 + idx);
          return (
            <button
              key={opt.index}
              type="button"
              onClick={() => toggle(valStr)}
              className={`answer-option w-full text-left ${isSelected ? 'answer-option--selected' : ''}`}
            >
              <input
                type="checkbox"
                checked={isSelected}
                readOnly
                className="mt-1 h-4 w-4 rounded text-primary-600"
              />
              <span className="font-bold text-sm text-surface-700 shrink-0">{letter}.</span>
              <div className="flex-1">
                {opt.text && <RichHtmlMath html={opt.text} />}
                {opt.image && (
                  <img
                    src={resolveQuestionImageSrc(opt.image)}
                    alt={`Opsi ${letter}`}
                    className="mt-2 max-h-40 rounded-lg border border-surface-200"
                  />
                )}
              </div>
            </button>
          );
        })}
      </div>
    );
  }

  // 3. Benar / Salah (benar_salah)
  if (type === 'benar_salah') {
    const selected = value ? String(value).toLowerCase() : '';
    return (
      <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
        {[
          { key: 'benar', label: 'Benar' },
          { key: 'salah', label: 'Salah' },
        ].map((item) => {
          const isSelected = selected === item.key;
          return (
            <button
              key={item.key}
              type="button"
              onClick={() => onChange(item.key)}
              className={`answer-option justify-center py-5 font-bold text-base ${
                isSelected ? 'answer-option--selected text-primary-700' : 'text-surface-700'
              }`}
            >
              {item.label}
            </button>
          );
        })}
      </div>
    );
  }

  // 4. Menjodohkan (menjodohkan)
  if (type === 'menjodohkan') {
    const premises = question.premises || [];
    const responses = question.responses || [];
    const currentPairs = Array.isArray(value) ? value : [];

    const getSelectedRespon = (premis) => {
      const found = currentPairs.find((p) => p.premis === premis);
      return found ? found.respon : '';
    };

    const handlePairChange = (premis, respon) => {
      const next = premises.map((pr) => ({
        premis: pr,
        respon: pr === premis ? respon : getSelectedRespon(pr),
      }));
      onChange(next);
    };

    return (
      <div className="space-y-3">
        <p className="text-xs font-medium text-surface-500">
          Pasangkan setiap pernyataan di sebelah kiri dengan jawaban yang sesuai di sebelah kanan:
        </p>
        {premises.map((premis, idx) => (
          <div
            key={idx}
            className="grid grid-cols-1 md:grid-cols-2 gap-3 items-center p-3.5 rounded-xl border border-surface-200 bg-surface-50"
          >
            <div className="text-sm font-semibold text-surface-900">
              {idx + 1}. {premis}
            </div>
            <select
              value={getSelectedRespon(premis)}
              onChange={(e) => handlePairChange(premis, e.target.value)}
              className="form-select"
            >
              <option value="">-- Pilih Pasangan --</option>
              {responses.map((res, rIdx) => (
                <option key={rIdx} value={res}>
                  {res}
                </option>
              ))}
            </select>
          </div>
        ))}
      </div>
    );
  }

  // 5. Isian Singkat (isian)
  if (type === 'isian') {
    return (
      <div>
        <label className="block text-sm font-medium text-surface-700 mb-2">Jawaban Singkat</label>
        <input
          type="text"
          className="form-input"
          value={typeof value === 'string' ? value : ''}
          onChange={(e) => onChange(e.target.value)}
          placeholder="Ketik jawaban singkat Anda di sini..."
        />
      </div>
    );
  }

  // 6. Uraian / Esai (uraian)
  return (
    <div>
      <label className="block text-sm font-medium text-surface-700 mb-2">Jawaban Uraian</label>
      <textarea
        rows={6}
        className="form-input"
        value={typeof value === 'string' ? value : ''}
        onChange={(e) => onChange(e.target.value)}
        placeholder="Tulis jawaban uraian Anda secara lengkap..."
      />
      <p className="text-xs text-surface-400 mt-1 text-right">
        {(typeof value === 'string' ? value : '').length} karakter
      </p>
    </div>
  );
}
