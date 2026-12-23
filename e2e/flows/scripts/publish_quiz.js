// Репетитор публикует тест, пока ученик смотрит список заданий
// (08_assignments_live.yaml). Только localhost, как e2e/seed.py.
var API = 'http://localhost:8080/api/v1';

function call(method, path, body, token) {
  var opts = { headers: { 'Content-Type': 'application/json' } };
  if (token) opts.headers.Authorization = 'Bearer ' + token;
  if (method !== 'GET') opts.body = JSON.stringify(body || {}); // Maestro не шлёт POST без тела
  var r = method === 'GET' ? http.get(API + path, opts) : http.post(API + path, opts);
  if (r.status >= 300) throw new Error(method + ' ' + path + ' -> ' + r.status + ' ' + r.body);
  return r.body ? json(r.body).data : null;
}

var phone = '+998' + TEACHER_PHONE;
call('POST', '/auth/send-code', { phone: phone });
var t = call('POST', '/auth/verify', { phone: phone, code: CODE, device_info: 'e2e', privacy_version: '2026-12-09' }).access_token;
var groups = call('GET', '/groups', null, t);
var g = (groups.groups || groups)[0];
var quiz = call('POST', '/groups/' + g.id + '/quizzes', { title: 'Fresh E2E', max_attempts: 1 }, t);
call('POST', '/groups/' + g.id + '/quizzes/' + quiz.id + '/import', { text: '1. 1 + 1 = ?\na) *2\nb) 3' }, t);
call('POST', '/groups/' + g.id + '/quizzes/' + quiz.id + '/publish', null, t);
