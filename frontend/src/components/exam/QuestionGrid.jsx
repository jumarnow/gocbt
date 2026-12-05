function isAnswered(val) {
  if (val === null || val === undefined || val === '' || val === '0') return false;
  if (Array.isArray(val)) return val.length > 0;
  return true;
}

export default function QuestionGrid({ questions, answers, markedQuestions, activeIndex, onSelect }) {
  return (
    <div className="space-y-4">
      <div className="grid grid-cols-5 gap-2">
        {questions.map((q, idx) => {
          const active = idx === activeIndex;
          const marked = Boolean(markedQuestions[q.question_id]);
          const answered = isAnswered(answers[q.question_id]);

          let cls = 'question-grid-item--unanswered';
          if (active) cls = 'question-grid-item--active';
          else if (marked) cls = 'question-grid-item--marked';
          else if (answered) cls = 'question-grid-item--answered';

          return (
            <button
              key={q.question_id}
              type="button"
              onClick={() => onSelect(idx)}
              className={`question-grid-item ${cls}`}
            >
              {idx + 1}
            </button>
          );
        })}
      </div>

      <div className="grid grid-cols-2 gap-2 text-[11px] text-surface-600 pt-2 border-t border-surface-200">
        <div className="flex items-center gap-1.5">
          <span className="w-3 h-3 rounded bg-success-500 inline-block" /> Terjawab
        </div>
        <div className="flex items-center gap-1.5">
          <span className="w-3 h-3 rounded bg-primary-600 inline-block" /> Aktif
        </div>
        <div className="flex items-center gap-1.5">
          <span className="w-3 h-3 rounded bg-warning-400 inline-block" /> Ragu-ragu
        </div>
        <div className="flex items-center gap-1.5">
          <span className="w-3 h-3 rounded border border-surface-300 bg-white inline-block" /> Belum
        </div>
      </div>
    </div>
  );
}
