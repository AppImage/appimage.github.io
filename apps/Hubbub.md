---
layout: app

permalink: /Hubbub/
description: "A Mattermost-style desktop app for Nextcloud: chat, calls, mail, calendar, tasks, notes and files"
license: "Apache-2.0"

icons:
  - Hubbub/icons/128x128/hubbub.png

screenshots:
  - Hubbub/screenshot.png

authors:
  - name: "tobberydberg"
    url: "https://github.com/tobberydberg"

links:
  - type: GitHub
    url: tobberydberg/hubbub
  - type: Download
    url: https://github.com/tobberydberg/hubbub/releases

desktop:
  Desktop Entry:
    Name: Hubbub
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: hubbub
    StartupWMClass: io.github.tobberydberg.hubbub
    X-AppImage-Version: 0.18.0
    Comment: 'A Mattermost-style desktop app for Nextcloud: chat, calls, mail, calendar,
      tasks, notes and files'
    MimeType: x-scheme-handler/hubbub
    Categories: Network
  AppImageHub:
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: dynamic
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.25
    X-AppImage-Payload-License: Apache-2.0

electron: {"name":"hubbub-desktop","productName":"Hubbub","version":"0.18.0","description":"A Mattermost-style desktop app for Nextcloud: chat, calls, mail, calendar, tasks, notes and files","main":"./out/main/index.js","desktopName":"io.github.tobberydberg.hubbub.desktop","author":"Tobias Rydberg","license":"Apache-2.0","homepage":"https://github.com/tobberydberg/hubbub","repository":{"type":"git","url":"https://github.com/tobberydberg/hubbub.git"},"private":true,"dependencies":{"electron-updater":"^6.8.11","html-to-text":"10.0.1","imapflow":"2.12.2","mailparser":"3.14.3","node-forge":"1.4.4","nodemailer":"10.5.0","openpgp":"6.3.2","sanitize-html":"2.18.2"},"engines":{"node":">=22.12.0"},"overrides":{"tar":"^8.1.0"}}
---
