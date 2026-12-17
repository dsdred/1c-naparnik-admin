# Видеокурс по Naparnik Admin

**18 уроков · 35 мин 45 сек · Windows, Linux и Docker · Naparnik Admin 1.13.1**

**[▶ Смотреть курс в браузере](https://dsdred.github.io/1c-naparnik-admin/)**

Выберите способ установки — [Windows](https://dsdred.github.io/1c-naparnik-admin/#start), [Linux](https://dsdred.github.io/1c-naparnik-admin/#linux), [Docker](https://dsdred.github.io/1c-naparnik-admin/#docker) или [Docker Compose](https://dsdred.github.io/1c-naparnik-admin/#compose). Если шлюз уже работает, начните с [создания пользователя](https://dsdred.github.io/1c-naparnik-admin/#access) и [выпуска токена](https://dsdred.github.io/1c-naparnik-admin/#token). Затем выберите подходящий клиент в уроках 08–11.

## Установка и запуск

| № | Смотреть в браузере | Что сделаем | Время |
|---|---|---|---:|
| 01 | [Установка на Windows](https://dsdred.github.io/1c-naparnik-admin/#start) | Запустим сервер, зададим пароль и проверим порт шлюза | 1:05 |
| 02 | [Служба Windows](https://dsdred.github.io/1c-naparnik-admin/#service) | Разберём команды установки, запуска и проверки службы | 0:59 |
| 03 | [Установка на Linux](https://dsdred.github.io/1c-naparnik-admin/#linux) | Скачаем и проверим архив, запустим шлюз в Ubuntu и настроим службу пользователя systemd | 2:28 |
| 04 | [Запуск в Docker](https://dsdred.github.io/1c-naparnik-admin/#docker) | Загрузим образ 1.13.1, подключим том, опубликуем локальные порты и проверим шлюз | 2:10 |
| 05 | [Docker Compose](https://dsdred.github.io/1c-naparnik-admin/#compose) | Закрепим версию образа, проверим запуск и обновим сервис с сохранением тома | 1:29 |

## Пользователи и подключение

| № | Смотреть в браузере | Что сделаем | Время |
|---|---|---|---:|
| 06 | [Пользователь и права](https://dsdred.github.io/1c-naparnik-admin/#access) | Выберем роль, назначим владельца ключа и настроим видимость запросов | 1:24 |
| 07 | [Токен для редактора](https://dsdred.github.io/1c-naparnik-admin/#token) | Выпустим отдельный токен для ноутбука и выберем протокол | 1:11 |
| 08 | [Подключение Cline](https://dsdred.github.io/1c-naparnik-admin/#cline) | Получим параметры из мастера и проверим подключение | 1:32 |
| 09 | [Подключение OpenCode](https://dsdred.github.io/1c-naparnik-admin/#opencode) | Настроим провайдера и отправим запрос из OpenCode CLI 2.4.3 | 2:03 |
| 10 | [Подключение Codex CLI](https://dsdred.github.io/1c-naparnik-admin/#codex) | Настроим OpenAI Responses в отдельном профиле и проверим ответ в журнале | 2:13 |
| 11 | [DeepSeek Harness](https://dsdred.github.io/1c-naparnik-admin/#dsh) | Подключим Anthropic Messages, отправим запрос из терминала и откроем веб-интерфейс | 2:26 |

## Настройка и управление

| № | Смотреть в браузере | Что сделаем | Время |
|---|---|---|---:|
| 12 | [Настройки и журнал](https://dsdred.github.io/1c-naparnik-admin/#settings) | Оставим полный ответ `final`, зададим срок хранения и включим запись метрик без текста | 1:36 |
| 13 | [Сессии и история диалога](https://dsdred.github.io/1c-naparnik-admin/#sessions) | Посмотрим ветки, сожмём контекст и сбросим привязку одного чата | 3:16 |
| 14 | [Серверные инструменты](https://dsdred.github.io/1c-naparnik-admin/#tools) | Ограничим чтение веб-страниц, сделаем исключение для ключа и проверим вызовы в журнале и статистике | 2:32 |
| 15 | [Отключение доступа](https://dsdred.github.io/1c-naparnik-admin/#revoke) | Заблокируем вход, выключим и отзовём токен | 1:20 |

## Мониторинг и эксплуатация

| № | Смотреть в браузере | Что сделаем | Время |
|---|---|---|---:|
| 16 | [Мониторинг шлюза](https://dsdred.github.io/1c-naparnik-admin/#monitoring) | Найдём ошибку 429, проверим бюджет ключа и расход выбранного токена | 1:56 |
| 17 | [Уведомления и алерты](https://dsdred.github.io/1c-naparnik-admin/#alerts) | Зададим пороги, проверим вебхук и повторим неудачную доставку | 2:39 |
| 18 | [Слушатели и Prometheus](https://dsdred.github.io/1c-naparnik-admin/#prometheus) | Включим `/metrics`, проверим сбор в Prometheus, найдём ошибку 429 и восстановим опрос | 3:27 |

## Как смотреть

Откройте [плеер](https://dsdred.github.io/1c-naparnik-admin/) или выберите урок в таблице и нажмите ▶. В разделе «Перейти к шагу урока» можно сразу открыть нужный фрагмент. Чтобы поделиться уроком, скопируйте адрес из браузера.

Для просмотра без интернета [скачайте проект с курсом](https://github.com/dsdred/1c-naparnik-admin/archive/refs/heads/main.zip), распакуйте архив и откройте `course/index.html`. В плеере также можно скачать отдельное видео и [субтитры SRT](subtitles/).

## Памятки и шаблоны

| Урок | Материалы | На что обратить внимание |
|---|---|---|
| 03 · Linux | [Команды для Ubuntu](Linux/README.txt), [служба пользователя](Linux/naparnik-admin.service.user) | Папка `~/naparnik-admin`, панель на порту 47830, шлюз на 47831. |
| 04 · Docker | [Команды для Bash](Docker/README.txt) | В примере с новым томом панель на порту 47850, шлюз на 47851. Используйте порт шлюза в уроках 08–11. |
| 05 · Docker Compose | [Команды](Docker/Compose.txt) | Закреплённый тег, локальные порты и именованный том. |
| 09 · OpenCode | [opencode.jsonc](OpenCode/opencode.jsonc), [команды](OpenCode/README.txt) | OpenAI Chat Completions, переменная `NAPARNIK_TOKEN`. |
| 10 · Codex CLI | [config.toml](Codex/config.toml), [команды](Codex/README.txt) | OpenAI Responses, путь `/v1`, переменная `NAPARNIK_API_KEY`. |
| 11 · DeepSeek Harness | [naparnik.yml для DSH](DeepSeek/naparnik.yml), [команды](DeepSeek/README.txt) | Anthropic Messages, адрес без `/v1`, переменная `ANTHROPIC_API_KEY`. |
| 18 · Prometheus | [naparnik.yml для Prometheus](Prometheus/naparnik.yml), [команды и PromQL](Prometheus/README.txt) | Файл предназначен для сбора метрик. Храните его отдельно от шаблона DeepSeek Harness. |

Для загрузки образа из урока 04 выполните команду

```bash
docker pull ghcr.io/dsdred/1c-naparnik-admin:1.13.1
```

В уроке 12 оставляем режим полного ответа `final`. Напарник может изменить или отфильтровать предварительный текст. Поэтому в режиме `deltas` шлюз отправляет только подтверждённые сообщения целиком. Посимвольной выдачи в этом режиме нет.

В уроке 13 сбрасываем только привязку `chat-02`. Сброс одной строки срабатывает сразу. Удаление диалога в 1С и массовый сброс показываем до шага подтверждения.

## Учебный стенд

В курсе используется отдельная база с учебными данными. Ответы API 1С, ветки диалога, замеры сжатия и изменения лимитов воспроизводит локальный имитатор. Тестовые уведомления принимает локальный вебхук. В рабочей среде используйте свои адреса и ключи. Не публикуйте секреты в репозитории.

Установку Linux проверили в Ubuntu под WSL 2. В уроке 04 показаны команды Docker и ожидаемый ответ шлюза. Тег и содержимое образа проверены в GHCR. Программу из образа запускали отдельно в Ubuntu с локальными портами и временной папкой данных. Сам контейнер на учебном стенде не запускался.

В уроках 10 и 11 запросы через шлюз выполнили Codex CLI 0.128.0 и DeepSeek Harness 0.3.0-rc.3. В DSH запрос отправлен из режима headless. Веб-интерфейс показан до выбора рабочей папки. В уроке 05 показаны команды Compose и ожидаемый ответ шлюза. В уроке 18 Prometheus 3.17.0 опрашивает работающий шлюз.

Русская озвучка создана с помощью [Silero TTS](https://github.com/snakers4/silero-models#licence), модель `v5_6_ru`, голос `xenia`.
