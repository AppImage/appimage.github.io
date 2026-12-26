---
layout: app

permalink: /DustPan/
description: "Clean, speed up and look after your Linux system"
license: "GPL-3.0-or-later"

icons:
  - DustPan/icons/128x128/io.github.adam_bouafia.DustPan.png
screenshots:
- https://raw.githubusercontent.com/adam-bouafia/dustpan/main/docs/screenshots/01-health.png

authors:
  - name: "adam-bouafia"
    url: "https://github.com/adam-bouafia"

links:
  - type: GitHub
    url: adam-bouafia/dustpan
  - type: Download
    url: https://github.com/adam-bouafia/dustpan/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: DustPan
    GenericName: System Cleaner
    Comment: Clean junk, browsers, startup apps, updates, disk space and more
    GenericName[cs]: Čistič systému
    GenericName[de]: Systembereinigung
    GenericName[es]: Limpiador del sistema
    GenericName[fr]: Nettoyeur système
    GenericName[id]: Pembersih Sistem
    GenericName[it]: Pulizia di sistema
    GenericName[ja]: システムクリーナー
    GenericName[ko]: 시스템 정리 도구
    GenericName[nl]: Systeemopschoner
    GenericName[pl]: Czyszczenie systemu
    GenericName[pt_BR]: Limpador do sistema
    GenericName[ru]: Очистка системы
    GenericName[sv]: Systemrensare
    GenericName[tr]: Sistem Temizleyici
    GenericName[uk]: Очищення системи
    GenericName[zh_CN]: 系统清理工具
    Comment[cs]: Vyčistí zbytečné soubory, prohlížeče, aplikace po spuštění, aktualizace,
      místo na disku a další
    Comment[de]: Bereinigt Datenmüll, Browser, Autostart-Apps, Aktualisierungen, Speicherplatz
      und mehr
    Comment[es]: Limpia archivos basura, navegadores, aplicaciones de inicio, actualizaciones,
      espacio en disco y más
    Comment[fr]: Nettoie les fichiers inutiles, les navigateurs, le démarrage, les mises
      à jour, l'espace disque et plus
    Comment[id]: Bersihkan sampah, peramban, aplikasi mulai otomatis, pembaruan, ruang
      disk, dan lainnya
    Comment[it]: Pulisce file inutili, browser, app all'avvio, aggiornamenti, spazio
      su disco e altro
    Comment[ja]: 不要ファイル、ブラウザー、スタートアップ、アップデート、ディスク容量などをクリーン
    Comment[ko]: 불필요한 파일, 브라우저, 시작 프로그램, 업데이트, 디스크 공간 등을 정리
    Comment[nl]: Schoon overbodige bestanden, browsers, opstart-apps, updates, schijfruimte
      en meer op
    Comment[pl]: Czyści zbędne pliki, przeglądarki, autostart, aktualizacje, miejsce
      na dysku i więcej
    Comment[pt_BR]: Limpe arquivos inúteis, navegadores, apps de inicialização, atualizações,
      espaço em disco e mais
    Comment[ru]: Очищает мусор, браузеры, автозапуск, обновления, место на диске и многое
      другое
    Comment[sv]: Rensa skräp, webbläsare, uppstartsappar, uppdateringar, diskutrymme
      och mer
    Comment[tr]: Gereksiz dosyaları, tarayıcıları, başlangıç uygulamalarını, güncellemeleri,
      disk alanını ve daha fazlasını temizler
    Comment[uk]: Очищує сміття, браузери, автозапуск, оновлення, місце на диску та інше
    Comment[zh_CN]: 清理垃圾文件、浏览器、启动项、更新、磁盘空间等
    Exec: dustpan
    Icon: io.github.adam_bouafia.DustPan
    Terminal: false
    Categories: System
    Keywords: cleaner
    StartupNotify: true
    StartupWMClass: io.github.adam_bouafia.DustPan
    Actions: quick-clean
    X-AppImage-Name: DustPan
    X-AppImage-Version: 0.1.2
    X-AppImage-Arch: x86_64
  Desktop Action quick-clean:
    Name: Quick clean
    Exec: dustpan clean
  Desktop Action empty-trash:
    Name: Empty the trash
    Exec: dustpan clean --only system.trash
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|adam-bouafia|dustpan|latest|*x86_64.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: bundled
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: true
    X-AppImage-Payload-License: GPL-3.0

