---
layout: app

permalink: /PartBuddy/
description: "PartBuddy desktop app: Electron main process, preload bridge and renderer"
license: "GPL-3.0"

icons:
  - PartBuddy/icons/256x256/partbuddy.png

screenshots:
  - PartBuddy/screenshot.png

authors:
  - name: "PartBuddy"
    url: "https://github.com/PartBuddy"

links:
  - type: GitHub
    url: PartBuddy/partbuddy
  - type: Download
    url: https://github.com/PartBuddy/partbuddy/releases

desktop:
  Desktop Entry:
    Name: PartBuddy
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: partbuddy
    StartupWMClass: partbuddy
    X-AppImage-Version: 0.3.19
    Comment: 'PartBuddy desktop app: Electron main process, preload bridge and renderer'
    Categories: Graphics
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
    X-AppImage-Payload-License: GPL-3.0

electron: {"name":"@partbuddy/desktop","productName":"PartBuddy","desktopName":"partbuddy.desktop","version":"0.3.19","private":true,"description":"PartBuddy desktop app: Electron main process, preload bridge and renderer","license":"GPL-3.0-or-later","main":"./out/main/index.js","dependencies":{"@ai-sdk/openai":"4.0.143","@fontsource-variable/inter":"5.3.2","@modelcontextprotocol/client":"2.4.0","@modelcontextprotocol/server":"2.4.0","@napi-rs/keyring":"2.1.3","@partbuddy/design-tokens":"workspace:*","@partbuddy/geometry":"workspace:*","@react-three/drei":"10.7.9","@react-three/fiber":"9.8.2","@react-three/postprocessing":"3.2.2","@shikijs/langs":"4.6.0","@shikijs/themes":"4.6.0","@tabler/icons-react":"3.52.0","ai":"7.1.18","clipper2-ts":"2.0.1","electron-updater":"6.8.12","fflate":"0.8.4","i18next":"27.1.2","i18next-icu":"2.7.1","intl-messageformat":"12.1.5","jose":"6.2.19","n8ao":"2.1.2","ollama-ai-provider-v2":"4.1.0","postprocessing":"6.39.6","react":"19.3.1","react-aria-components":"1.22.1","react-dom":"19.3.1","react-i18next":"18.0.3","rehype-harden":"1.1.9","shiki":"4.6.0","streamdown":"2.7.1","three":"0.187.0","three-mesh-bvh":"0.9.18","xstate":"5.33.4","zod":"4.6.7","zustand":"5.1.0"}}
---
