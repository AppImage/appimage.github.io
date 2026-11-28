---
layout: app

permalink: /r3-code-releases/
description: "R3 Code is an unofficial fork based on the T3 Code source code. It is a desktop app for coding agents with project review, commands, and remote access."

icons:
  - r3-code-releases/icons/128x128/r3code.png

screenshots:
  - r3-code-releases/screenshot.png

authors:
  - name: "rohit3a"
    url: "https://github.com/rohit3a"

links:
  - type: GitHub
    url: rohit3a/r3-code-releases
  - type: Download
    url: https://github.com/rohit3a/r3-code-releases/releases

desktop:
  Desktop Entry:
    Name: R3 Code
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: r3code
    StartupWMClass: com.rohit3a.r3code
    X-AppImage-Version: 0.1.14-nightly.20261127.5359.r3.5
    Comment: R3 Code is an unofficial fork based on the T3 Code source code. It is a
      desktop app for coding agents with project review, commands, and remote access.
    MimeType: x-scheme-handler/r3code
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

electron: {"name":"r3code","version":"0.1.14-nightly.20261127.5359.r3.5","buildVersion":"0.1.14-nightly.20261127.5359.r3.5","t3codeCommitHash":"5e42860ec9b7","t3codeAppFlavor":"r3","private":true,"packageManager":"pnpm@12.14.0","description":"R3 Code is an unofficial fork based on the T3 Code source code. It is a desktop app for coding agents with project review, commands, and remote access.","license":"MIT","homepage":"https://github.com/rohit3a/t3code","author":"Rohit3A","main":"apps/desktop/dist-electron/boot.cjs","dependencies":{"@cursor/sdk":"1.5.0","@ff-labs/fff-node":"0.11.0","ffi-rs":"1.3.2","node-pty":"^1.2.0-beta.15","playwright-core":"1.64.1","transcribe-cpp":"0.4.1","undici":"8.12.4","zod":"^4.6.5","@clerk/electron-passkeys":"0.0.3","@crowecawcaw/xa11y":"0.15.4","@napi-rs/keyring":"^1.3.0","electron-webauthn":"1.3.1","@ff-labs/fff-bin-linux-x64-gnu":"0.11.0","@ff-labs/fff-bin-linux-x64-musl":"0.11.0"}}
---
