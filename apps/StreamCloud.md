---
layout: app

permalink: /StreamCloud/
description: "StreamCloud is an unofficial Xbox Remote Play and Cloud Gaming client"
license: "MIT"

icons:
  - StreamCloud/icons/256x256/streamcloud-desktop-v3.png

screenshots:
  - StreamCloud/screenshot.png

authors:
  - name: "RepGraphics"
    url: "https://github.com/RepGraphics"

links:
  - type: GitHub
    url: RepGraphics/streamcloud
  - type: Download
    url: https://github.com/RepGraphics/streamcloud/releases

desktop:
  Desktop Entry:
    Name: StreamCloud
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: streamcloud-desktop-v3
    StartupWMClass: StreamCloud
    X-AppImage-Version: 3.0.0-alpha.13
    Comment: StreamCloud is an unofficial Xbox Remote Play and Cloud Gaming client
    Categories: Game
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
    X-AppImage-Payload-License: MIT

electron: {"private":true,"name":"streamcloud-desktop-v3","description":"StreamCloud is an unofficial Xbox Remote Play and Cloud Gaming client","version":"3.0.0-alpha.13","author":"RepGraphics <69086745+RepGraphics@users.noreply.github.com>","type":"module","main":"app/main.js","repository":{"type":"git","url":"git+https://github.com/RepGraphics/streamcloud.git"},"dependencies":{"@tanstack/react-query":"^5.100.11","@trpc/client":"^11.17.0","@trpc/server":"^11.17.0","@trpc/tanstack-react-query":"^11.18.0","electron-serve":"^3.0.0","electron-store":"^12.0.0","lucide-react":"^1.71.0","react-qr-code":"^2.2.0"}}
---
