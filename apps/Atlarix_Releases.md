---
layout: app

permalink: /Atlarix_Releases/

icons:
  - Atlarix_Releases/icons/1024x1024/atlarix.png

screenshots:
  - Atlarix_Releases/screenshot.png

authors:
  - name: "AmariahAK"
    url: "https://github.com/AmariahAK"

links:
  - type: GitHub
    url: AmariahAK/atlarix-releases
  - type: Download
    url: https://github.com/AmariahAK/atlarix-releases/releases

desktop:
  Desktop Entry:
    Version: 1.4
    Type: Application
    Name: Atlarix
    Exec: atlarix %U
    Icon: atlarix
    Categories: Development
    MimeType: x-scheme-handler/atlarix
    X-AppImage-Name: atlarix
    X-AppImage-Version: 15.37.0
    X-AppImage-Arch: x86_64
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

electron: {"name":"atlarix","productName":"Atlarix","version":"15.37.0","description":"The private AI coding agent for any model — your code stays on your machine, with managed Atlarix Core models, your own key for 145+ providers, and local execution.","main":".vite/build/main.cjs","repository":{"type":"git","url":"https://github.com/AmariahAK/Atlarix.git"},"engines":{"node":">=24"},"keywords":["ai","coding","assistant","electron","typescript","atlarix"],"author":{"name":"NorahLabs","email":"support@norahlabs.com","url":"https://norahlabs.com"},"license":"PROPRIETARY","dependencies":{"@ai-sdk/amazon-bedrock":"^5.0.154","@ai-sdk/anthropic":"^4.0.114","@ai-sdk/azure":"^4.0.137","@ai-sdk/google":"^4.0.132","@ai-sdk/google-vertex":"^5.0.154","@ai-sdk/mcp":"^2.0.110","@ai-sdk/openai":"^4.0.129","@ai-sdk/openai-compatible":"^3.0.99","@ai-sdk/provider":"^4.0.40","@ai-sdk/provider-utils":"^5.0.88","@ai-sdk/xai":"^5.0.57","@anthropic-ai/tokenizer":"^0.0.4","@lydell/node-pty":"^1.1.0","@mixmark-io/domino":"^2.2.0","@vscode/ripgrep":"^1.18.0","@vscode/sudo-prompt":"^9.3.2","ai":"^7.1.0","better-sqlite3":"^12.11.1","bluebird":"^3.7.2","node-cron":"^4.2.1","shell-env":"^4.0.1","tiktoken":"^1.0.22","unpdf":"^1.6.2"}}
---
