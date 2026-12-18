---
layout: app

permalink: /agent-mesh/
description: "agent-mesh desktop app"
license: "Apache-2.0"

icons:
  - agent-mesh/icons/512x512/agent-mesh-desktop.png

screenshots:
  - agent-mesh/screenshot.png

authors:
  - name: "Luisotee"
    url: "https://github.com/Luisotee"

links:
  - type: GitHub
    url: Luisotee/agent-mesh
  - type: Download
    url: https://github.com/Luisotee/agent-mesh/releases

desktop:
  Desktop Entry:
    Name: agent-mesh
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: agent-mesh-desktop
    StartupWMClass: agent-mesh-desktop
    X-AppImage-Version: 0.1.2
    Comment: agent-mesh desktop app
    MimeType: x-scheme-handler/agentmesh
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
    X-AppImage-Payload-License: Apache-2.0

electron: {"name":"agent-mesh-desktop","version":"0.1.2","private":true,"description":"agent-mesh desktop app","type":"module","main":"dist-electron/electron/main.js","dependencies":{"@noble/hashes":"^2.5.0","electron-updater":"^6.8.11","ws":"^8.23.0"},"author":"agent-mesh developers","homepage":"https://github.com/Luisotee/agent-mesh","desktopName":"agent-mesh-desktop.desktop"}
---
