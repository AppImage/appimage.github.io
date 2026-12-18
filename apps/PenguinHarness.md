---
layout: app

permalink: /PenguinHarness/
description: "PenguinHarness desktop app: Electron shell running @prismshadow/penguin-server as a utilityProcess, window on http://localhost (same-origin HTTP/SSE; the only IPC is the window-controls bridge)."
license: "Apache-2.0"

icons:
  - PenguinHarness/icons/128x128/penguin-harness.png

screenshots:
  - PenguinHarness/screenshot.png

authors:
  - name: "Prism-Shadow"
    url: "https://github.com/Prism-Shadow"

links:
  - type: GitHub
    url: Prism-Shadow/penguin-harness
  - type: Download
    url: https://github.com/Prism-Shadow/penguin-harness/releases

desktop:
  Desktop Entry:
    Name: PenguinHarness
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: penguin-harness
    StartupWMClass: PenguinHarness
    X-AppImage-Version: 0.2.22
    Comment: 'PenguinHarness desktop app: Electron shell running @prismshadow/penguin-server
      as a utilityProcess, window on http://localhost (same-origin HTTP/SSE'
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
    X-AppImage-Glibc-Required: GLIBC_2.28
    X-AppImage-Payload-License: Apache-2.0
---
