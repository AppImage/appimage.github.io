---
layout: app

permalink: /Gunwale/
description: "A lightweight, minimalist desktop web browser"
license: "MIT"

icons:
  - Gunwale/icons/128x128/gunwale.png

screenshots:
  - Gunwale/screenshot.png

authors:
  - name: "Hansolox80"
    url: "https://github.com/Hansolox80"

links:
  - type: GitHub
    url: Hansolox80/gunwale
  - type: Download
    url: https://github.com/Hansolox80/gunwale/releases

desktop:
  Desktop Entry:
    Version: 1.0
    Type: Application
    Name: Gunwale
    GenericName: Web Browser
    GenericName[pt_BR]: Navegador Web
    GenericName[fr]: Navigateur Web
    GenericName[ru]: Веб-браузер
    Comment: A lightweight, minimalist desktop web browser
    Comment[pt_BR]: Um navegador web leve e minimalista
    Comment[fr]: Un navigateur Web léger et minimaliste
    Comment[ru]: Лёгкий и минималистичный веб-браузер
    Keywords: web
    Exec: gunwale %U
    Icon: gunwale
    Terminal: false
    Categories: Network
    MimeType: text/html
    StartupNotify: true
    StartupWMClass: dev.gunwale.Browser
    Actions: new-window
    X-AppImage-Version: 1.0.0-beta.8
  Desktop Action new-window:
    Name: New Window
    Name[pt_BR]: Nova Janela
    Name[fr]: Nouvelle fenêtre
    Name[ru]: Новое окно
    Exec: gunwale
  Desktop Action new-private-window:
    Name: New Private Window
    Name[pt_BR]: Nova Janela Privativa
    Name[fr]: Nouvelle fenêtre privée
    Name[ru]: Новое приватное окно
    Exec: gunwale --private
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
    X-AppImage-Glibc-Required: GLIBC_2.39
    X-AppImage-Payload-License: MIT
---
