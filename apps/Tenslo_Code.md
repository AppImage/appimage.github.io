---
layout: app

permalink: /Tenslo_Code/
description: "Tenslo Code: a desktop environment for running multiple project worktrees with an editor and agent terminals."

icons:
  - Tenslo_Code/icons/1024x1024/tenslo-code.png

screenshots:
  - Tenslo_Code/screenshot.png

authors:
  - name: "tenslo"
    url: "https://github.com/tenslo"

links:
  - type: GitHub
    url: tenslo/tenslo-code-releases
  - type: Download
    url: https://github.com/tenslo/tenslo-code-releases/releases

desktop:
  Desktop Entry:
    Name: Tenslo Code
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: tenslo-code
    StartupWMClass: tenslo-code
    X-AppImage-Version: 0.2.76
    Comment: 'Tenslo Code: a desktop environment for running multiple project worktrees
      with an editor and agent terminals.'
    MimeType: x-scheme-handler/tenslo-code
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
    X-AppImage-Glibc-Required: GLIBC_2.34

electron: {"name":"tenslo-code","version":"0.2.76","description":"Tenslo Code: a desktop environment for running multiple project worktrees with an editor and agent terminals.","private":true,"type":"module","author":"Tenslo","homepage":"https://tenslo.com/code","main":"./out/main/index.js","dependencies":{"@grpc/grpc-js":"1.14.7","@grpc/proto-loader":"0.8.1","@noble/ciphers":"catalog:","@noble/curves":"catalog:","@parcel/watcher":"2.6.0","@yume-chan/adb":"2.6.4","@yume-chan/adb-scrcpy":"2.3.2","@yume-chan/adb-server-node-tcp":"2.5.2","@yume-chan/stream-extra":"2.6.1","chrome-devtools-mcp":"1.10.1","diff":"^9.0.0","electron-context-menu":"5.1.0","electron-updater":"^6.8.9","fflate":"0.8.3","jsonc-parser":"^3.3.1","node-pty":"^1.1.0","smol-toml":"^1.9.0","vscode-languageserver-protocol":"^3.18.4","ws":"^8.23.1","zod":"catalog:"},"productName":"Tenslo Code","desktopName":"tenslo-code.desktop"}
---
