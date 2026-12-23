#!/usr/bin/env python3
"""Данные для сквозных тестов: репетитор, ученик в его группе, родитель ученика.

Только локальный сервер из e2e/stack.sh: вход — dev-кодом 111111 (SMS mock),
прод скрипт не тронет. Итог — e2e/.seed.env (переменные для сценариев Maestro).
"""
import json
import os
import sys
import urllib.error
import urllib.request

API = os.environ.get("E2E_API", "http://localhost:8080/api/v1")
if not API.startswith(("http://localhost", "http://127.0.0.1")):
    sys.exit(f"refusing to seed {API}: e2e data goes to the local stack only")

DEV_CODE = "111111"
# Номера только для этого стека; в сценариях вводятся без +998.
TEACHER = ("900000101", "Тест Репетитор", "teacher")
STUDENT = ("900000102", "Тест Ученик", "student")
PARENT = ("900000103", "Тест Родитель", "parent")
GROUP = "E2E English"


def call(method, path, body=None, token=None):
    req = urllib.request.Request(
        API + path,
        method=method,
        data=None if body is None else json.dumps(body).encode(),
        headers={"Content-Type": "application/json",
                 **({"Authorization": f"Bearer {token}"} if token else {})},
    )
    try:
        with urllib.request.urlopen(req, timeout=20) as r:
            raw = r.read()
            return json.loads(raw).get("data") if raw else None
    except urllib.error.HTTPError as e:
        sys.exit(f"{method} {path} -> {e.code} {e.read()[:300]!r}")


def sign_up(user):
    """Вход; новому аккаунту — роль, имя и русский язык (сценарии ищут русский текст)."""
    phone, name, role = user
    full = "+998" + phone
    call("POST", "/auth/send-code", {"phone": full})
    v = call("POST", "/auth/verify", {"phone": full, "code": DEV_CODE,
                                      "device_info": "e2e-seed", "privacy_version": "2026-12-09"})
    token = v["access_token"]
    me = call("GET", "/me", token=token)
    if not me.get("role"):
        call("POST", "/auth/role", {"role": role}, token)
        # Роль зашита в токен — после выбора берём новый, как приложение.
        token = call("POST", "/auth/refresh", {"refresh_token": v["refresh_token"]})["access_token"]
    call("PATCH", "/me", {"name": name, "language": "ru"}, token)
    return token


def main():
    teacher, student, parent = (sign_up(u) for u in (TEACHER, STUDENT, PARENT))

    group = call("POST", "/groups", {"name": GROUP, "subject": "English"}, teacher)
    call("POST", "/groups/join", {"invite_code": group["invite_code"]}, student)
    requests = call("GET", f"/groups/{group['id']}/requests", token=teacher) or []
    for r in requests:
        call("POST", f"/groups/{group['id']}/requests/{r['id']}/accept", token=teacher)

    code = call("POST", "/student/parent-link-code", {"invite": False}, student)["code"]
    call("POST", "/parent/children/by-code", {"code": code}, parent)

    # Курс с видео (флаг courses): короткое видео — урок проходится за 19 с.
    courses = f"/groups/{group['id']}/courses"
    course = call("POST", courses, {"title": "E2E Kurs"}, teacher)
    lessons = []
    for title, lesson, video in (("Kirish", "Xush kelibsiz", "jNQXAC9IVRw"),
                                 ("1-keys", "Kabina", "dQw4w9WgXcQ")):
        m = call("POST", f"{courses}/{course['id']}/modules", {"title": title}, teacher)
        lessons.append(call("POST", f"{courses}/{course['id']}/modules/{m['id']}/lessons",
                            {"title": lesson, "youtube_url": f"https://youtu.be/{video}"}, teacher))
    # Вопрос внутри видео на 8-й секунде (в кадре слоны).
    call("PUT", f"{courses}/{course['id']}/lessons/{lessons[0]['id']}/checkpoints",
         {"text": "00:08 Qaysi hayvon?\na) Sher\nb) *Fil"}, teacher)
    call("PATCH", f"{courses}/{course['id']}", {"published": True}, teacher)

    # Тест для живой игры, которую ведёт репетитор на экране (07_live_host).
    host = call("POST", f"/groups/{group['id']}/quizzes", {"title": "Host E2E", "max_attempts": 1}, teacher)
    call("POST", f"/groups/{group['id']}/quizzes/{host['id']}/import", {"text": "1. 2 + 2 = ?\na) 3\nb) *4"}, teacher)
    call("POST", f"/groups/{group['id']}/quizzes/{host['id']}/publish", {}, teacher)

    members = call("GET", f"/groups/{group['id']}/members", token=teacher) or []
    if len(members) != 1:
        sys.exit(f"student is not in the group: {members}")

    out = os.path.join(os.path.dirname(__file__), ".seed.env")
    with open(out, "w") as f:
        f.write(f"TEACHER_PHONE={TEACHER[0]}\nSTUDENT_PHONE={STUDENT[0]}\n"
                f"PARENT_PHONE={PARENT[0]}\nCODE={DEV_CODE}\nGROUP={GROUP}\n")
    print(f"seeded: group «{GROUP}», teacher/student/parent → {out}")


if __name__ == "__main__":
    main()
