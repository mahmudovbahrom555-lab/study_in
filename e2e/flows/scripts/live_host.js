// Ученик для 07_live_host.yaml (репетитор — на экране; тест «Host E2E» готовит
// seed.py — входить здесь номером репетитора нельзя: упрётся в лимит кодов).
// STEP: join — ученик входит в игру, которую репетитор начал в приложении;
// answer — ученик отвечает верно.
// Только localhost, как e2e/seed.py.
var API = 'http://localhost:8080/api/v1';

function call(method, path, body, token) {
  var opts = { headers: { 'Content-Type': 'application/json' } };
  if (token) opts.headers.Authorization = 'Bearer ' + token;
  if (method !== 'GET') opts.body = JSON.stringify(body || {}); // Maestro не шлёт POST без тела
  var r = method === 'GET' ? http.get(API + path, opts) : http.post(API + path, opts);
  if (r.status >= 300) throw new Error(method + ' ' + path + ' -> ' + r.status + ' ' + r.body);
  return r.body ? json(r.body).data : null;
}

function login(phone) {
  var p = '+998' + phone;
  call('POST', '/auth/send-code', { phone: p });
  return call('POST', '/auth/verify', { phone: p, code: CODE, device_info: 'e2e', privacy_version: '2026-12-09' }).access_token;
}

if (STEP === 'join') {
  var s = login(STUDENT_PHONE);
  var groups = call('GET', '/groups', null, s);
  var g = (groups.groups || groups)[0];
  var live = call('GET', '/groups/' + g.id + '/live', null, s);  call('POST', '/live/' + live.id + '/join', null, s);
  output.student = s;
  output.session = live.id;
} else if (STEP === 'answer') {
  var snap = call('GET', '/live/' + output.session, null, output.student);
  var right = snap.question.options.filter(function (o) { return o.body === '4'; })[0];
  call('POST', '/live/' + output.session + '/answer', { answer: right.id }, output.student);
}
