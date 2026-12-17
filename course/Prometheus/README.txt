Урок 18. Слушатели и Prometheus

Шлюз и Prometheus запущены на одном компьютере с Windows x64.
В учебном примере используется Prometheus 3.17.0.

1. В Naparnik Admin откройте «Система → Слушатели».
   Оставьте существующие адреса админки и шлюза. Нажмите «Добавить слушатель».
   Введите 127.0.0.1:47835 и выберите «metrics — Prometheus».
   Включите переключатель слева и нажмите «Сохранить».

2. Откройте PowerShell и проверьте ответ слушателя.

curl.exe -fsS http://127.0.0.1:47835/metrics | Select-String '^naparnik_admin_up '

   Ожидается строка naparnik_admin_up 1. Чтобы увидеть все показатели,
   откройте http://127.0.0.1:47835/metrics в браузере.

3. Скачайте ZIP для Windows amd64 с https://prometheus.io/download/
   Распакуйте в отдельную папку и положите naparnik.yml из урока
   рядом с prometheus.exe. Откройте PowerShell в этой папке.

.\promtool.exe check config .\naparnik.yml

   После SUCCESS запустите сервер. Оставьте окно открытым.

.\prometheus.exe --config.file=naparnik.yml --web.listen-address=127.0.0.1:9090

   Чтобы остановить учебный сервер, нажмите Ctrl+C в этом окне.
   Если Prometheus уже работает, добавьте только задание от строки
   «- job_name» до конца файла в имеющийся список scrape_configs.
   Проверьте рабочий файл через promtool и примените изменения
   принятым у вас способом. Не заменяйте весь файл учебным примером.

4. Откройте http://127.0.0.1:9090/targets и найдите naparnik-admin.
   После первого опроса ожидается UP. На http://127.0.0.1:9090/query
   вставляйте выражения по одному и нажимайте Execute.

   Успешен ли последний опрос цели?
up{job="naparnik-admin"}

   Сколько запросов завершил движок с момента запуска шлюза?
naparnik_admin_gateway_requests_total{job="naparnik-admin"}

   Сколько из них вернули код 429?
naparnik_admin_gateway_requests_total{job="naparnik-admin",code="429"}

   Среднее число запросов в секунду за пять минут по протоколам
sum by (protocol) (rate(naparnik_admin_gateway_requests_total{job="naparnik-admin"}[5m]))

   Входные, выходные и кэшированные токены по протоколам
naparnik_admin_gateway_tokens_total{job="naparnik-admin"}

   Кэшированные токены уже входят во входные. Расход виден, когда 1С
   вернула статистику. Запросы, отклонённые до входа в движок,
   в эти счётчики не входят. При перезапуске шлюза счётчики обнуляются.

Если up равен нулю, откройте Target health и прочитайте ошибку.
Повторите шаг 2 с компьютера Prometheus. Проверьте переключатель,
адрес, порт и HTTP/HTTPS. Если результат запроса up пустой, проверьте
имя задания, загруженный файл и дождитесь первого опроса.
Единица у up говорит об успешном сборе. При этом у запросов через шлюз
могут быть ошибки. На стенде получены четыре ответа 200 и один ответ 429.

Сбор с другого компьютера

Слушатель метрик доступен без токена. Не открывайте его в интернет.
Для удалённого сбора укажите адрес частного интерфейса шлюза
в слушателе и в targets. Ограничьте входящие подключения к порту
адресом сервера Prometheus. Для HTTPS через значок замка укажите пути
к сертификату и ключу PEM. Добавьте scheme: https на уровне metrics_path
и настройте доверие к сертификату на стороне Prometheus.

Документация Prometheus
https://prometheus.io/docs/prometheus/latest/getting_started/
https://prometheus.io/docs/concepts/jobs_instances/
https://prometheus.io/docs/prometheus/latest/configuration/configuration/
