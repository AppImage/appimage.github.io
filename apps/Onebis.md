---
layout: app

permalink: /Onebis/
description: "多平台稿件与发布记录的本机工作台，支持公众号、小红书、知乎、X 等 16 个平台；提供桌面安装包、npx 启动、MCP 和源码运行。Local-first workspace for manuscripts across 16 content platforms."

icons:
  - Onebis/icons/512x512/onebis.png

screenshots:
  - Onebis/screenshot.png

authors:
  - name: "vsymbol"
    url: "https://github.com/vsymbol"

links:
  - type: GitHub
    url: vsymbol/onebis
  - type: Download
    url: https://github.com/vsymbol/onebis/releases

desktop:
  Desktop Entry:
    Name: onebis
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: onebis
    StartupWMClass: onebis
    X-AppImage-Version: 0.3.0
    Comment: 多平台稿件与发布记录的本机工作台，支持公众号、小红书、知乎、X 等 16 个平台；提供桌面安装包、npx 启动、MCP 和源码运行。Local-first
      workspace for manuscripts across 16 content platforms.
    Categories: Office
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

electron: {"name":"onebis","version":"0.3.0","description":"多平台稿件与发布记录的本机工作台，支持公众号、小红书、知乎、X 等 16 个平台；提供桌面安装包、npx 启动、MCP 和源码运行。Local-first workspace for manuscripts across 16 content platforms.","author":"赤峰松山区帷幄信息技术工作室","license":"FSL-1.1-ALv2","repository":{"type":"git","url":"git+https://github.com/vsymbol/onebis.git"},"homepage":"https://github.com/vsymbol/onebis#readme","bugs":{"url":"https://github.com/vsymbol/onebis/issues"},"type":"module","main":"electron/main.mjs","engines":{"node":">=22.12.0"},"bin":{"onebis":"./bin/onebis-studio.mjs","onebis-mcp-server":"./bin/onebis-mcp-server.mjs","onebis-mcp-stdio":"./bin/onebis-mcp-stdio.mjs"},"files":["NOTICE","README.md","README.en.md","CHANGELOG.md","llms.txt","CONTRIBUTING.md","CODE_OF_CONDUCT.md","SECURITY.md","THIRD_PARTY_NOTICES.md","docs","web/public/app-icon.png","electron","bin","dist","examples","!examples/.onebis","local-llm/model.json","local-llm/paths.mjs"],"dependencies":{"@modelcontextprotocol/client":"^2.4.0","@modelcontextprotocol/node":"^2.1.2","@modelcontextprotocol/server":"^2.4.0","@napi-rs/keyring":"^2.1.2","better-sqlite3":"^13.2.0","github-slugger":"^2.0.0","katex":"^0.19.1","mdast-util-from-markdown":"^2.1.0","mdast-util-gfm":"^3.1.0","mdast-util-to-string":"^4.0.0","micromark-extension-gfm":"^3.0.0","proper-lockfile":"^4.1.2","zod":"^4.6.7"},"overrides":{"katex":"$katex","tar":"8.1.8","plist":"6.0.1","node-gyp":"13.2.0"}}
---
