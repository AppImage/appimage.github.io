---
layout: app

permalink: /K2_Code/
description: "K2 Code is an open-source desktop app for coding agents. Work with your existing agent subscriptions, review code changes, and run commands in your projects. Connect from desktop, web, or mobile to continue working remotely."
license: "MIT"

icons:
  - K2_Code/icons/128x128/k2code.png

screenshots:
  - K2_Code/screenshot.png

authors:
  - name: "manju342r"
    url: "https://github.com/manju342r"

links:
  - type: GitHub
    url: manju342r/k2-code
  - type: Download
    url: https://github.com/manju342r/k2-code/releases

desktop:
  Desktop Entry:
    Name: K2 Code (Beta)
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: k2code
    StartupWMClass: com.t3tools.K2Code
    X-AppImage-Version: 0.1.1
    Comment: K2 Code is an open-source desktop app for coding agents. Work with your
      existing agent subscriptions, review code changes, and run commands in your projects.
      Connect from desktop, web, or mobile to continue working remotely.
    MimeType: x-scheme-handler/k2code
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
    X-AppImage-Glibc-Required: GLIBC_2.39
    X-AppImage-Payload-License: MIT

electron: {"name":"k2code","version":"0.1.1","buildVersion":"0.1.1","k2codeCommitHash":"a7985c6146e8","private":true,"packageManager":"pnpm@12.26.0","description":"K2 Code is an open-source desktop app for coding agents. Work with your existing agent subscriptions, review code changes, and run commands in your projects. Connect from desktop, web, or mobile to continue working remotely.","license":"MIT","homepage":"https://github.com/manju342r/k2-code","author":"K2 Code","main":"apps/desktop/dist-electron/boot.cjs","dependencies":{"@breezystack/lamejs":"1.2.7","@cursor/sdk":"1.5.5","@ff-labs/fff-node":"0.11.0","ffi-rs":"1.3.2","koffi":"3.3.6","node-pty":"^1.2.0-beta.15","onnxruntime-node":"1.31.1","playwright-core":"1.64.1","speech-rule-engine":"4.1.5","transcribe-cpp":"0.6.0","undici":"8.12.4","zod":"^4.6.5","@clerk/electron-passkeys":"0.0.3","@crowecawcaw/xa11y":"0.15.4","@napi-rs/keyring":"^1.3.0","electron-webauthn":"1.3.1","@ff-labs/fff-bin-linux-x64-gnu":"0.11.0"}}
---
