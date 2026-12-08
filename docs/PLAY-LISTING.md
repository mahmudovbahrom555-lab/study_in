# Google Play: карточка и анкеты

Черновик для Play Console, по фактической работе приложения на 2026-12-08
(обновлено: вход через Telegram, тестовые аккаунты, жалобы, App Links).
Пункты с пометкой **[решить]** — за владельцами.

## Основное

- Пакет: `uz.mamulearn.app` (менять нельзя после первой загрузки).
- Название (до 30 символов): **[решить]** — сейчас в приложении «MaMu Learn».
- Категория: Образование. Бесплатное, без рекламы, без покупок.
- Email для связи: mahmudovbahrom555@gmail.com.
- Политика конфиденциальности: https://mamu.education/privacy
- Удаление аккаунта: https://mamu.education/delete-account

## Тексты (RU)

Краткое описание (до 80 символов):

> Репетитор, ученики и родители в одном месте: задания, оценки, посещаемость

Полное описание:

> MaMu Learn — приложение для репетиторов, учеников и родителей.
>
> Репетитору: группы учеников, приглашение по ссылке или QR-коду, заявки в
> открытые группы, домашние задания с файлами, проверка работ и оценки, журнал
> оценок по каждому ученику, посещаемость, лента группы, статус оплаты ученика.
>
> Ученику: вступить в группу по ссылке, коду или QR, видеть задания, отправлять
> работы с фото и файлами, получать оценки, видеть свою посещаемость.
>
> Родителю: по приглашению видеть группы ребёнка, оценки и посещаемость;
> разрешать ребёнку вступать в группы.
>
> Вход по номеру телефона (код приходит в Telegram) или через Google.
> Без рекламы. Данные не продаём. Можно пожаловаться на неуместный контент.

## Тексты (EN)

Short description:

> Tutors, students and parents in one place: homework, grades, attendance

Full description:

> MaMu Learn is an app for tutors, students and parents.
>
> For tutors: student groups, invites by link or QR code, requests to join open
> groups, homework with files, checking work and grading, a gradebook for each
> student, attendance, a group feed, each student's payment status.
>
> For students: join a group by link, code or QR, see assignments, hand in work
> with photos and files, get grades, see your own attendance.
>
> For parents: after an invitation, see your child's groups, grades and
> attendance; allow your child to join groups.
>
> Sign in with your phone number (the code arrives in Telegram) or with Google.
> No ads. We don't sell data. You can report inappropriate content.

## Тексты (UZ, латиница)

Перевод мой — **[проверить]** носителем языка перед публикацией.

Qisqa tavsif:

> Repetitor, o‘quvchilar va ota-onalar bir joyda: vazifalar, baholar, davomat

To‘liq tavsif:

> MaMu Learn — repetitorlar, o‘quvchilar va ota-onalar uchun ilova.
>
> Repetitorga: o‘quvchilar guruhlari, havola yoki QR-kod orqali taklif, ochiq
> guruhlarga arizalar, fayl biriktirilgan uy vazifalari, ishlarni tekshirish va
> baholash, har bir o‘quvchi bo‘yicha baholar jurnali, davomat, guruh lentasi,
> o‘quvchining to‘lov holati.
>
> O‘quvchiga: havola, kod yoki QR orqali guruhga qo‘shilish, vazifalarni
> ko‘rish, rasm va fayllar bilan ish yuborish, baho olish, o‘z davomatini ko‘rish.
>
> Ota-onaga: taklif orqali farzandning guruhlari, baholari va davomatini
> ko‘rish; farzandga guruhlarga qo‘shilishga ruxsat berish.
>
> Telefon raqami orqali kirish (kod Telegramga keladi) yoki Google orqali.
> Reklamasiz. Ma’lumotlarni sotmaymiz. Nomaqbul kontent ustidan shikoyat qilish
> mumkin.

## Графика

- Иконка 512×512: `brand/play/icon-512.png` (из `brand/app-icon/app-icon.png`).
- Баннер 1024×500 (feature graphic): `brand/play/feature-graphic-1024x500.png`.
- Скриншоты телефона, 2–8 шт.: **нет** — снять с Redmi на демо-аккаунтах
  (список групп, группа, задание, журнал оценок, посещаемость, вид ученика).

