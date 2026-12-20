// Репетитор в живом тесте — запросами к локальному серверу из сценария
// Maestro (05_live.yaml). STEP: start — тест из двух вопросов, опубликовать,
// начать вживую; next — «Дальше». Только localhost, как e2e/seed.py.
var API = 'http://localhost:8080/api/v1';

function call(method, path, body, token) {
  var opts = { headers: { 'Content-Type': 'application/json' } };
  if (token) opts.headers.Authorization = 'Bearer ' + token;
  // Maestro не шлёт POST без тела — команды без данных отправляют {}.
  if (method !== 'GET') opts.body = JSON.stringify(body || {});
  var r = method === 'GET' ? http.get(API + path, opts) : http.post(API + path, opts);
  if (r.status >= 300) throw new Error(method + ' ' + path + ' -> ' + r.status + ' ' + r.body);
  return r.body ? json(r.body).data : null;
}

if (STEP === 'start') {
  var phone = '+998' + TEACHER_PHONE;
  call('POST', '/auth/send-code', { phone: phone });
  var t = call('POST', '/auth/verify', { phone: phone, code: CODE, device_info: 'e2e', privacy_version: '2026-12-09' }).access_token;
  var groups = call('GET', '/groups', null, t);
  var g = (groups.groups || groups)[0];
  var quiz = call('POST', '/groups/' + g.id + '/quizzes', { title: 'Live E2E', max_attempts: 1 }, t);
  call('POST', '/groups/' + g.id + '/quizzes/' + quiz.id + '/import',
    { text: '1. 2 + 2 = ?\na) 3\nb) *4\n2. Capital of Uzbekistan?\na) *Tashkent\nb) Samarkand' }, t);
  call('POST', '/groups/' + g.id + '/quizzes/' + quiz.id + '/publish', null, t);
  var s = call('POST', '/groups/' + g.id + '/quizzes/' + quiz.id + '/live', { seconds: 30, show_ranking: true }, t);
  output.liveToken = t;
  output.liveSession = s.id;
} else if (STEP === 'next') {
  call('POST', '/live/' + output.liveSession + '/next', null, output.liveToken);
}
