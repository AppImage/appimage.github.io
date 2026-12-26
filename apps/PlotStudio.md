---
layout: app

permalink: /PlotStudio/
description: "Cutting studio for Silhouette plotters on Linux, with a built-in MCP server"
license: "GPL-3.0"

icons:
  - PlotStudio/icons/512x512/plotstudio.png

screenshots:
  - PlotStudio/screenshot.png

authors:
  - name: "Vollstrecker1981"
    url: "https://github.com/Vollstrecker1981"

links:
  - type: GitHub
    url: Vollstrecker1981/plotstudio
  - type: Download
    url: https://github.com/Vollstrecker1981/plotstudio/releases

desktop:
  Desktop Entry:
    Name: PlotStudio
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: plotstudio
    StartupWMClass: PlotStudio
    X-AppImage-Version: 0.8.0
    Comment: Cutting studio for Silhouette plotters on Linux, with a built-in MCP server
    MimeType: application/x-plotstudio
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
---
