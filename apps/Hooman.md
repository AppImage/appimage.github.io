---
layout: app

permalink: /Hooman/
description: "Hooman desktop app"
license: "MIT"

icons:
  - Hooman/icons/256x256/hooman-desktop.png

screenshots:
  - Hooman/screenshot.png

authors:
  - name: "vaibhavpandeyvpz"
    url: "https://github.com/vaibhavpandeyvpz"

links:
  - type: GitHub
    url: vaibhavpandeyvpz/hooman
  - type: Download
    url: https://github.com/vaibhavpandeyvpz/hooman/releases

desktop:
  Desktop Entry:
    Name: Hooman
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: hooman-desktop
    StartupWMClass: Hooman
    X-AppImage-Version: 1.80.0
    Comment: Hooman desktop app
    Categories: Development
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|vaibhavpandeyvpz|hooman|latest|hoomanjs-desktop-*-x86_64.AppImage.zsync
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
    X-AppImage-Payload-License: MIT

electron: {"name":"hooman-desktop","version":"1.80.0","description":"Hooman desktop app","homepage":"https://vaibhavpandey.com/hooman/","author":{"name":"Vaibhav Pandey","email":"contact@vaibhavpandey.com"},"license":"MIT","private":true,"type":"module","main":"dist/main/main.js","dependencies":{"@xterm/addon-fit":"^0.11.0","@xterm/addon-search":"^0.16.0","@xterm/xterm":"^6.0.0","node-pty":"^1.1.0","zod":"^4.6.7"}}
---
