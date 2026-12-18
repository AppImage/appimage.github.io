---
layout: app

permalink: /GenOffice/
description: "Unified GenOffice shell: one app hosting the docs and sheets modules behind a home/launcher window"
license: "Apache-2.0"

icons:
  - GenOffice/icons/128x128/genoffice.png

screenshots:
  - GenOffice/screenshot.png

authors:
  - name: "genspark-ai"
    url: "https://github.com/genspark-ai"

links:
  - type: GitHub
    url: genspark-ai/genoffice
  - type: Download
    url: https://github.com/genspark-ai/genoffice/releases

desktop:
  Desktop Entry:
    Name: GenOffice
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: genoffice
    StartupWMClass: genoffice
    X-AppImage-Version: 0.14.625
    Comment: 'Unified GenOffice shell: one app hosting the docs and sheets modules behind
      a home/launcher window'
    MimeType: application/vnd.openxmlformats-officedocument.wordprocessingml.document
    Categories: Office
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
    X-AppImage-Glibc-Required: GLIBC_2.34
    X-AppImage-Payload-License: Apache-2.0

electron: {"name":"@genoffice/shell","productName":"GenOffice","version":"0.14.625","license":"Apache-2.0","homepage":"https://github.com/genspark-ai/genoffice","private":true,"description":"Unified GenOffice shell: one app hosting the docs and sheets modules behind a home/launcher window","main":"out/main/index.js","desktopName":"genoffice.desktop","author":"GenOffice","genofficeAnalytics":{"measurementId":"G-Q9E1SCQ2BQ","apiSecret":"QeMdnKmmQIa_zeumUfK9lA"},"genofficeGskApp":{"id":"gapp_c5e78ba2c71727462311e7cdbbc336be"}}
---
