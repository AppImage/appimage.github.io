---
layout: app

permalink: /Glitchless_Build/
description: "Build and playtest games with your coding agents."
license: "MIT"

icons:
  - Glitchless_Build/icons/128x128/glitchless-build.png

screenshots:
  - Glitchless_Build/screenshot.png

authors:
  - name: "glitchless-gg"
    url: "https://github.com/glitchless-gg"

links:
  - type: GitHub
    url: glitchless-gg/glitchless-build
  - type: Download
    url: https://github.com/glitchless-gg/glitchless-build/releases

desktop:
  Desktop Entry:
    Name: Glitchless Build
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: glitchless-build
    StartupWMClass: gg.glitchless.build
    X-AppImage-Version: 0.1.119
    Comment: Build and playtest games with your coding agents.
    MimeType: x-scheme-handler/glitchless-build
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

electron: {"name":"glitchless-build","version":"0.1.119","buildVersion":"0.1.119","t3codeCommitHash":"28c7e0ce828e","private":true,"packageManager":"pnpm@12.26.0","description":"Build and playtest games with your coding agents.","license":"MIT","homepage":"https://www.glitchless.gg","author":"Glitchless","main":"apps/desktop/dist-electron/boot.cjs","dependencies":{"@breezystack/lamejs":"1.2.7","@cursor/sdk":"1.5.5","@ff-labs/fff-node":"0.11.0","ffi-rs":"1.3.2","glitchless":"0.9.4","koffi":"3.3.6","node-pty":"^1.2.0-beta.15","onnxruntime-node":"1.31.1","playwright-core":"1.64.1","speech-rule-engine":"4.1.5","transcribe-cpp":"0.6.0","undici":"8.12.4","zod":"4.6.7","@clerk/electron-passkeys":"0.0.3","@crowecawcaw/xa11y":"0.15.4","@napi-rs/keyring":"^1.3.0","electron-webauthn":"1.3.1","@ff-labs/fff-bin-linux-x64-gnu":"0.11.0","@modelcontextprotocol/server":"2.4.0","glitchless-board":"0.1.0","glitchless-deck":"0.1.2","glitchless-mcp":"0.25.3","glitchless-ui":"0.1.0"},"glitchlessReleaseRepository":"glitchless-gg/glitchless-build"}
---
