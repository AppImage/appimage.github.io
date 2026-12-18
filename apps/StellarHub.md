---
layout: app

permalink: /StellarHub/
description: "Monitor, clean and test your computer"
license: "GPL-3.0"

icons:
  - StellarHub/icons/256x256/stellarhub.png

screenshots:
  - StellarHub/screenshot.png

authors:
  - name: "estebanarosemena"
    url: "https://github.com/estebanarosemena"

links:
  - type: GitHub
    url: estebanarosemena/StellarHub
  - type: Download
    url: https://github.com/estebanarosemena/StellarHub/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: StellarHub
    GenericName: PC hub
    Comment: Monitor, clean and test your computer
    Comment[es]: Supervisa, limpia y prueba tu ordenador
    Comment[fr]: Surveillez, nettoyez et testez votre ordinateur
    Comment[it]: Monitora, pulisci e prova il tuo computer
    Comment[pt]: Monitorize, limpe e teste o seu computador
    Comment[ru]: Мониторинг, очистка и проверка компьютера
    Comment[uk]: Моніторинг, очищення та перевірка комп'ютера
    Comment[ja]: PC の監視、クリーンアップ、テスト
    Comment[zh_CN]: 监控、清理和测试你的电脑
    Exec: stellarhub
    Icon: stellarhub
    Terminal: false
    Categories: System
    Keywords: monitor
    StartupNotify: true
    StartupWMClass: StellarHub
  AppImageHub:
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.35
    X-AppImage-Payload-License: GPL-3.0
---
