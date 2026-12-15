---
layout: app

permalink: /EnsoCode/
description: "EnsoCode - Electron Multi-Window Scaffold"
license: "AGPL-3.0"

icons:
  - EnsoCode/icons/128x128/enso-code.png

screenshots:
  - EnsoCode/screenshot.png

authors:
  - name: "J3n5en"
    url: "https://github.com/J3n5en"

links:
  - type: GitHub
    url: J3n5en/EnsoCode
  - type: Download
    url: https://github.com/J3n5en/EnsoCode/releases

desktop:
  Desktop Entry:
    Name: EnsoCode
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: enso-code
    StartupWMClass: EnsoCode
    X-AppImage-Version: 0.3.15
    Comment: EnsoCode - Electron Multi-Window Scaffold
    MimeType: x-scheme-handler/enso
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
    X-AppImage-Payload-License: AGPL-3.0

electron: {"name":"enso-code","version":"0.3.15","description":"EnsoCode - Electron Multi-Window Scaffold","main":"./out/main/index.js","bin":{"enso":"./scripts/enso-cli.mjs"},"author":{"name":"EnsoAI Team","email":"i@j3.do"},"license":"AGPL-3.0-only","type":"module","packageManager":"pnpm@10.26.2","dependencies":{"@bufbuild/protobuf":"^2.14.0","@earendil-works/pi-agent-core":"1.6.0","@earendil-works/pi-ai":"1.6.0","@earendil-works/pi-coding-agent":"1.6.0","@earendil-works/pi-mcp":"1.6.0","@earendil-works/pi-tui":"1.6.0","@electron-toolkit/utils":"^4.0.0","@modelcontextprotocol/sdk":"^1.32.2","@mozilla/readability":"^0.6.0","@rahularya01/pi-cursor":"1.4.39","@vscode/ripgrep":"1.17.0","better-sqlite3":"^13.0.3","electron-updater":"^6.8.11","koffi":"^3.3.1","level":"^10.0.0","linkedom":"^0.18.13","node-datachannel":"^0.33.2","node-pty":"^1.1.0","quickjs-wasi":"3.6.0","smol-toml":"^1.9.1","turndown":"^7.2.4","tweetnacl":"^1.0.3","typebox":"1.3.27","undici":"^8.12.4","web-push":"^3.6.7","yaml":"^2.9.0"},"engines":{"node":">=22"},"pnpm":{"onlyBuiltDependencies":["@google/genai","@vscode/ripgrep","classic-level","electron","electron-winstaller","esbuild","node-pty","protobufjs","workerd"],"ignoredBuiltDependencies":["better-sqlite3"],"patchedDependencies":{"@earendil-works/pi-ai@1.6.0":"patches/@earendil-works__pi-ai@1.6.0.patch","@rahularya01/pi-cursor@1.4.39":"patches/@rahularya01__pi-cursor@1.4.39.patch","@earendil-works/pi-coding-agent@1.6.0":"patches/@earendil-works__pi-coding-agent@1.6.0.patch","electron-vite@5.0.0":"patches/electron-vite@5.0.0.patch"}}}
---