## Доступ к приложению (App access)

Без входа приложение не работает. Для проверяющих — тестовый аккаунт репетитора
с демо-группой «Demo: English A1» (задания, оценки, посещаемость, лента).
Номер `000000003` (после +998), код — в `~/mamu-learn-keys/test_accounts`,
строка `REVIEWER_CODE` (в Git кода нет). Для этих номеров код постоянный и
никуда не отправляется (`AUTH_TEST_ACCOUNTS` на сервере).

Текст для поля «Другие сведения»:

> Sign-in: on the first screen choose any birth year before 2000, enter the
> phone number 000000003 after +998, tap "Get code", then enter the code above.
> No SMS or Telegram message is sent for this test number. The account is a
> tutor with a demo group.

## Целевая аудитория

Смешанная: среди учеников есть дети младше 13. Возрастные группы (решение
владельцев 2026-12-08): **6–12, 13–17, 18+** — все. Ребёнок вступает в группу только с
согласия родителя; жалобы на контент приходят модераторам в Telegram. Значит, действует политика Google Play
для семей. Уже сделано: нейтральный возрастной экран, детям не предлагается вход
через Google, рекламы нет. Чат группы не анонимный (имена, модерирует репетитор).

## Data safety (по факту)

Собирается (всё — для работы приложения и управления аккаунтом; не передаётся
третьим лицам; шифруется при передаче; можно удалить):

| Категория Play | Что именно | Обязательно? |
|---|---|---|
| Personal info → Name | имя | да |
| Personal info → Email address | email из Google-аккаунта | нет (только при входе через Google) |
| Personal info → Phone number | номер телефона | нет (только при входе по телефону) |
| Photos and videos → Photos | фото профиля | нет |
| Personal info → User IDs | идентификатор Google-аккаунта | нет |
| Photos and videos → Photos | фото в работах и заданиях | нет |
| Files and docs | PDF, Word в работах и заданиях | нет |
| Messages → Other in-app messages | посты в ленте группы | нет |
| App activity → Other user-generated content | задания, ответы, оценки, посещаемость, жалобы | нет |

Не собирается: местоположение, контакты, рекламный ID, финансовые данные,
здоровье, история браузера.

Код входа доставляет наш Telegram-бот: Telegram получает номер чата и текст
кода. По определениям Play это обработка поставщиком услуг от нашего имени,
не «передача третьим лицам» — **[проверить]** формулировку в анкете.

**[проверить]** в анкете: считать ли IP-адрес в журналах сервера
(хранится для работы и безопасности) — по правилам Play он может относиться к
«приблизительному местоположению».

## Перед подачей

1. ~~SMS (Eskiz)~~ — заменено входом через Telegram-бота (2026-11-27).
   Дети младше 13 без своего Telegram (в условиях Telegram возраста нет, по
   сторонним источникам 16+ в ЕС/UK, 13+ в остальных странах, без проверки) —
   решение владельцев 2026-12-08: **оба варианта** — ребёнок входит по номеру
   родителя (код приходит родителю) и родитель сам создаёт аккаунт ребёнку.
   Отдельный PR.
2. Загрузить AAB (workflow «Play Release (AAB, manual)») в закрытое тестирование.
   Пробная сборка 2026-12-08 прошла: подписанный AAB, ~50 МБ (запуск 47963787631).
3. Взять в Play Console ключ подписи приложения (Setup → App signing):
   - SHA-1 — добавить как ещё один Android-клиент в Google Cloud (проект
     MaMuLearn), иначе вход через Google в версии из Play не работает;
   - SHA-256 — добавить в `deploy/site/.well-known/assetlinks.json`, иначе
     ссылки и QR откроются в браузере, а не в приложении.
4. Версия для людей: 1.0.0 (решение владельцев 2026-12-08), `flutter_app/pubspec.yaml`.
5. 12+ тестировщиков, 14 дней подряд, затем запрос доступа к Production.
