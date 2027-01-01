---
layout: app

permalink: /Dory/
description: "Dory desktop application"
license: "Apache-2.0"

icons:
  - Dory/icons/512x512/dory.png

screenshots:
  - Dory/screenshot.png

authors:
  - name: "dorylab"
    url: "https://github.com/dorylab"

links:
  - type: GitHub
    url: dorylab/dory
  - type: Download
    url: https://github.com/dorylab/dory/releases

desktop:
  Desktop Entry:
    Name: Dory
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: dory
    StartupWMClass: dory
    X-AppImage-Version: 0.44.0
    Comment: Dory desktop application
    MimeType: x-scheme-handler/dory
    Categories: Development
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
    X-AppImage-Glibc-Required: GLIBC_2.34
    X-AppImage-Payload-License: Apache-2.0

electron: {"name":"dory","version":"0.44.0","private":true,"description":"Dory desktop application","author":"Dory","homepage":"https://getdory.dev","repository":{"type":"git","url":"https://github.com/dorylab/dory.git"},"type":"module","dependencies":{"dotenv":"^17.4.1","electron-log":"^5.4.3","electron-store":"^11.0.2","electron-updater":"^6.8.11","fast-xml-parser":"^5.12.1"},"main":"dist-electron/main.js","productName":"Dory","doryDistribution":"stable","doryElectronAppId":"com.dory.app","doryProtocolScheme":"dory","desktopName":"dory.desktop"}
---
