---
layout: app

permalink: /Hadamard/
description: "Agent team platform — multi-agent, multi-runtime, model team collaboration with TUI, GUI, and MCP."
license: "MIT"

icons:
  - Hadamard/icons/1024x1024/HadamardCanvas.png

screenshots:
  - Hadamard/screenshot.png

authors:
  - name: "DeconBear"
    url: "https://github.com/DeconBear"

links:
  - type: GitHub
    url: DeconBear/hadamard
  - type: Download
    url: https://github.com/DeconBear/hadamard/releases

desktop:
  Desktop Entry:
    Name: Hadamard Canvas
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: HadamardCanvas
    StartupWMClass: Hadamard Canvas
    X-AppImage-Version: 0.1.25
    Comment: Agent team platform — multi-agent, multi-runtime, model team collaboration
      with TUI, GUI, and MCP.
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
    X-AppImage-Glibc-Required: GLIBC_2.42
    X-AppImage-Payload-License: MIT
---
