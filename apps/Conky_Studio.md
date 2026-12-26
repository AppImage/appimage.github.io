---
layout: app

permalink: /Conky_Studio/
description: "Design Conky desktop HUDs with nodes"
license: "GPL-3.0-only"

icons:
  - Conky_Studio/icons/128x128/conky-studio.png
screenshots:
- https://raw.githubusercontent.com/bobbycomet/Conky-Studio/v1.1.3.1/screenshots/studio.png

authors:
  - name: "bobbycomet"
    url: "https://github.com/bobbycomet"

links:
  - type: GitHub
    url: bobbycomet/Conky-Studio
  - type: Download
    url: https://github.com/bobbycomet/Conky-Studio/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Conky Studio
    GenericName: Conky HUD Editor
    GenericName[ru]: Редактор HUD для Conky
    Comment: Visual node-based editor for building Conky + Lua/Cairo HUDs
    Comment[ru]: Визуальный редактор HUD для Conky и Lua/Cairo на основе узлов
    Exec: conky-studio %U
    Icon: conky-studio
    Terminal: false
    Categories: Utility
    Keywords: conky
    Keywords[ru]: conky
    MimeType: application/x-conkystudio-project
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

appdata:
  Type: desktop-application
  ID: io.github.bobbycomet.conkystudio
  Name:
    C: Conky Studio
  Summary:
    ru: Конструктор HUD для Conky на узлах
    C: Design Conky desktop HUDs with nodes
  Description:
    ru: >-
      <p>Conky Studio — визуальный редактор HUD для рабочего стола на Conky. На
            холсте вы соединяете узлы — источники данных, логику и оформление, — а
            Studio превращает схему в обычную тему Conky (conky.conf, render.lua,
            start.sh), которой сам Studio для работы уже не нужен.</p>
      <p>Живой предпросмотр запускает настоящий Conky и пересобирает тему прямо
            по ходу правки: что видите, то и получите.</p>
      <ul>
        <li>Редактор узлов: источники, логика и оформление, больше 98 встроенных узлов</li>
        <li>Расстановка элементов мышью и «Масштаб %» для всего HUD сразу</li>
        <li>Проекты на несколько окон и мониторов</li>
        <li>Переносимые проекты .cstudio вместе с картинками и шрифтами</li>
        <li>Мастер тем с заготовками «Простая», «Полная» и «Витрина»</li>
        <li>Менеджер тем: запуск, остановка, установка, копирование и экспорт, в том числе тем, сделанных без Studio</li>
        <li>Импорт готовых тем Conky в редактируемые схемы</li>
        <li>Каталоги тем и модулей от сообщества и инструмент, превращающий свой Lua-код в модуль</li>
      </ul>
  
      <p>Для работы нужен Conky с поддержкой Lua и Cairo. Conky Studio — независимый
            проект, он не связан с разработчиками Conky.</p>
    C: >-
      <p>Conky Studio is a visual editor for Conky desktop HUDs. You connect data
            sources, logic and visuals on a node canvas, and Studio turns the graph
            into an ordinary Conky theme (conky.conf, render.lua, start.sh) that runs
            without Studio.</p>
      <p>Live preview runs a real Conky process and rebuilds it as you edit, so
            what you see is what you ship.</p>
      <ul>
        <li>Node editor with sources, logic and visuals, and 98+ built-in nodes</li>
        <li>Position Stage to place elements by dragging, Scale % to resize a whole HUD</li>
        <li>Multi-window and multi-monitor projects</li>
        <li>Portable .cstudio projects with their assets and fonts</li>
        <li>Theme Wizard with Simple, Full and Showcase starting points</li>
        <li>Theme Manager to start, stop, install, duplicate and export themes, including ones made without Studio</li>
        <li>Importer that turns existing Conky themes into editable graphs</li>
        <li>Community theme and plugin catalogs, plus a tool to turn custom Lua into plugins</li>
      </ul>
  
      <p>Conky Studio needs Conky built with Lua and Cairo support. It is an
            independent project, not affiliated with the Conky project.</p>
  ProjectLicense: GPL-3.0-only
  Categories:
  - Utility
  - Graphics
  Keywords:
    C:
    - conky
    - hud
    - widget
    - theme
    - lua
    - cairo
  Url:
    homepage: https://github.com/bobbycomet/Conky-Studio
    bugtracker: https://github.com/bobbycomet/Conky-Studio/issues
    help: https://github.com/bobbycomet/Conky-Studio/wiki
  Launchable:
    desktop-id:
    - io.github.bobbycomet.conkystudio.desktop
  Provides:
    binaries:
    - conky-studio
  Screenshots:
  - default: true
    caption:
      ru: Редактор узлов
      C: The node editor
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/bobbycomet/Conky-Studio/v1.1.3.1/screenshots/studio.png
      lang: C
  - default: true
    caption:
      ru: Редактор узлов
      C: The node editor
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/bobbycomet/Conky-Studio/v1.1.3/screenshots/studio.png
      lang: C
  - default: true
    caption:
      ru: Редактор узлов
      C: The node editor
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/bobbycomet/Conky-Studio/v1.1.2.2/screenshots/studio.png
      lang: C
  - caption:
      ru: Живой предпросмотр в настоящем Conky
      C: Live preview runs a real Conky process
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/bobbycomet/Conky-Studio/v1.1.2.2/screenshots/live_preview.png
      lang: C
  - caption:
      ru: Менеджер тем
      C: The theme manager
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/bobbycomet/Conky-Studio/v1.1.2.2/screenshots/theme_manager.png
      lang: C
  - caption:
      ru: Тема-заготовка из мастера тем
      C: A starter theme from the Theme Wizard
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/bobbycomet/Conky-Studio/v1.1.2.2/screenshots/starter_theme_gamer.png
      lang: C
  Releases:
  - version: 1.1.3.1
    unix-timestamp: 1795910400
  - version: 1.1.3
    unix-timestamp: 1795910400
  - version: 1.1.2.3
    unix-timestamp: 1795824000
  - version: 1.1.2.2
    unix-timestamp: 1795824000
  - version: 1.1.2.1
    unix-timestamp: 1795824000
  - version: 1.1.2
    unix-timestamp: 1795564800
  - version: 1.1.1.2
    unix-timestamp: 1793750400
  - version: 1.1.1.1
    unix-timestamp: 1793232000
  ContentRating:
    oars-1.1: {}
---
