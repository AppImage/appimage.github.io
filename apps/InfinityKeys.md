---
layout: app

permalink: /InfinityKeys/
description: "Local, encrypted API key vault for macOS, Windows, and Linux: health checks, three universal keys with automatic provider failover through a local gateway, an MCP server for agents, encrypted export and backup, and an AI Agent Monitor."
license: "MIT"

icons:
  - InfinityKeys/icons/1024x1024/infinitykeys.png

screenshots:
  - InfinityKeys/screenshot.png

authors:
  - name: "jacobcowanr"
    url: "https://github.com/jacobcowanr"

links:
  - type: GitHub
    url: jacobcowanr/InfinityKeys
  - type: Download
    url: https://github.com/jacobcowanr/InfinityKeys/releases

desktop:
  Desktop Entry:
    Name: InfinityKeys
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: infinitykeys
    StartupWMClass: InfinityKeys
    X-AppImage-Version: 3.13.4
    Comment: 'Local, encrypted API key vault for macOS, Windows, and Linux: health checks,
      three universal keys with automatic provider failover through a local gateway,
      an MCP server for agents, encrypted export and backup, and an AI Agent Monitor.'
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
    X-AppImage-Glibc-Required: GLIBC_2.25
    X-AppImage-Payload-License: MIT
---
