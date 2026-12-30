---
layout: app

permalink: /WhatsDesk/
description: "Unofficial desktop client for WhatsApp Web"
license: "MIT"

icons:
  - WhatsDesk/icons/1024x1024/whatsdesk.png
screenshots:
- https://raw.githubusercontent.com/ramoncardena/whatsdesk/main/screenshots/main.png

authors:
  - name: "ramoncardena"
    url: "https://github.com/ramoncardena"

links:
  - type: GitHub
    url: ramoncardena/whatsdesk
  - type: Download
    url: https://github.com/ramoncardena/whatsdesk/releases

desktop:
  Desktop Entry:
    Name: WhatsDesk
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: whatsdesk
    StartupWMClass: WhatsDesk
    X-AppImage-Version: 2.2.1
    Comment: Unofficial desktop client for WhatsApp Web on Linux, with privacy features
    Categories: Network
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|ramoncardena|whatsdesk|latest|WhatsDesk-*.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.25
    X-AppImage-Payload-License: MIT

appdata:
  Type: desktop-application
  ID: com.ramoncardena.whatsdesk
  Name:
    C: WhatsDesk
  Summary:
    C: Unofficial desktop client for WhatsApp Web
  Description:
    C: >-
      <p>WhatsDesk runs WhatsApp Web in its own window, separate from your browser tabs, with the
            features the web version is missing on Linux.</p>
      <ul>
        <li>Minimizes to the system tray and keeps running in the background</li>
        <li>Native desktop notifications and an unread badge on the window and tray icon</li>
        <li>Privacy &quot;Boss Mode&quot;: blur the window instantly with Ctrl+Shift+B</li>
        <li>Chromium sandbox and context isolation enabled, no Node integration for web content</li>
      </ul>
  
      <p>WhatsDesk is not affiliated with, endorsed by, or connected to WhatsApp or Meta.
            WhatsApp is a trademark of WhatsApp LLC.</p>
  ProjectLicense: MIT
  Url:
    homepage: https://github.com/ramoncardena/whatsdesk
    bugtracker: https://github.com/ramoncardena/whatsdesk/issues
  Launchable:
    desktop-id:
    - whatsdesk.desktop
  Screenshots:
  - default: true
    caption:
      C: Main window with a chat open (demo content)
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/ramoncardena/whatsdesk/main/screenshots/main.png
      lang: C
  - caption:
      C: Logging in on first launch
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/ramoncardena/whatsdesk/main/screenshots/login.png
      lang: C
  Releases:
  - version: 2.2.1
    unix-timestamp: 1793577600
  - version: 2.2.0
    unix-timestamp: 1793577600
  - version: 2.1.1
    unix-timestamp: 1792972800
  - version: 2.1.0
    unix-timestamp: 1792972800
  - version: 2.0.0
    unix-timestamp: 1768176000
  ContentRating:
    oars-1.1:
      social-chat: intense
      social-audio: intense
      social-contacts: intense

electron: {"name":"whatsdesk","productName":"WhatsDesk","version":"2.2.1","description":"Unofficial desktop client for WhatsApp Web on Linux, with privacy features","main":"main.js","author":"Ramon Cardena <info@ramoncardena.com>","license":"MIT","type":"commonjs"}
---
