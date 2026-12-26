---
layout: app

permalink: /Werk/
description: "n8n Werk, a coding agent for your repositories"
license: "Apache-2.0"

icons:
  - Werk/icons/1024x1024/n8n-werk.png

screenshots:
  - Werk/screenshot.png

authors:
  - name: "n8n-io"
    url: "https://github.com/n8n-io"

links:
  - type: GitHub
    url: n8n-io/werk
  - type: Download
    url: https://github.com/n8n-io/werk/releases

desktop:
  Desktop Entry:
    Name: n8n Werk
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: n8n-werk
    StartupWMClass: n8n-werk
    X-AppImage-Version: 0.1.98
    Comment: n8n Werk, a coding agent for your repositories
    MimeType: x-scheme-handler/werk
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
    X-AppImage-Payload-License: Apache-2.0

electron: {"name":"@n8n-werk/desktop","version":"0.1.98","private":true,"description":"n8n Werk, a coding agent for your repositories","author":"n8n-labs","main":"./out/main/index.js","dependencies":{"@vscode/ripgrep":"^1.18.0","electron-updater":"^6.8.11","embedded-postgres":"17.12.0-beta.19","node-pty":"^1.1.0","playwright-core":"^1.66.0","sharp":"^0.35.6"},"desktopName":"n8n-werk.desktop","productName":"n8n Werk"}
---
