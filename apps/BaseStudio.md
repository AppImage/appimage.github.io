---
layout: app

permalink: /BaseStudio/
description: "A local desktop viewer and editor for Obsidian Bases and Markdown vaults"

icons:
  - BaseStudio/icons/1024x1024/BaseStudio.png

screenshots:
  - BaseStudio/screenshot.png

authors:
  - name: "gabrielbacha"
    url: "https://github.com/gabrielbacha"

links:
  - type: GitHub
    url: gabrielbacha/BaseStudio-releases
  - type: Download
    url: https://github.com/gabrielbacha/BaseStudio-releases/releases

desktop:
  Desktop Entry:
    Name: BaseStudio
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: BaseStudio
    StartupWMClass: BaseStudio
    X-AppImage-Version: 1.0.3
    Comment: A local desktop viewer and editor for Obsidian Bases and Markdown vaults
    MimeType: x-scheme-handler/basestudio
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
    X-AppImage-Glibc-Required: GLIBC_2.34

electron: {"name":"@basestudio/desktop","productName":"BaseStudio","version":"1.0.3","description":"A local desktop viewer and editor for Obsidian Bases and Markdown vaults","main":"out/main/index.js","private":true,"type":"commonjs","engines":{"node":">=26 <27"},"appConfig":{"appId":"com.gabrielbacha.basestudio","protocol":"basestudio","storageNamespace":"basestudio","destinations":{"repository":"https://github.com/gabrielbacha/BaseStudio-releases","documentation":"https://basestudio.dev/docs/","license":"https://basestudio.dev/docs/reference/license/","support":"https://basestudio.dev/docs/reference/support/","privacy":"https://basestudio.dev/docs/reference/privacy/","upgrade":"https://buy.polar.sh/polar_cl_A7YEHlM1CbSMPNveohqrtmVJ3oCLh62ALU2N24RPfPD"},"supportEmail":"support@basestudio.dev","crashReportDsn":"https://0b47c3ef21cb5ebf5ebbac8c4037abec@o4510359443865600.ingest.us.sentry.io/4512335608348672"},"author":{"name":"Imperfect Labs LLC","email":"support@basestudio.dev"},"license":"UNLICENSED","repository":{"type":"git","url":"https://github.com/gabrielbacha/BaseStudio-Electron.git"},"publish":{"provider":"github","owner":"gabrielbacha","repo":"BaseStudio-releases","releaseType":"release"},"dependencies":{"@fontsource-variable/inter":"5.3.0","@gabrielbacha/bases-contract":"workspace:*","@modelcontextprotocol/server":"2.4.0","@workspace/bases-query":"workspace:*","@workspace/bases-records":"workspace:*","@workspace/studio-core":"workspace:*","@workspace/studio-ui":"workspace:*","better-sqlite3":"^13.2.0","electron-log":"^5.4.4","electron-store":"^12.0.0","electron-updater":"^6.8.11","yaml":"catalog:","zod":"catalog:"}}
---