appdata:
  Type: desktop-application
  ID: io.github.adam_bouafia.DustPan
  Name:
    C: DustPan
  Summary:
    C: Clean, speed up and look after your Linux system
  Description:
    C: >-
      <p>DustPan is an all-in-one maintenance app for the Linux desktop. It finds junk files,
            cleans browsers, manages startup apps, keeps software up to date and helps you find
            what fills your disk, in one window.</p>
      <ul>
        <li>Health Check: one score for junk, privacy, updates, issues, startup and free space</li>
        <li>Custom Clean: system caches, logs, the trash, 11 browsers, Electron apps and developer caches</li>
        <li>Fix issues: broken launchers, dead links, stale file associations, leftover app data</li>
        <li>Startup: login apps, user and system services, cron jobs and boot time</li>
        <li>Performance: put background apps to sleep and wake them again</li>
        <li>Software Updater for system packages, Flatpak, Snap and firmware</li>
        <li>Uninstaller with leftover search</li>
        <li>Disk Analyzer and Duplicate Finder</li>
        <li>Drive Wiper, snapshot manager and system information with drive health</li>
        <li>Scheduled and automatic cleaning</li>
      </ul>
  
      <p>Items that change system files ask for your password once per run, through polkit.</p>
  ProjectLicense: GPL-3.0-or-later
  Categories:
  - System
  - Utility
  Keywords:
    C:
    - cleaner
    - junk
    - privacy
    - uninstall
    - duplicates
  Url:
    homepage: https://github.com/adam-bouafia/dustpan
    bugtracker: https://github.com/adam-bouafia/dustpan/issues
    help: https://github.com/adam-bouafia/dustpan/tree/main/docs
    donation: https://paypal.me/AdamBouafia
  Launchable:
    desktop-id:
    - io.github.adam_bouafia.DustPan.desktop
  Provides:
    binaries:
    - dustpan
  Screenshots:
  - default: true
    caption:
      C: 'Health Check: one score and the problems behind it'
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/adam-bouafia/dustpan/main/docs/screenshots/01-health.png
      lang: C
  - caption:
      C: 'Custom Clean: pick what to clean, with sizes'
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/adam-bouafia/dustpan/main/docs/screenshots/02-custom-clean.png
      lang: C
  - caption:
      C: 'Fix Issues: broken launchers, dead links and login apps'
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/adam-bouafia/dustpan/main/docs/screenshots/03-fix-issues.png
      lang: C
  - caption:
      C: Updates for system packages and firmware
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/adam-bouafia/dustpan/main/docs/screenshots/04-updates.png
      lang: C
  - caption:
      C: 'Duplicates: keep one copy, move the rest to the trash'
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/adam-bouafia/dustpan/main/docs/screenshots/05-duplicates.png
      lang: C
  - caption:
      C: 'Settings: exclusions and cookies to keep'
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/adam-bouafia/dustpan/main/docs/screenshots/06-settings.png
      lang: C
  - caption:
      C: Health Check in the dark style
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/adam-bouafia/dustpan/main/docs/screenshots/07-health-dark.png
      lang: C
  Releases:
  - version: 0.1.2
    unix-timestamp: 1798156800
    description:
      C: >-
        <p>A manual page: man dustpan describes every command line option.</p>
  - version: 0.1.1
    unix-timestamp: 1798070400
    description:
      C: >-
        <p>Fixes and packaging:</p>
  
        <ul>
          <li>Startup no longer lists login apps meant for another desktop</li>
          <li>The AppImage carries GTK 4 and libadwaita and runs on any distribution</li>
          <li>Ubuntu PPA builds for arm64</li>
        </ul>
  - version: 0.1.0
    unix-timestamp: 1798070400
    description:
      C: >-
        <p>First release, with:</p>
  
        <ul>
          <li>A Health Check with one score and a one-click fix</li>
          <li>Custom Clean for system junk, 11 browsers, Electron apps and developer caches</li>
          <li>Fix Issues, Startup, Performance, Updates and an Uninstaller</li>
          <li>Disk Usage, Duplicates, a Drive Wiper, Snapshots and System Info</li>
          <li>Scheduled and automatic cleaning, a command line and 17 languages</li>
        </ul>
  ContentRating:
    oars-1.1: {}
---
