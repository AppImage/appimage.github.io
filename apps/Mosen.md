---
layout: app

permalink: /Mosen/
license: "Apache-2.0"

icons:
  - Mosen/icons/1024x1024/mosen.png

screenshots:
  - Mosen/screenshot.png

authors:
  - name: "basionwang-bot"
    url: "https://github.com/basionwang-bot"

links:
  - type: GitHub
    url: basionwang-bot/mosen
  - type: Download
    url: https://github.com/basionwang-bot/mosen/releases

desktop:
  Desktop Entry:
    Name: Mosen
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: mosen
    StartupWMClass: Mosen
    X-AppImage-Version: 0.10.6
    MimeType: x-scheme-handler/mosen
    Categories: Utility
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

electron: {"name":"mosen","productName":"Mosen","version":"0.10.6","author":{"name":"Mosen"},"license":"Apache-2.0","type":"module","main":"dist/main.js","dependencies":{"@mosen/contracts":"workspace:*","@mosen/logging":"workspace:*","@sentry/electron":"8.3.0","electron-updater":"6.8.12","koffi":"3.3.7"}}
---
