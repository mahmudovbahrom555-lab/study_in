-- Код группы для поиска, отдельный от кода приглашения: поиск показывал код
-- приглашения, а с ним (после 000056) можно было войти без одобрения
-- репетитора. По коду поиска — только заявка. 10 знаков: с 8-значным кодом
-- приглашения не совпадает.
ALTER TABLE groups ADD COLUMN search_code VARCHAR(10);
UPDATE groups SET search_code = upper(substr(md5(random()::text || id::text), 1, 10));
ALTER TABLE groups ALTER COLUMN search_code SET NOT NULL;
ALTER TABLE groups ADD CONSTRAINT groups_search_code_key UNIQUE (search_code);
