import http from 'k6/http';
import { check, fail, sleep } from 'k6';
import { Counter, Trend } from 'k6/metrics';

const BASE_URL = (__ENV.BASE_URL || 'http://localhost:8080').replace(/\/+$/, '');
const VUS = Number(__ENV.VUS || 500);
const EXAM_TOKEN = __ENV.EXAM_TOKEN || 'LOAD50';
const STUDENT_PASSWORD = __ENV.STUDENT_PASSWORD || 'password123';
const NISN_PREFIX = __ENV.NISN_PREFIX || 'LOADTEST_';
const RAMP_JITTER_SEC = Number(__ENV.RAMP_JITTER_SEC ?? 10);
const SYNC_BATCHES = Number(__ENV.SYNC_BATCHES || 3);
const SLEEP_BETWEEN_SYNC_SEC = Number(__ENV.SLEEP_BETWEEN_SYNC_SEC ?? 1.5);

const loginDuration = new Trend('cbt_login_ms', true);
const startDuration = new Trend('cbt_start_ms', true);
const workspaceDuration = new Trend('cbt_workspace_ms', true);
const syncDuration = new Trend('cbt_sync_ms', true);
const endDuration = new Trend('cbt_end_ms', true);
const completedStudents = new Counter('cbt_students_completed');

export const options = {
  scenarios: {
    concurrent_students: {
      executor: 'per-vu-iterations',
      vus: VUS,
      iterations: 1,
      maxDuration: '5m',
    },
  },
  thresholds: {
    http_req_failed: ['rate<0.01'],
    checks: ['rate>0.99'],
    http_req_duration: ['p(95)<2500', 'p(99)<5000'],
    cbt_start_ms: ['p(95)<3000'],
    cbt_sync_ms: ['p(95)<1500'],
    cbt_end_ms: ['p(95)<2000'],
  },
};

function parseJSON(res) {
  try {
    return res.json();
  } catch {
    return null;
  }
}

function buildSampleAnswer(q) {
  switch (q.type) {
    case 'pg': {
      const opts = q.options || [];
      if (opts.length > 0) {
        const picked = opts[Math.floor(Math.random() * opts.length)];
        return String(picked.index);
      }
      return '1';
    }
    case 'pg_kompleks': {
      const opts = q.options || [];
      if (opts.length >= 2) {
        return [String(opts[0].index), String(opts[1].index)];
      }
      return ['1'];
    }
    case 'benar_salah':
      return Math.random() > 0.5 ? 'benar' : 'salah';
    case 'menjodohkan': {
      const premises = q.premises || [];
      const responses = q.responses || [];
      return premises.map((premis, idx) => ({
        premis,
        respon: responses[idx % Math.max(responses.length, 1)] || '',
      }));
    }
    case 'isian':
      return 'Test';
    case 'uraian':
    default:
      return 'Jawaban simulasi peserta load test.';
  }
}

