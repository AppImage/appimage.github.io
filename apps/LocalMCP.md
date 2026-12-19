---
layout: app

permalink: /LocalMCP/
description: "Guarded stateless MCP server and desktop client with smart tunneling, remote /remote/chat workbench, and cross-agent orchestration."
license: "Apache-2.0"

icons:
  - LocalMCP/icons/128x128/local-mcp.png

screenshots:
  - LocalMCP/screenshot.png

authors:
  - name: "ssesweb"
    url: "https://github.com/ssesweb"

links:
  - type: GitHub
    url: ssesweb/local-mcp
  - type: Download
    url: https://github.com/ssesweb/local-mcp/releases

desktop:
  Desktop Entry:
    Name: LocalMCP
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: local-mcp
    StartupWMClass: LocalMCP
    X-AppImage-Version: 0.3.1-beta.3
    Name[zh_CN]: 本地智控
    Comment: Guarded stateless MCP server and desktop client with smart tunneling, remote
      /remote/chat workbench, and cross-agent orchestration.
    Comment[zh_CN]: 本地智控 · LocalMCP 桌面客户端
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
    X-AppImage-Glibc-Required: GLIBC_2.30
    X-AppImage-Payload-License: Apache-2.0
---
