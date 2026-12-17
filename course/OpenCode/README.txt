OpenCode CLI 2.4.3   /   Naparnik Admin 1.13.1
Windows x64, PowerShell 7

Откройте PowerShell 7 в папке с приложенным opencode.jsonc. Для первой проверки используйте отдельную пустую папку с этим файлом.
Пример рассчитан на стандартные локальные порты и модель naparnik. Сверьте адрес, модель и протокол с мастером «Подключение» в админке. Рабочий конфиг не заменяйте.
Если работаете из другой машины, замените 127.0.0.1 на доступный адрес шлюза со схемой, портом и /v1. При изменении имени модели исправьте и часть после косой черты в команде run.

Проверьте версию. Если команда opencode уже доступна, переходите сразу к командам урока.
Если установлен только OpenCode Desktop, в PowerShell можно использовать комплектный CLI. Пример для локальной установки Desktop 2.4.3

$cli = Join-Path $env:LOCALAPPDATA 'Programs\@opencode-aidesktop\resources\opencode-cli.exe'
if (Test-Path -LiteralPath $cli) { Set-Alias -Name opencode -Value $cli -Scope Local }

Команды урока, по одной в том же окне

opencode --version

$env:OPENCODE_CONFIG = (Resolve-Path .\opencode.jsonc).Path

$env:NAPARNIK_TOKEN = Read-Host 'Токен шлюза' -MaskInput

opencode models --standalone | Select-String 'naparnik'

opencode run --standalone -m naparnik/naparnik "Ответь коротко: связь есть?"

При запросе токена вставьте полный токен шлюза nr_… и нажмите Enter. Не вставляйте секрет непосредственно в команду. Файл opencode.jsonc содержит только имя переменной.
Проверка пройдена, если клиент показывает модель naparnik/naparnik, выводит ответ и запрос появляется в журнале со статусом 200. Ответ настоящего сервиса может отличаться. На учебном стенде API 1С имитируется локально.

Если --standalone не завершился после ответа, проверьте журнал и завершите команду сочетанием Ctrl + C. После работы закройте окно PowerShell. Если модель не видна, проверьте имя файла, версию клиента и наличие переменных в том же окне. При 401 проверьте токен, его статус и состояние ключа в панели.

https://opencode.ai/docs/providers/
https://opencode.ai/docs/config/