export default function () {
  if (RAMP_JITTER_SEC > 0) {
    sleep(Math.random() * RAMP_JITTER_SEC);
  }

  const nisn = `${NISN_PREFIX}${String(__VU).padStart(4, '0')}`;
  const jsonHeaders = { 'Content-Type': 'application/json' };

  // 1. Login Siswa
  const loginRes = http.post(
    `${BASE_URL}/api/student/login`,
    JSON.stringify({ nisn, password: STUDENT_PASSWORD }),
    { headers: jsonHeaders, tags: { step: 'login' } }
  );
  loginDuration.add(loginRes.timings.duration);

  const loginBody = parseJSON(loginRes);
  const token = loginBody?.data?.token || '';
  const loginOk = check(loginRes, {
    'login status 200': (r) => r.status === 200,
    'login returned jwt token': () => token.length > 10,
  });
  if (!loginOk) {
    fail(`Login failed for ${nisn}: status=${loginRes.status} body=${loginRes.body}`);
  }

  const authHeaders = {
    'Content-Type': 'application/json',
    Authorization: `Bearer ${token}`,
  };

  // 2. Dashboard -> temukan sesi loadtest
  const dashRes = http.get(`${BASE_URL}/api/student/dashboard`, {
    headers: authHeaders,
    tags: { step: 'dashboard' },
  });
  const dashBody = parseJSON(dashRes);
  const items = Array.isArray(dashBody?.data) ? dashBody.data : [];
  const target =
    items.find((it) => (it?.exam_session?.title || '').includes('[LOADTEST]')) || items[0];
  const examGroupId = target?.exam_group?.id;

  const dashOk = check(dashRes, {
    'dashboard status 200': (r) => r.status === 200,
    'dashboard has loadtest exam': () => Boolean(examGroupId),
  });
  if (!dashOk) {
    fail(`Dashboard missing exam_group for ${nisn}: status=${dashRes.status}`);
  }

  // 3. Halaman Konfirmasi Ujian
  const confRes = http.get(`${BASE_URL}/api/student/exams/${examGroupId}/confirmation`, {
    headers: authHeaders,
    tags: { step: 'confirmation' },
  });
  check(confRes, {
    'confirmation status 200': (r) => r.status === 200,
  });

  // 4. Mulai Ujian dengan Token
  const startRes = http.post(
    `${BASE_URL}/api/student/exams/${examGroupId}/start`,
    JSON.stringify({ token: EXAM_TOKEN }),
    { headers: authHeaders, tags: { step: 'start' } }
  );
  startDuration.add(startRes.timings.duration);

  const startOk = check(startRes, {
    'start exam status 200': (r) => r.status === 200,
  });
  if (!startOk) {
    fail(`Start failed for ${nisn}: status=${startRes.status} body=${startRes.body}`);
  }

  // 5. Hydrate Workspace (ambil daftar soal)
  const wsRes = http.get(`${BASE_URL}/api/student/exams/${examGroupId}/workspace`, {
    headers: authHeaders,
    tags: { step: 'workspace' },
  });
  workspaceDuration.add(wsRes.timings.duration);

  const wsBody = parseJSON(wsRes);
  const questions = Array.isArray(wsBody?.data?.questions) ? wsBody.data.questions : [];
  let remainingMs = Number(wsBody?.data?.remaining_ms || 90 * 60 * 1000);

  check(wsRes, {
    'workspace status 200': (r) => r.status === 200,
    'workspace has questions': () => questions.length > 0,
  });

  // 6. Simulasi Mengerjakan & Sync Jawaban per Batch + Heartbeat Timer
  const allAnswers = questions.map((q) => ({
    question_id: q.question_id,
    answer: buildSampleAnswer(q),
  }));

  const batches = Math.max(1, SYNC_BATCHES);
  const chunkSize = Math.max(1, Math.ceil(allAnswers.length / batches));

  for (let b = 0; b < batches; b++) {
    if (SLEEP_BETWEEN_SYNC_SEC > 0) {
      sleep(SLEEP_BETWEEN_SYNC_SEC);
      remainingMs = Math.max(0, remainingMs - Math.round(SLEEP_BETWEEN_SYNC_SEC * 1000));
    }

    const slice = allAnswers.slice(b * chunkSize, (b + 1) * chunkSize);
    if (slice.length > 0) {
      const syncRes = http.post(
        `${BASE_URL}/api/student/exams/sync`,
        JSON.stringify({
          exam_group_id: examGroupId,
          duration: remainingMs,
          answers: slice,
        }),
        { headers: authHeaders, tags: { step: 'sync' } }
      );
      syncDuration.add(syncRes.timings.duration);
      check(syncRes, {
        'sync draft status 200': (r) => r.status === 200,
      });
    }

    const timeRes = http.get(`${BASE_URL}/api/student/exams/${examGroupId}/time`, {
      headers: authHeaders,
      tags: { step: 'timer' },
    });
    check(timeRes, {
      'timer heartbeat status 200': (r) => r.status === 200,
    });
  }

  // 7. Selesaikan Ujian (Submit Akhir)
  const endRes = http.post(
    `${BASE_URL}/api/student/exams/end`,
    JSON.stringify({
      exam_group_id: examGroupId,
      duration: remainingMs,
      answers: allAnswers,
    }),
    { headers: authHeaders, tags: { step: 'end' } }
  );
  endDuration.add(endRes.timings.duration);

  const endOk = check(endRes, {
    'end exam status 200': (r) => r.status === 200,
  });

  // 8. Lihat Hasil & Logout
  const resultRes = http.get(`${BASE_URL}/api/student/exams/${examGroupId}/result`, {
    headers: authHeaders,
    tags: { step: 'result' },
  });
  check(resultRes, {
    'result status 200': (r) => r.status === 200,
  });

  const logoutRes = http.post(`${BASE_URL}/api/student/logout`, null, {
    headers: authHeaders,
    tags: { step: 'logout' },
  });
  check(logoutRes, {
    'logout status 200': (r) => r.status === 200,
  });

  if (endOk) {
    completedStudents.add(1);
  }
}
