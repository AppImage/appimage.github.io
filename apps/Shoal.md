---
layout: app

permalink: /Shoal/
description: "Desktop app for managing Kubernetes clusters."
license: "LGPL-3.0"

icons:
  - Shoal/icons/1024x1024/shoal.png

screenshots:
  - Shoal/screenshot.png

authors:
  - name: "Dangalcan"
    url: "https://github.com/Dangalcan"

links:
  - type: GitHub
    url: Dangalcan/shoal
  - type: Download
    url: https://github.com/Dangalcan/shoal/releases

desktop:
  Desktop Entry:
    Name: Shoal
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: shoal
    StartupWMClass: shoal
    X-AppImage-Version: 0.9.3
    Comment: Desktop app for managing Kubernetes clusters.
    Keywords: kubernetes
    Categories: Development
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
    X-AppImage-Payload-License: LGPL-3.0

electron: {"name":"shoal","version":"0.9.3","description":"Desktop app for managing Kubernetes clusters.","desktopName":"shoal.desktop","main":"dist-electron/main.js","repository":{"type":"git","url":"git+https://github.com/Dangalcan/shoal.git"},"lint-staged":{"*.{js,jsx,ts,tsx}":["prettier --write","cross-env ESLINT_USE_FLAT_CONFIG=false eslint"],"*.{cjs,json,css,scss,md}":["prettier --write"]},"author":{"name":"Daniel Galván Cancio","email":"92941017+Dangalcan@users.noreply.github.com"},"license":"LGPL-3.0-or-later","engines":{"node":">=22.12"},"type":"commonjs","bugs":{"url":"https://github.com/Dangalcan/shoal/issues"},"homepage":"https://github.com/Dangalcan/shoal#readme","dependencies":{"adm-zip":"^0.6.1","better-sqlite3":"^13.1.1","electron-log":"^5.4.4","electron-updater":"^6.8.11","js-yaml":"^5.5.0","node-machine-id":"^1.1.12","node-pty":"^1.1.0","semver":"^7.8.6"}}
---
