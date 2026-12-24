---
layout: app

permalink: /adf/
description: "Agent Document Format - The document is the agent boundary"
license: "MIT"

icons:
  - adf/icons/512x512/adf-studio.png

screenshots:
  - adf/screenshot.png

authors:
  - name: "christianbalevski"
    url: "https://github.com/christianbalevski"

links:
  - type: GitHub
    url: christianbalevski/adf
  - type: Download
    url: https://github.com/christianbalevski/adf/releases

desktop:
  Desktop Entry:
    Name: ADF Studio
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: adf-studio
    StartupWMClass: ADF Studio
    X-AppImage-Version: 0.8.13
    Comment: Agent Document Format - The document is the agent boundary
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
    X-AppImage-Glibc-Required: GLIBC_2.34
    X-AppImage-Payload-License: MIT

electron: {"name":"adf-studio","version":"0.8.13","description":"Agent Document Format - The document is the agent boundary","repository":{"type":"git","url":"git+https://github.com/christianbalevski/adf.git"},"main":"./out/main/index.js","engines":{"node":"^22.23.4 || ^24.22.1 || ^26.12.1"},"author":"","license":"MIT","dependencies":{"@ai-sdk/anthropic":"^3.0.130","@ai-sdk/openai":"^3.0.127","@ai-sdk/openai-compatible":"^2.0.82","@anthropic-ai/claude-agent-sdk":"^0.3.309","@anthropic-ai/tokenizer":"^0.0.4","@bjorn3/browser_wasi_shim":"^0.4.2","@fastify/websocket":"^11.2.0","@modelcontextprotocol/sdk":"^1.27.1","@napi-rs/keyring":"^2.1.0","@noble/curves":"^2.2.0","@openrouter/ai-sdk-provider":"^2.9.1","@scure/bip39":"^2.2.0","@slack/socket-mode":"^2.0.7","@slack/web-api":"^7.19.0","@whiskeysockets/baileys":"6.7.24","acorn":"^8.19.0","ai":"^6.0.305","better-sqlite3":"^13.0.3","bonjour-service":"^1.3.0","chokidar":"^5.0.0","cron-parser":"^5.5.0","discord.js":"^14.16.3","electron-updater":"^6.8.9","fastify":"^5.7.4","gpt-tokenizer":"^3.4.0","grammy":"^1.40.0","html-to-text":"^9.0.5","imapflow":"^1.2.16","jq-wasm":"^3.0.0-jq-1.8.2","js-yaml":"^4.3.2","mailparser":"^3.9.4","marked":"^17.0.1","nanoid":"^5.1.6","nodemailer":"^8.0.3","picomatch":"^4.0.3","qrcode":"^1.5.4","sqlite-vec":"^0.1.9","sucrase":"^3.35.1","web-push":"^4.0.0","ws":"^8.19.0","zod":"^3.25.76","zod-to-json-schema":"^3.25.1"},"overrides":{"@anthropic-ai/claude-agent-sdk":{"zod":"$zod","@modelcontextprotocol/sdk":"$@modelcontextprotocol/sdk"}}}
---
