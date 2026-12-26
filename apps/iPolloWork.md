---
layout: app

permalink: /iPolloWork/
description: "Electron desktop shell for a bundled dsh runtime and external plugins"

icons:
  - iPolloWork/icons/1024x1024/ipollo.png

screenshots:
  - iPolloWork/screenshot.png

authors:
  - name: "Devin-AXIS"
    url: "https://github.com/Devin-AXIS"

links:
  - type: GitHub
    url: Devin-AXIS/iPolloWork
  - type: Download
    url: https://github.com/Devin-AXIS/iPolloWork/releases

desktop:
  Desktop Entry:
    Name: iPollo
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: ipollo
    StartupWMClass: iPollo
    X-AppImage-Version: 1.0.23
    Comment: Electron desktop shell for a bundled dsh runtime and external plugins
    MimeType: x-scheme-handler/dsh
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
    X-AppImage-Glibc-Required: GLIBC_2.32

electron: {"name":"@ipollo/desktop","description":"Electron desktop shell for a bundled dsh runtime and external plugins","version":"1.0.23","private":true,"license":"SEE LICENSE IN LICENSE","author":{"name":"iPolloWork contributors"},"type":"module","main":"lib/main.js","dependencies":{"electron-updater":"^6.8.9","semver":"^7.8.5","ws":"^8.21.3","@deepseek-ai/dsh-api-gateway":"0.2.3-alpha.2","@deepseek-ai/dsh-error":"0.2.3-alpha.2","@deepseek-ai/cordis":"4.2.0-alpha.1"},"productName":"iPollo","homepage":"https://ipollo.ai","dshDesktopAppId":"com.deepseek.harness","dshDesktopUpdateChannel":"nightly","dshBuildCommit":"c43f950213691daf5198bd059f6b8ab4376b685f","dshBuildDirty":false}
---
