---
layout: app

permalink: /Testaccino/
description: "Testaccino - Automation Step Recorder & Playwright Runner IDE"

icons:
  - Testaccino/icons/1024x1024/testaccino.png

screenshots:
  - Testaccino/screenshot.png

authors:
  - name: "yaytaopik"
    url: "https://github.com/yaytaopik"

links:
  - type: GitHub
    url: yaytaopik/testaccino
  - type: Download
    url: https://github.com/yaytaopik/testaccino/releases

desktop:
  Desktop Entry:
    Name: Testaccino
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: testaccino
    StartupWMClass: Testaccino
    X-AppImage-Version: 1.2.0
    Comment: Testaccino - Automation Step Recorder & Playwright Runner IDE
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
    X-AppImage-Glibc-Required: GLIBC_2.25

electron: {"name":"testaccino","version":"1.2.0","description":"Testaccino - Automation Step Recorder & Playwright Runner IDE","main":"packages/desktop/dist/main/index.js","workspaces":["packages/*"],"author":{"name":"Yayang Taopik","email":"support@testaccino.com"},"publisher":"Appyeay","homepage":"https://testaccino.com","license":"ISC","type":"commonjs","dependencies":{"@medv/finder":"^4.0.2","@testaccino/shared":"file:packages/shared","lucide-react":"^1.62.0","playwright":"^1.64.1","react":"^19.3.1","react-dom":"^19.3.1","ws":"^8.22.0","zustand":"^5.0.16"}}
---
