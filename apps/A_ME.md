---
layout: app

permalink: /A_ME/
description: "AgentMesh Orca-style cross-machine AI coding agent desktop client"

icons:
  - A_ME/icons/1024x1024/a-me.png

screenshots:
  - A_ME/screenshot.png

authors:
  - name: "amesh-dev"
    url: "https://github.com/amesh-dev"

links:
  - type: GitHub
    url: amesh-dev/A.ME
  - type: Download
    url: https://github.com/amesh-dev/A.ME/releases

desktop:
  Desktop Entry:
    Name: A.ME
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: a-me
    StartupWMClass: A.ME
    X-AppImage-Version: 1.3.0
    Comment: AgentMesh Orca-style cross-machine AI coding agent desktop client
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
    X-AppImage-Glibc-Required: GLIBC_2.39

electron: {"name":"@agentmesh/desktop","version":"1.3.0","private":true,"homepage":"https://amesh.dev","author":"A.ME Team <support@amesh.dev>","description":"AgentMesh Orca-style cross-machine AI coding agent desktop client","main":"dist-electron/main.cjs","dependencies":{"@xterm/addon-canvas":"0.7.0","@xterm/addon-fit":"^0.10.0","@xterm/addon-webgl":"^0.18.0","@xterm/xterm":"^5.5.0","@xyflow/react":"^12.5.0","lucide-react":"^0.487.0","mermaid":"^12.4.1","qrcode":"^1.5.4","react":"^19.0.0","react-dom":"^19.0.0","react-markdown":"^10.1.0","remark-gfm":"^4.0.1","ws":"^8.23.2","zustand":"^5.0.3"},"pnpm":{"onlyBuiltDependencies":["electron","esbuild"]}}
---
