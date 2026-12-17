Урок 11. DeepSeek Harness через Naparnik Admin

Проверено в PowerShell 7 с Node.js 26.13.1 и официальным пакетом
@deepseek-ai/dsh версии 0.3.0-rc.3. Используйте шаблон именно из папки
DeepSeek. Одноимённый файл из урока Prometheus решает другую задачу.

1. Проверьте Node.js и версию клиента.

node --version
dsh --version

Если клиента ещё нет, установите совместимую версию Node.js и выполните
команду целиком. В npm пакет с коротким именем dsh относится к другому
проекту. Уже работающую установку обновлять для урока необязательно.

npm install -g @deepseek-ai/dsh@0.3.0-rc.3

2. Выпустите токен с протоколом Anthropic Messages. В мастере
«Подключение» выберите DSH (DeepSeek Harness) и нужный токен.
Сохраните naparnik.yml из этой папки в отдельном каталоге.
Откройте PowerShell 7 в этом каталоге.

Get-Item .\naparnik.yml

Сверьте в YAML адрес baseURL без /v1, протокол anthropic-messages
и модель. По умолчанию используется http://127.0.0.1:47831
Для Docker с новым томом укажите http://127.0.0.1:47851
При смене ID модели измените models[0].id и agent-default-model.config.model.
Поля contextWindow и maxTokens задают параметры клиентского шаблона.
Сверьте их с ограничениями своей модели и сервера.

3. Введите токен шлюза в скрытое приглашение. В YAML остаётся только
имя переменной. Не копируйте в файл ключ сервиса 1С.

$env:ANTHROPIC_API_KEY = Read-Host 'Токен шлюза' -MaskInput

4. Отправьте один запрос через профиль headless.

dsh headless --patch ./naparnik.yml "Ответь коротко: связь есть?"

Проверьте ответ в терминале и строку Anthropic со статусом 200 в журнале.
Отдельная запись с запросом заголовка сессии допустима. На стенде
использован имитатор 1С, текст реального ответа может отличаться.

5. В том же окне можно открыть веб-интерфейс.

dsh web --patch ./naparnik.yml

Нажмите Choose workspace и выберите каталог, с которым хотите работать.
Проверьте выбор модели naparnik. Для остановки нажмите Ctrl+C в терминале.
После завершения закройте отдельное окно PowerShell.

Если запрашивается DEEPSEEK_API_KEY, проверьте, что при запуске передан
параметр --patch и файл содержит agent-default-model с провайдером
naparnik. В проверенной версии одни переменные из мастера не переключили
профиль headless на шлюз. При 401 проверьте токен, при 403 — права
протокола. При 404 проверьте путь без дополнительного /v1.

Справка
https://github.com/deepseek-ai/deepseek-harness
https://github.com/deepseek-ai/deepseek-harness/blob/master/apps/cli/README.md
https://github.com/deepseek-ai/deepseek-harness/blob/master/packages/llm/llm-pi-ai/README.md
