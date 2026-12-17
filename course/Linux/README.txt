Урок 03. Новая установка Naparnik Admin 1.13.1 в Linux

Вариант для обычного пользователя Ubuntu с Bash, curl, tar и sha256sum.
Служба пользователя systemd нужна только для шага 6. Команды установки
выполняйте последовательно в одном терминале, без sudo.

1. Определите архитектуру и создайте отдельную папку.

uname -m
mkdir -m 700 ~/naparnik-admin && cd ~/naparnik-admin

Если каталог уже существует, остановитесь. Проверьте путь командой pwd.
Не распаковывайте архив поверх действующей установки.

2. Скачайте два файла из релиза. Для x86_64 оставьте x64 в имени
архива. Для aarch64 замените x64 на arm64 до выполнения curl.

base=https://github.com/dsdred/1c-naparnik-admin/releases/download/v1.13.1
file=naparnik-admin-1.13.1-linux-x64.tar.gz
curl -fLO "$base/$file"
curl -fLO "$base/SHA256SUMS"

Страница релиза
https://github.com/dsdred/1c-naparnik-admin/releases/tag/v1.13.1

3. Проверьте архив. Продолжайте только при успешном результате проверки.

grep -F "$file" SHA256SUMS | sha256sum -c -

tar -xzf "$file" --strip-components=1
./naparnik-admin version

Ожидаемая версия — 1.13.1. При ошибке «Permission denied» проверьте
право на запуск и параметры монтирования. Используйте файловую систему
Linux с разрешённым выполнением программ.

4. Создайте конфигурацию и запустите шлюз в текущем терминале.

umask 077
cp -n config.example.yaml config.yaml
./naparnik-admin -config config.yaml serve

Рабочая папка — ~/naparnik-admin. Сохраняйте в ней config.yaml и data/.
При запущенном процессе оставьте этот терминал открытым.

5. Во втором терминале на том же компьютере проверьте шлюз.

curl -fsS http://127.0.0.1:47831/healthz

Ожидаемый ответ
{"status":"ok","version":"1.13.1"}

Откройте http://127.0.0.1:47830/ и задайте пароль администратора.
Для клиента OpenAI используйте http://127.0.0.1:47831/v1
Создание пользователя и токена показано в уроках 05 и 06.

Если сервер удалённый, откройте туннель на компьютере с браузером.
Замените user@server на свою учётную запись и адрес Linux-сервера.

ssh -N -L 127.0.0.1:47830:127.0.0.1:47830 user@server

Пока туннель работает, панель доступна на http://127.0.0.1:47830/
Туннель перенаправляет только порт панели.

6. По желанию включите запуск при входе пользователя через systemd.

В первом терминале нажмите Ctrl+C. Сохраните приложенный файл
naparnik-admin.service.user из папки course/Linux в ~/naparnik-admin.
Файл naparnik-admin.service из релизного архива рассчитан на другую
схему с системным пользователем и каталогами /opt и /etc.

cd ~/naparnik-admin
mkdir -p ~/.config/systemd/user
install -m 644 naparnik-admin.service.user ~/.config/systemd/user/naparnik-admin.service
systemctl --user daemon-reload
systemctl --user enable --now naparnik-admin
systemctl --user is-active naparnik-admin
curl -fsS http://127.0.0.1:47831/healthz

Ожидаемый статус — active. Если служба не запускается, проверьте
путь к программе, доступ к config.yaml и занятость портов.

journalctl --user -u naparnik-admin -n 30 --no-pager
systemctl --user restart naparnik-admin

Пользовательская служба по умолчанию зависит от сеанса пользователя.
Для постоянной работы после выхода обсудите с администратором
системную службу или режим linger для этой учётной записи.
https://man7.org/linux/man-pages/man1/loginctl.1.html

Перед резервным копированием остановите службу.
systemctl --user stop naparnik-admin

Скопируйте config.yaml и всю папку data/ вместе с мастер-ключом
в защищённое место. Запустите службу и проверьте /healthz.
systemctl --user start naparnik-admin
