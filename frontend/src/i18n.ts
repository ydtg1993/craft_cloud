import { lang } from "./api";
export const languages: Record<string, string> = {
  zh: "简体中文",
  en: "English",
  fr: "Français",
  de: "Deutsch",
  ru: "Русский",
  ko: "한국어",
};
const codes = Object.keys(languages);
const data = `
音视频预览|Media previews|Aperçus multimédias|Medienvorschau|Предпросмотр медиа|미디어 미리보기
可生成视频缩略图和音视频预览片段。|Video thumbnails and audio/video clips are available.|Miniatures et extraits audio et vidéo disponibles.|Videovorschaubilder und Medienclips sind verfügbar.|Доступны миниатюры видео и фрагменты аудио и видео.|동영상 썸네일 및 오디오와 동영상 미리보기를 만들 수 있습니다.
可选组件，从 GitHub 下载 Jellyfin FFmpeg 并校验后安装。|Optional. Download Jellyfin FFmpeg from GitHub, verify it and install.|Optionnel. Télécharger Jellyfin FFmpeg depuis GitHub, vérifier et installer.|Optional. Jellyfin FFmpeg von GitHub herunterladen, prüfen und installieren.|По желанию. Скачать Jellyfin FFmpeg с GitHub, проверить и установить.|선택 사항. GitHub에서 Jellyfin FFmpeg를 다운로드하고 검증 후 설치합니다.
已就绪|Ready|Prêt|Bereit|Готово|준비 완료
处理中…|Working…|En cours…|In Arbeit…|Обработка…|처리 중…
安装 FFmpeg|Install FFmpeg|Installer FFmpeg|FFmpeg installieren|Установить FFmpeg|FFmpeg 설치
离线浏览|Browse offline|Hors ligne|Offline lesen|Без сети|오프라인 탐색
重新连接|Reconnect|Reconnecter|Verbinden|Подключиться|다시 연결
你的私人云盘|Your private cloud|Votre cloud privé|Deine private Cloud|Ваше облако|나만의 클라우드
存储、预览、同步，一处搞定。|Store, preview and sync in one place.|Stockez, consultez et synchronisez vos fichiers.|Speichern, ansehen und synchronisieren.|Хранение, просмотр и синхронизация.|저장, 미리 보기, 동기화를 한곳에서.
连接 Telegram|Connect to Telegram|Accès à Telegram|Telegram verbinden|Вход в Telegram|Telegram 연결
输入应用凭据，生成登录二维码。|Enter your app credentials to get a QR code.|Saisissez vos identifiants pour obtenir un QR code.|Zugangsdaten für den QR-Code eingeben.|Введите данные приложения для QR-кода.|앱 정보를 입력해 QR 코드를 생성하세요.
请输入|Enter|Saisir|Eingeben|Введите|입력
获取 API 凭据|Get API credentials|Obtenir les clés API|API-Daten abrufen|Получить ключи API|API 정보 받기
生成二维码|Generate QR code|Générer le QR code|QR-Code erstellen|Создать QR-код|QR 코드 생성
使用本地模式|Use local mode|Utiliser le mode local|Lokal verwenden|Локальный режим|로컬 모드 사용
正在打开浏览器…|Opening the browser…|Ouverture du navigateur…|Browser wird geöffnet…|Открытие браузера…|브라우저 여는 중…
无法打开浏览器，请复制网址后手动访问。|Couldn’t open the browser. Copy the URL and open it manually.|Ouverture impossible. Copiez l’adresse dans votre navigateur.|Browser konnte nicht geöffnet werden. Bitte die Adresse kopieren und im Browser öffnen.|Не удалось открыть браузер. Скопируйте адрес и откройте его вручную.|브라우저를 열 수 없습니다. 주소를 복사해 직접 열어 주세요.
请在浏览器中继续。未弹出时可复制网址。|Continue in your browser. If it didn’t open, copy the URL.|Continuez dans votre navigateur. S’il ne s’ouvre pas, copiez l’adresse.|Bitte im Browser fortfahren. Falls er sich nicht öffnet, Adresse kopieren.|Продолжите в браузере. Если он не открылся, скопируйте адрес.|브라우저에서 계속하세요. 열리지 않으면 주소를 복사하세요.
复制网址|Copy URL|Copier l’adresse|Adresse kopieren|Копировать адрес|주소 복사
网址已复制|URL copied|Adresse copiée|Adresse kopiert|Адрес скопирован|주소가 복사되었습니다
请手动复制网址|Copy the URL manually|Copiez l’adresse manuellement|Adresse bitte manuell kopieren|Скопируйте адрес вручную|주소를 직접 복사해 주세요
登录凭据仅保存在本机|Credentials stay on this device|Identifiants conservés sur cet appareil|Zugangsdaten bleiben auf diesem Gerät|Ключи хранятся на этом устройстве|로그인 정보는 이 기기에만 저장됩니다
扫码登录|Scan to sign in|Scanner pour se connecter|Zum Anmelden scannen|Вход по QR-коду|QR 코드로 로그인
打开 Telegram，进入设置 → 设备 → 连接桌面设备。|In Telegram, go to Settings → Devices → Link Desktop Device.|Telegram → Paramètres → Appareils → Connecter un appareil.|Telegram → Einstellungen → Geräte → Gerät verknüpfen.|Telegram → Настройки → Устройства → Подключить устройство.|Telegram → 설정 → 기기 → 데스크톱 기기 연결.
两步验证|Two-step verification|Double authentification|Zwei-Schritt-Verifizierung|Двухэтапная проверка|2단계 인증
密码|Password|Mot de passe|Passwort|Пароль|비밀번호
显示密码|Show password|Afficher le mot de passe|Passwort anzeigen|Показать пароль|비밀번호 표시
我的文件|My files|Mes fichiers|Meine Dateien|Мои файлы|내 파일
传输任务|Transfers|Transferts|Übertragungen|Передачи|전송
自动同步|Auto sync|Synchronisation|Auto-Sync|Синхронизация|자동 동기화
设置|Settings|Paramètres|Einstellungen|Настройки|설정
关于|About|À propos|Info|О программе|정보
今日上传|Uploaded today|Envois du jour|Heute gesendet|Загружено за день|오늘 업로드
个文件|files|fichiers|Dateien|файлов|개 파일
本地模式|Local mode|Mode local|Lokaler Modus|Локально|로컬 모드
仅此设备|This device only|Cet appareil|Nur dieses Gerät|На устройстве|이 기기만
主题|Theme|Thème|Design|Тема|테마
文件总量|Total stored|Volume total|Gesamt|Всего|전체 용량
本次下载|Downloaded this session|Reçus cette session|Jetzt geladen|За сеанс скачано|이번 세션 다운로드
账号|Account|Compte|Konto|Аккаунт|계정
用户名|Username|Identifiant|Benutzername|Имя пользователя|사용자 이름
手机号|Phone|Téléphone|Telefon|Телефон|전화번호
文件仅保存在本机，不会发送到 Telegram。|Files stay on this device and are never sent to Telegram.|Les fichiers restent sur cet appareil sans envoi à Telegram.|Die Dateien bleiben lokal und werden nicht an Telegram gesendet.|Файлы хранятся локально без отправки в Telegram.|파일은 기기에만 저장되며 Telegram에 전송되지 않습니다.
正在恢复登录…|Restoring session…|Restauration de la session…|Sitzung wird geladen…|Восстановление сеанса…|로그인 복원 중…
暂时无法恢复登录|Can’t restore the session right now|Session indisponible|Sitzung derzeit nicht verfügbar|Не удалось восстановить сеанс|지금은 로그인을 복원할 수 없습니다
点击已保存的账号重试，或先离线浏览。|Select a saved account to retry, or browse offline.|Sélectionnez un compte enregistré pour réessayer ou continuez hors ligne.|Gespeichertes Konto für einen neuen Versuch wählen oder offline fortfahren.|Выберите сохранённую учётную запись для повтора или работайте без сети.|저장된 계정으로 다시 시도하거나 오프라인으로 탐색하세요.
重新登录|Sign in again|Se reconnecter|Erneut anmelden|Войти снова|다시 로그인
登录会话已保存，下次启动将自动连接。|Session saved. The app will reconnect on startup.|Session enregistrée. Reconnexion automatique au démarrage.|Sitzung gespeichert. Beim nächsten Start erfolgt die Verbindung automatisch.|Сеанс сохранён. При следующем запуске подключение произойдёт автоматически.|로그인 정보가 저장되었습니다. 다음 실행 시 자동으로 연결됩니다.
请解锁系统钥匙串，并检查数据目录的写入权限。|Unlock the system keychain and check write access to the data folder.|Déverrouillez le trousseau système et vérifiez les droits d’écriture sur le dossier de données.|Systemschlüsselbund entsperren und Schreibrechte für den Datenordner prüfen.|Разблокируйте системную связку ключей и проверьте права записи в папку данных.|시스템 키체인의 잠금을 해제하고 데이터 폴더 쓰기 권한을 확인하세요.
登录会话未保存，退出应用后可能需要重新扫码。|Session not saved. You may need to scan again after quitting.|Session non enregistrée. Vous devrez peut-être scanner le code à nouveau après avoir quitté l’application.|Sitzung nicht gespeichert. Nach dem Beenden ist eventuell ein neuer Scan nötig.|Сеанс не сохранён. После выхода может потребоваться повторное сканирование.|세션이 저장되지 않았습니다. 앱 종료 후 다시 스캔해야 할 수 있습니다.
重试保存|Retry saving|Réessayer|Erneut speichern|Сохранить снова|다시 저장
添加账号|Add account|Ajouter un compte|Konto hinzufügen|Добавить аккаунт|계정 추가
退出登录|Sign out|Déconnexion|Abmelden|Выйти|로그아웃
退出应用|Quit app|Quitter|Beenden|Закрыть приложение|앱 종료
将移除本机登录凭据，下次需要重新扫码。|This removes the saved login from this device. You’ll need to scan again.|Les identifiants enregistrés sur cet appareil seront supprimés. Vous devrez scanner à nouveau.|Die Anmeldedaten werden von diesem Gerät entfernt. Beim nächsten Mal ist ein neuer Scan nötig.|Данные входа будут удалены с этого устройства. При следующем входе потребуется снова отсканировать код.|이 기기에 저장된 로그인 정보가 삭제됩니다. 다음 로그인 시 다시 스캔해야 합니다.
运行中的任务将中断，已保存的文件会保留。|Running tasks will stop. Saved files will be kept.|Les tâches en cours seront arrêtées. Les fichiers sont conservés.|Laufende Aufgaben werden gestoppt. Dateien bleiben erhalten.|Задачи остановятся. Файлы сохранятся.|실행 중인 작업이 중지되며 파일은 유지됩니다.
项目主页|Website|Site web|Website|Сайт|웹사이트
数据迁移|Data migration|Migration|Datenmigration|Перенос данных|데이터 이전
导入旧版|Import from v1|Importer depuis v1|Aus v1 importieren|Импорт из v1|v1에서 가져오기
只读导入，旧版自动同步保持关闭。|Read-only import. Legacy sync stays off.|Import en lecture seule. Synchro v1 désactivée.|Nur Lesezugriff. Alter Auto-Sync bleibt aus.|Только чтение. Синхронизация v1 отключена.|읽기 전용 가져오기. 기존 동기화는 꺼진 상태로 유지됩니다.
同时导入旧版配置|Include v1 settings|Inclure les paramètres v1|Einstellungen übernehmen|Перенести настройки|기존 설정 포함
导入完成|Import complete|Import terminé|Import abgeschlossen|Импорт завершён|가져오기 완료
偏好设置|Preferences|Préférences|Optionen|Параметры|환경설정
保存|Save|Enregistrer|Speichern|Сохранить|저장
设置已保存|Settings saved|Paramètres enregistrés|Gespeichert|Настройки сохранены|설정 저장됨
界面与下载|Appearance and downloads|Interface et téléchargements|Ansicht und Downloads|Вид и скачивание|화면 및 다운로드
语言|Language|Langue|Sprache|Язык|언어
浅色|Light|Clair|Hell|Светлая|밝게
深色|Dark|Sombre|Dunkel|Тёмная|어둡게
默认下载目录|Download location|Dossier de destination|Downloadordner|Папка загрузок|다운로드 폴더
传输与同步|Transfers and sync|Transferts et synchro|Übertragung und Sync|Передачи и синхронизация|전송 및 동기화
失败重试次数|Retries on failure|Nouvelles tentatives|Wiederholungen|Повторы при сбое|재시도 횟수
并发任务数|Concurrent tasks|Tâches simultanées|Parallele Aufgaben|Параллельные задачи|동시 작업 수
单文件上限|Max file size|Taille par fichier|Max. Dateigröße|Размер файла|파일 크기 제한
上传文件夹时忽略目录层级|Flatten uploaded folders|Ignorer les sous-dossiers à l’envoi|Ordnerstruktur beim Hochladen ignorieren|Игнорировать структуру папок при отправке|폴더 구조를 무시하고 업로드
开启后，所有文件直接放入当前目录，重名文件会跳过。|Put all files directly in the current folder and skip duplicate names.|Place tous les fichiers dans le dossier actuel et ignore les doublons de nom.|Alle Dateien direkt im aktuellen Ordner ablegen und gleiche Namen überspringen.|Все файлы попадут в текущую папку. Файлы с совпадающими именами будут пропущены.|모든 파일을 현재 폴더에 바로 저장하고 이름이 같은 파일은 건너뜁니다.
开关不影响目标频道，文件始终发往当前目录所属的频道。|Files always go to the channel associated with the current folder.|Les fichiers sont toujours envoyés au canal du dossier actuel.|Dateien werden immer an den Kanal des aktuellen Ordners gesendet.|Файлы всегда отправляются в канал текущей папки.|파일은 항상 현재 폴더에 연결된 채널로 전송됩니다.
上传目标已变化，请重新选择文件|The destination changed. Select the files again.|La destination a changé. Sélectionnez à nouveau les fichiers.|Das Ziel hat sich geändert. Bitte Dateien erneut auswählen.|Папка назначения изменилась. Выберите файлы заново.|업로드 대상이 변경되었습니다. 파일을 다시 선택하세요.
每日上传限制|Daily upload limits|Limites quotidiennes|Tageslimits|Дневные лимиты|일일 업로드 제한
每日容量|Daily volume|Volume par jour|Tagesvolumen|Объём за день|일일 용량
每日文件数|Files per day|Fichiers par jour|Dateien pro Tag|Файлов за день|일일 파일 수
新建文件夹|New folder|Nouveau dossier|Neuer Ordner|Новая папка|새 폴더
上传|Upload|Envoyer|Hochladen|Загрузить|업로드
上传文件|Upload files|Envoyer des fichiers|Dateien hochladen|Загрузить файлы|파일 업로드
上传选项|Upload options|Options d’envoi|Upload-Optionen|Параметры загрузки|업로드 옵션
上传文件夹|Upload folder|Envoyer un dossier|Ordner hochladen|Загрузить папку|폴더 업로드
下载|Download|Télécharger|Herunterladen|Скачать|다운로드
重命名|Rename|Renommer|Umbenennen|Переименовать|이름 변경
移动到|Move to|Déplacer|Verschieben|Переместить|이동
修复频道|Repair channel|Réparer le canal|Kanal reparieren|Исправить канал|채널 복구
删除|Delete|Supprimer|Löschen|Удалить|삭제
属性|Properties|Propriétés|Eigenschaften|Свойства|속성
预览|Preview|Aperçu|Vorschau|Просмотр|미리 보기
缓存预览|Cached preview|Aperçu en cache|Vorschau im Cache|Из кеша|캐시된 미리 보기
搜索所有文件|Search all files|Rechercher un fichier|Dateien suchen|Поиск по файлам|모든 파일 검색
日期筛选|Filter by date|Filtrer par date|Nach Datum filtern|По дате|날짜 필터
开始时间|Start time|Début|Startzeit|Начало|시작 시간
结束时间|End time|Fin|Endzeit|Конец|종료 시간
上个月|Previous month|Mois précédent|Vorheriger Monat|Предыдущий месяц|이전 달
下个月|Next month|Mois suivant|Nächster Monat|Следующий месяц|다음 달
今天|Today|Aujourd’hui|Heute|Сегодня|오늘
现在|Now|Maintenant|Jetzt|Сейчас|지금
秒|sec|s|Sek.|с|초
请输入有效的日期和时间|Enter a valid date and time|Saisissez une date et une heure valides|Gültiges Datum und Uhrzeit eingeben|Введите верные дату и время|유효한 날짜와 시간을 입력하세요
开始时间不能晚于结束时间|Start time must not be after end time|Le début doit précéder ou égaler la fin|Die Startzeit darf nicht nach der Endzeit liegen|Начало не может быть позже окончания|시작 시간은 종료 시간보다 늦을 수 없습니다
当前是本地模式。连接 Telegram 后即可扫描已加入的群组和频道，本地文件不会自动上传。|You’re in local mode. Connect to Telegram to scan your groups and channels. Local files won’t upload automatically.|Mode local. Connectez Telegram pour rechercher vos groupes et canaux. Vos fichiers locaux ne seront pas envoyés automatiquement.|Lokaler Modus. Verbinde Telegram, um deine Gruppen und Kanäle zu finden. Lokale Dateien werden nicht automatisch hochgeladen.|Сейчас включён локальный режим. Подключите Telegram для поиска ваших групп и каналов. Локальные файлы не будут отправлены автоматически.|로컬 모드입니다. Telegram에 연결하면 가입한 그룹과 채널을 검색할 수 있습니다. 로컬 파일은 자동으로 업로드되지 않습니다.
当前正在离线浏览。重新连接 Telegram 后即可扫描群组和频道。|You’re offline. Reconnect to Telegram to scan your groups and channels.|Vous êtes hors ligne. Reconnectez Telegram pour rechercher vos groupes et canaux.|Du bist offline. Verbinde Telegram erneut, um deine Gruppen und Kanäle zu finden.|Вы не в сети. Подключитесь к Telegram для поиска групп и каналов.|오프라인 상태입니다. Telegram에 다시 연결하면 그룹과 채널을 검색할 수 있습니다.
扫描 Telegram|Scan Telegram|Scanner Telegram|Telegram scannen|Сканировать Telegram|Telegram 검색
选择已有群组或频道，加入后自动查找历史附件。文件按需下载。|Select groups or channels to index past attachments. Files download on demand.|Sélectionnez des groupes ou canaux pour retrouver les pièces jointes. Téléchargement à la demande.|Gruppen oder Kanäle auswählen, um frühere Anhänge zu finden. Download bei Bedarf.|Выберите группы и каналы для поиска вложений. Файлы скачиваются по запросу.|그룹이나 채널을 선택하면 이전 첨부 파일을 찾습니다. 파일은 필요할 때 다운로드됩니다.
搜索名称或 ID|Search by name or ID|Rechercher par nom ou ID|Nach Name oder ID suchen|Поиск по названию или ID|이름 또는 ID 검색
关闭|Close|Fermer|Schließen|Закрыть|닫기
全部|All|Tout|Alle|Все|전체
群组|Groups|Groupes|Gruppen|Группы|그룹
超级群组|Supergroup|Supergroupe|Supergruppe|Супергруппа|슈퍼그룹
频道|Channels|Canaux|Kanäle|Каналы|채널
已加入|Added|Ajouté|Hinzugefügt|Добавлено|추가됨
只读|Read only|Lecture seule|Nur Lesen|Только чтение|읽기 전용
可上传|Can upload|Envoi autorisé|Upload möglich|Можно отправлять|업로드 가능
内容受保护|Protected|Protégé|Geschützt|Защищено|보호됨
加入我的文件|Add to My files|Ajouter à mes fichiers|Zu Dateien hinzufügen|В мои файлы|내 파일에 추가
未找到群组或频道|No groups or channels found|Aucun groupe ou canal trouvé|Keine Gruppen oder Kanäle gefunden|Группы и каналы не найдены|그룹이나 채널이 없습니다
找回文件|Find files|Retrouver les fichiers|Dateien finden|Найти файлы|파일 찾기
继续找回|Resume scan|Reprendre|Fortsetzen|Продолжить|검색 계속
刷新资源|Refresh files|Actualiser les fichiers|Dateien aktualisieren|Обновить файлы|파일 새로고침
已检查消息|Messages checked|Messages vérifiés|Geprüfte Nachrichten|Проверено сообщений|확인한 메시지
新增文件|New files|Nouveaux fichiers|Neue Dateien|Новых файлов|새 파일
此会话只读，可以下载已有文件。|Read only. Existing files are available to download.|Lecture seule. Vous pouvez télécharger les fichiers existants.|Nur Lesezugriff. Vorhandene Dateien können heruntergeladen werden.|Только чтение. Доступно скачивание файлов.|읽기 전용입니다. 기존 파일을 다운로드할 수 있습니다.
将历史附件加入当前目录，保留已有文件和目录结构。|Add missing attachments here and keep existing files and folders.|Ajouter ici les pièces jointes manquantes sans modifier les fichiers et dossiers existants.|Fehlende Anhänge hier hinzufügen. Vorhandene Dateien und Ordner bleiben erhalten.|Добавить сюда недостающие вложения, сохранив файлы и папки.|누락된 첨부 파일을 여기에 추가하고 기존 파일과 폴더를 유지합니다.
重新检查全部历史消息|Rescan all messages|Vérifier tout l’historique|Alle Nachrichten erneut prüfen|Проверить всю историю|전체 메시지 다시 검색
从我的文件移除|Remove from My files|Retirer de mes fichiers|Aus Dateien entfernen|Убрать из моих файлов|내 파일에서 제거
仅移除本地目录、索引和预览缓存。保留 Telegram 会话和消息。|Only the local folder, index and previews will be removed. Telegram chats and messages stay intact.|Seuls le dossier local, l’index et les aperçus seront supprimés. Les messages Telegram seront conservés.|Nur der lokale Ordner, der Index und die Vorschauen werden entfernt. Telegram-Chats und Nachrichten bleiben erhalten.|Удалятся локальная папка, индекс и кэш просмотра. Чаты и сообщения в Telegram сохранятся.|로컬 폴더, 색인 및 미리보기 캐시만 삭제합니다. Telegram 대화와 메시지는 유지됩니다.
全部文件|All files|Tous les fichiers|Alle Dateien|Все файлы|전체 파일
搜索结果|Results|Résultats|Ergebnisse|Результаты|검색 결과
默认排序|Default order|Ordre par défaut|Standard|По умолчанию|기본 정렬
名称 A-Z|Name A–Z|Nom A–Z|Name A–Z|Имя А–Я|이름 오름차순
名称 Z-A|Name Z–A|Nom Z–A|Name Z–A|Имя Я–А|이름 내림차순
最新优先|Newest first|Plus récents|Neueste zuerst|Сначала новые|최신순
最早优先|Oldest first|Plus anciens|Älteste zuerst|Сначала старые|오래된순
最大优先|Largest first|Plus grands|Größte zuerst|Сначала большие|큰 파일순
最小优先|Smallest first|Plus petits|Kleinste zuerst|Сначала малые|작은 파일순
已选|Selected|Sélection|Auswahl|Выбрано|선택됨
本地文件空间|Local storage|Stockage local|Lokaler Speicher|Локальные файлы|로컬 저장소
频道与文件夹|Channels and folders|Canaux et dossiers|Kanäle und Ordner|Каналы и папки|채널 및 폴더
请先进入普通文件夹或收藏夹|Open a folder or Saved Messages to upload|Ouvrez un dossier ou Messages enregistrés|Ordner oder Gespeichertes zum Hochladen öffnen|Откройте папку или Избранное для загрузки|폴더나 저장한 메시지를 열어 업로드하세요
打开收藏夹|Open saved|Mes favoris|Gespeichertes|Избранное|저장한 메시지 열기
收藏夹|Saved|Favoris|Gespeichert|Избранное|저장한 메시지
名称|Name|Nom|Name|Имя|이름
原始名称|Original name|Nom original|Originalname|Исходное имя|원래 이름
大小|Size|Taille|Größe|Размер|크기
时间|Date|Date|Datum|Дата|날짜
类型|Type|Type|Typ|Тип|유형
文件夹|Folder|Dossier|Ordner|Папка|폴더
操作|Actions|Actions|Aktionen|Действия|작업
打开|Open|Ouvrir|Öffnen|Открыть|열기
刷新|Refresh|Actualiser|Aktualisieren|Обновить|새로 고침
清除|Clear|Effacer|Leeren|Сбросить|지우기
取消|Cancel|Annuler|Abbrechen|Отмена|취소
确认|Confirm|Confirmer|Bestätigen|Подтвердить|확인
已加入队列|Queued|En attente|Eingereiht|В очереди|대기열에 추가됨
已跳过|Skipped|Ignorés|Übersprungen|Пропущено|건너뜀
未找到文件|No matches|Aucun résultat|Keine Treffer|Ничего не найдено|검색 결과 없음
文件夹为空|This folder is empty|Dossier vide|Leerer Ordner|Папка пуста|빈 폴더입니다
输入名称以确认|Enter the name to confirm|Saisissez le nom pour confirmer|Zum Bestätigen Namen eingeben|Введите имя для подтверждения|확인하려면 이름을 입력하세요
选择目标目录|Choose a destination|Choisir le dossier cible|Zielordner wählen|Выберите папку|대상 폴더 선택
将新建频道并保留旧消息引用。|Create a new channel and keep old message references.|Nouveau canal. Liens précédents conservés.|Neuer Kanal. Alte Verweise bleiben erhalten.|Будет создан канал с сохранением старых ссылок.|새 채널을 만들고 기존 메시지 참조를 유지합니다.
退出频道|Leave channel|Quitter le canal|Kanal verlassen|Выйти из канала|채널 나가기
将依次退出所选频道，保留频道和消息。重新加入私有频道可能需要邀请。|Leave selected channels one at a time. Channels and messages remain. Rejoining private channels may require an invite.|Vous quitterez les canaux un à un. Les messages resteront. Une invitation peut être nécessaire pour revenir.|Ausgewählte Kanäle werden nacheinander verlassen. Nachrichten bleiben erhalten. Für die Rückkehr ist ggf. eine Einladung nötig.|Вы покинете каналы по очереди. Сообщения сохранятся. Для повторного входа может понадобиться приглашение.|선택한 채널에서 순서대로 나갑니다. 채널과 메시지는 유지되며 재가입 시 초대가 필요할 수 있습니다.
创建者无法直接退出，可选择“从我的文件移除”。|Creators cannot leave directly. You can remove the folder from My Files instead.|Le créateur ne peut pas quitter directement le canal. Il peut le retirer de Mes fichiers.|Ersteller können den Kanal nicht direkt verlassen. Entfernen Sie ihn ggf. aus „Meine Dateien“.|Создатель не может выйти напрямую. Можно убрать канал из раздела «Мои файлы».|개설자는 바로 나갈 수 없습니다. 내 파일에서 폴더를 제거할 수 있습니다.
将分批删除所选文件及子目录内的 Telegram 消息。此操作不可撤销，本地源文件不受影响。|Telegram messages for selected files and all subfolders will be deleted in batches. This cannot be undone. Local originals are kept.|Les messages Telegram des fichiers et sous-dossiers seront supprimés par lots. Action irréversible. Les originaux locaux sont conservés.|Telegram-Nachrichten der Dateien und Unterordner werden stapelweise gelöscht. Dies ist endgültig. Lokale Originale bleiben erhalten.|Сообщения Telegram для выбранных файлов и вложенных папок будут удалены группами без возможности восстановления. Локальные оригиналы сохранятся.|선택한 파일과 하위 폴더에 해당하는 Telegram 메시지를 일괄 삭제합니다. 되돌릴 수 없으며 로컬 원본은 유지됩니다.
暂停本批|Pause batch|Suspendre le lot|Stapel pausieren|Приостановить пакет|일괄 일시정지
继续本批|Resume batch|Reprendre le lot|Stapel fortsetzen|Продолжить пакет|일괄 재개
取消剩余任务|Cancel remaining|Annuler le reste|Rest abbrechen|Отменить оставшиеся|남은 작업 취소
批量删除|Batch delete|Suppression groupée|Stapellöschung|Пакетное удаление|일괄 삭제
删除间隔|Deletion delay|Délai de suppression|Löschintervall|Интервал удаления|삭제 간격
删除批次|Delete batches|Lots de suppression|Löschvorgänge|Пакеты удаления|삭제 묶음
将移除所选项目及其内容，本地源文件不受影响。|Remove selected items and their contents. Source files stay on this device.|Éléments et contenus supprimés. Originaux locaux conservés.|Auswahl und Inhalt entfernen. Lokale Originale bleiben erhalten.|Выбранные объекты будут удалены. Исходники сохранятся.|선택한 항목과 내용을 삭제합니다. 원본은 유지됩니다.
任务记录|Task history|Historique|Verlauf|История|작업 기록
进行中|Active|En cours|Aktiv|Активно|진행 중
暂无传输任务|No transfers yet|Aucun transfert|Keine Übertragungen|Нет передач|전송 내역 없음
暂停|Pause|Pause|Pausieren|Пауза|일시 정지
重试|Retry|Réessayer|Wiederholen|Повторить|재시도
请先确认远端未完成此操作，避免重复发送。|Check that the remote operation did not finish before retrying.|Vérifiez que l’envoi a échoué avant de réessayer.|Vor erneutem Senden den Status im Kanal prüfen.|Сначала убедитесь, что операция не выполнена.|중복 전송을 막기 위해 원격 작업 결과를 확인하세요.
托盘自动同步|Sync in system tray|Synchro en arrière-plan|Sync im Infobereich|Фоновая синхронизация|트레이 자동 동기화
窗口关闭到托盘后开始倒计时，恢复窗口时暂停。|The timer runs while the window is hidden in the tray and pauses when restored.|Le minuteur tourne en arrière-plan et se met en pause à la réouverture.|Der Timer läuft bei ausgeblendetem Fenster und pausiert beim Öffnen.|Таймер работает в трее и останавливается при открытии окна.|트레이로 닫으면 타이머가 시작되고 창을 열면 멈춥니다.
添加同步文件夹|Add sync folder|Ajouter un dossier synchronisé|Sync-Ordner hinzufügen|Добавить папку синхронизации|동기화 폴더 추가
同步文件夹|Sync folder|Dossier synchronisé|Sync-Ordner|Папка синхронизации|동기화 폴더
同步属性|Sync properties|Propriétés de synchronisation|Sync-Eigenschaften|Свойства синхронизации|동기화 속성
基本信息|Basic information|Informations générales|Allgemeine Informationen|Основные сведения|기본 정보
扫描间隔|Scan interval|Intervalle d’analyse|Scanintervall|Интервал сканирования|검색 간격
间隔单位|Interval unit|Unité de temps|Zeiteinheit|Единица времени|시간 단위
同步进度|Sync progress|Progression|Sync-Fortschritt|Ход синхронизации|동기화 진행률
剩余倒计时|Time left|Temps restant|Verbleibende Zeit|Оставшееся время|남은 시간
本地删除时|On local deletion|Suppression locale|Bei lokalem Löschen|При удалении локально|로컬 삭제 시
已停止监视|Watching stopped|Suivi arrêté|Überwachung beendet|Наблюдение остановлено|감시 중지됨
恢复监视|Resume watching|Reprendre le suivi|Überwachung fortsetzen|Возобновить наблюдение|감시 재개
等待频道绑定|Awaiting channel|En attente du canal|Warte auf Kanal|Ожидание канала|채널 연결 대기 중
适用于当前账号的所有同步文件夹。|Applies to all sync folders for this account.|Pour tous les dossiers synchronisés de ce compte.|Gilt für alle Sync-Ordner dieses Kontos.|Действует для всех папок синхронизации этого аккаунта.|현재 계정의 모든 동기화 폴더에 적용됩니다.
托盘自动同步已开启。|Sync in the system tray is on.|La synchronisation en arrière-plan est activée.|Synchronisierung im Infobereich ist aktiviert.|Фоновая синхронизация включена.|트레이 자동 동기화가 켜져 있습니다.
托盘自动同步已关闭，可在属性中开启。|Tray sync is off. Enable it in properties.|La synchronisation est désactivée. Activez-la dans les propriétés.|Hintergrund-Sync ist aus. In den Eigenschaften aktivieren.|Фоновая синхронизация отключена. Включите её в свойствах.|트레이 자동 동기화가 꺼져 있습니다. 속성에서 켤 수 있습니다.
最近同步任务|Last sync task|Dernière tâche de synchro|Letzter Sync-Auftrag|Последняя задача синхронизации|최근 동기화 작업
旧版本未保留监视设置，恢复时请重新配置。|The earlier version did not keep watch settings. Set them again when resuming.|L’ancienne version n’a pas conservé les paramètres. Reconfigurez-les à la reprise.|Die frühere Version hat die Einstellungen nicht gespeichert. Beim Fortsetzen neu festlegen.|Предыдущая версия не сохранила настройки. Задайте их при возобновлении.|이전 버전은 감시 설정을 저장하지 않았습니다. 재개할 때 다시 설정하세요.
上次同步|Last sync|Dernière synchro|Letzter Sync|Последняя синхронизация|최근 동기화
间隔|Every|Intervalle|Intervall|Интервал|간격
立即同步或停止监视会取消此目录尚未提交的自动任务。|Syncing now or stopping monitoring cancels unsent automatic tasks in this folder.|Synchroniser maintenant ou arrêter la surveillance annule les tâches automatiques non envoyées de ce dossier.|Jetzt synchronisieren oder die Überwachung beenden bricht ausstehende automatische Aufgaben in diesem Ordner ab.|Синхронизация вручную или остановка наблюдения отменяет неотправленные автоматические задания этой папки.|지금 동기화하거나 모니터링을 중지하면 이 폴더의 전송 전 자동 작업이 취소됩니다.
立即同步|Sync now|Synchroniser|Jetzt abgleichen|Запустить|지금 동기화
打开频道|Open channel|Ouvrir le canal|Kanal öffnen|Открыть канал|채널 열기
编辑|Edit|Modifier|Bearbeiten|Изменить|편집
停止监视|Stop watching|Arrêter le suivi|Überwachung beenden|Остановить|감시 중지
确认删除|Confirm deletion|Confirmer la suppression|Löschen bestätigen|Подтвердить удаление|삭제 확인
保留本地文件、云端副本及目录记录。|Keep local files, cloud copies and folder records.|Les fichiers, copies et dossiers seront conservés.|Lokale Dateien, Cloud-Kopien und Ordner behalten.|Файлы, копии и записи папок сохранятся.|로컬 파일, 클라우드 사본과 폴더 기록을 유지합니다.
频道名称|Channel name|Nom du canal|Kanalname|Название канала|채널 이름
将本地删除同步到云端|Mirror local deletions to the cloud|Répercuter les suppressions locales|Löschungen in die Cloud übertragen|Удалять в облаке вслед за локальным удалением|로컬 삭제를 클라우드에 반영
我确认允许删除对应的云端文件。|I allow deletion of matching cloud files.|J’autorise la suppression des copies cloud.|Ich erlaube das Löschen zugehöriger Cloud-Dateien.|Я разрешаю удалять соответствующие копии.|해당 클라우드 파일 삭제에 동의합니다.
复用同步目录|Reuse sync folder|Réutiliser un dossier|Sync-Ordner übernehmen|Использовать папку|동기화 폴더 재사용
创建新频道|Create a new channel|Créer un canal|Neuer Kanal|Новый канал|새 채널 만들기
保留同步副本|Keep remote copies|Garder les copies|Kopien behalten|Сохранять копии|사본 유지
清理缓存|Clear cache|Vider le cache|Cache leeren|Очистить кеш|캐시 지우기
重建索引|Rebuild index|Reconstruire l’index|Index neu erstellen|Перестроить индекс|인덱스 재구축
操作完成|Complete|Terminé|Fertig|Готово|완료
此格式无法播放，请下载后打开。|Cannot play this format. Download to open.|Format non lisible. Téléchargez ce fichier.|Format nicht abspielbar. Datei herunterladen.|Скачайте файл для просмотра.|재생할 수 없습니다. 다운로드 후 열어 주세요.
等待中|Waiting|En attente|Warten|Ожидание|대기 중
已暂停|Paused|En pause|Pausiert|Приостановлено|일시 정지
已取消|Cancelled|Annulé|Abgebrochen|Отменено|취소됨
已完成|Completed|Terminé|Fertig|Выполнено|완료
失败|Failed|Échec|Fehler|Ошибка|실패
待核对|Review needed|À vérifier|Prüfen|Проверить|확인 필요
扫描中|Scanning|Analyse|Scannen|Сканирование|스캔 중
空闲|Idle|Inactif|Inaktiv|Ожидание|유휴
分钟|min|min|Min.|мин|분
小时|hr|h|Std.|ч|시간
天|days|jours|Tage|дн.|일
编辑描述|Edit caption|Modifier la légende|Beschreibung ändern|Изменить подпись|설명 편집
文件描述|File caption|Légende|Dateibeschreibung|Подпись к файлу|파일 설명
跟随文件名|Use the file name|Suivre le nom du fichier|Dateinamen verwenden|Использовать имя файла|파일 이름 사용
带描述上传|Upload with caption|Envoyer avec légende|Mit Text hochladen|Загрузить с подписью|설명과 함께 업로드
留空可移除描述|Leave blank to clear the caption|Laisser vide pour effacer la légende|Zum Entfernen leer lassen|Оставьте пустым для удаления подписи|비워 두면 설명이 삭제됩니다
所选文件共用以下描述|Apply this caption to all selected files|Même légende pour tous les fichiers|Gleicher Text für alle Dateien|Общая подпись для выбранных файлов|선택한 파일에 같은 설명 적용
同步文件描述|Sync caption template|Légende des fichiers synchronisés|Text für synchronisierte Dateien|Шаблон подписи|동기화 설명 템플릿
留空使用文件名，可用 {name} 插入文件名。|Blank uses the file name. Insert it with {name}.|Vide pour le nom. Insérez-le avec {name}.|Leer für Dateiname. Mit {name} einfügen.|Пусто — имя файла. Вставьте его через {name}.|비우면 파일 이름 사용. {name}으로 이름 삽입.
用于新增和更新的文件，保留单独编辑的描述。|Applies to new and updated files. Individual captions take priority.|Nouveaux fichiers et mises à jour. Les légendes individuelles sont conservées.|Für neue und geänderte Dateien. Eigene Texte bleiben erhalten.|Для новых и изменённых файлов. Свои подписи сохраняются.|새 파일과 변경된 파일에 적용됩니다. 개별 설명은 유지됩니다.
自动调速|Adaptive pacing|Cadence automatique|Automatisches Tempo|Автотемп|자동 속도 조절
上传至少间隔 10 秒，每分钟最多 2 批。|Uploads are at least 10 seconds apart, up to 2 batches per minute.|Envois espacés de 10 s minimum, 2 lots par minute maximum.|Uploads mit mindestens 10 s Abstand, höchstens 2 pro Minute.|Интервал отправки от 10 с, до 2 пакетов в минуту.|업로드는 최소 10초 간격, 분당 최대 2회입니다.
删除至少间隔 3 秒，所有写入合计每分钟最多 4 批。|Deletions are at least 3 seconds apart. All writes combined are limited to 4 batches per minute.|Suppressions espacées de 3 s minimum. 4 lots par minute, toutes écritures confondues.|Löschungen mit mindestens 3 s Abstand. Insgesamt höchstens 4 Schreibvorgänge pro Minute.|Удаления с интервалом от 3 с. Всего не более 4 пакетов записи в минуту.|삭제는 최소 3초 간격이며 전체 쓰기 작업은 분당 최대 4회입니다.
队列积压、批量发送或失败时，系统会自动延长间隔。|The interval increases for long queues, grouped sends and failures.|Le délai augmente en cas de file chargée, d’envoi groupé ou d’échec.|Bei Rückstau, Gruppenversand oder Fehlern verlängert sich die Pause.|При большой очереди, групповой отправке или ошибках пауза увеличивается.|대기열이 길거나 그룹 전송 또는 실패 시 간격이 늘어납니다.
批量发送间隔|Batch delay|Délai entre lots|Gruppenpause|Пауза после группы|그룹 전송 간격
队列繁忙|Busy queue|File chargée|Hohe Auslastung|Очередь загружена|대기열 혼잡
失败后等待|Waiting after failure|Pause après échec|Pause nach Fehler|Пауза после ошибки|실패 후 대기
逐步恢复|Gradual recovery|Reprise progressive|Schrittweise Erholung|Плавное восстановление|점진적 복구
等待额度恢复|Waiting for capacity|Attente du quota|Warten auf Kontingent|Ожидание лимита|한도 복구 대기
发送策略|Sending policy|Règles d’envoi|Sendeoptionen|Режим отправки|전송 정책
五分钟上限（项）|Limit per 5 minutes|Limite par 5 minutes|Limit je 5 Minuten|Лимит за 5 минут|5분당 최대 건수
每组文件上限|Max files per group|Fichiers par groupe|Dateien pro Gruppe|Файлов в группе|그룹당 최대 파일 수
Telegram 手动上传和同步共享额度，每个文件单独计数。每组上限设为 1 可关闭分组。|Uploads and sync share a budget. Each file counts. Set group size to 1 to disable grouping.|Envois et synchro partagent le quota. Chaque fichier compte. Réglez la taille à 1 pour envoyer séparément.|Uploads und Sync teilen das Limit. Jede Datei zählt. Gruppengröße 1 deaktiviert Gruppen.|Загрузки и синхронизация делят лимит. Каждый файл учитывается. Размер 1 отключает группы.|업로드와 동기화는 한도를 공유합니다. 파일별로 계산하며 그룹 크기 1은 개별 전송입니다.
同目录同类小文件可合并，每个不超过 32 MiB，每组不超过 64 MiB。|Same folder and type, up to 32 MiB per file and 64 MiB per group.|Même dossier et type, jusqu’à 32 MiB par fichier et 64 MiB par groupe.|Gleicher Ordner und Typ, bis 32 MiB pro Datei und 64 MiB pro Gruppe.|Одна папка и тип. До 32 МиБ на файл и 64 МиБ на группу.|같은 폴더와 유형만 묶습니다. 파일당 32 MiB, 그룹당 64 MiB 이하.
分组发送|Grouped|Groupé|Gruppe|Группа|그룹 전송
正在发送|Sending|Envoi|Wird gesendet|Отправка|전송 중
最早可发送|Next send in|Prochain envoi dans|Frühestens in|Можно отправить через|다음 전송까지
剩余额度|Remaining|Restant|Verfügbar|Осталось|남은 한도
Telegram 要求等待|Telegram wait|Délai Telegram|Telegram-Wartezeit|Ожидание Telegram|Telegram 대기 시간
发送已暂停|Sending suspended|Envois suspendus|Versand gestoppt|Отправка остановлена|전송 일시 중지
核对账号|Check account|Vérifier le compte|Konto prüfen|Проверить аккаунт|계정 확인
请在 Telegram 确认账号限制已解除，再恢复队列。|Check that Telegram has lifted the restriction before resuming.|Vérifiez la levée de la restriction dans Telegram avant de reprendre.|Erst fortfahren, wenn Telegram die Einschränkung aufgehoben hat.|Убедитесь, что Telegram снял ограничения, прежде чем продолжить.|Telegram에서 제한이 해제되었는지 확인한 후 재개하세요.
恢复队列|Resume queue|Reprendre|Fortsetzen|Возобновить|대기열 재개
设置频道头像|Set channel photo|Définir la photo du canal|Kanalbild festlegen|Задать фото канала|채널 사진 설정
清理旧版本|Remove old version|Supprimer la version précédente|Alte Version löschen|Удалить старую версию|이전 버전 삭제
图片|Image|Image|Bild|Изображение|이미지
视频|Video|Vidéo|Video|Видео|비디오
音频|Audio|Audio|Audio|Аудио|오디오
文件|File|Fichier|Datei|Файл|파일
压缩包|Archive|Archive|Archiv|Архив|압축 파일
`;
const dict = new Map(
  data
    .trim()
    .split("\n")
    .map((s) => {
      const cells = s.split("|");
      return [cells[0], cells];
    }),
);
const labels: Record<string, string> = {
  caption: "编辑描述",
  upload: "上传",
  download: "下载",
  create: "创建新频道",
  avatar: "设置频道头像",
  rename: "重命名",
  delete: "删除",
  leave: "退出频道",
  cleanup: "清理旧版本",
  rmdir: "删除",
  queued: "已加入队列",
  running: "进行中",
  waiting: "等待中",
  paused: "已暂停",
  review: "待核对",
  done: "已完成",
  cancelled: "已取消",
  failed: "失败",
  scanning: "扫描中",
  idle: "空闲",
  stopped: "已停止监视",
  binding: "等待频道绑定",
  m: "分钟",
  h: "小时",
  d: "天",
  image: "图片",
  audio: "音频",
  video: "视频",
  folder: "文件夹",
  sync: "自动同步",
  saved: "收藏夹",
  file: "文件",
  archive: "压缩包",
};
export function t(key: string) {
  const k = labels[key] || key;
  return dict.get(k)?.[codes.indexOf(lang.value)] || k;
}
