---
layout: app

permalink: /Off_Grid_AI_Desktop/
description: "Off Grid AI — a private, local-first AI that runs open models (text, vision, image, voice) entirely on your device. No cloud, no accounts. Anonymous usage data and crash reports only if you turn them on."

icons:
  - Off_Grid_AI_Desktop/icons/512x512/off-grid-ai.png

screenshots:
  - Off_Grid_AI_Desktop/screenshot.png

authors:
  - name: "off-grid-ai"
    url: "https://github.com/off-grid-ai"

links:
  - type: GitHub
    url: off-grid-ai/OGAD
  - type: Download
    url: https://github.com/off-grid-ai/OGAD/releases

desktop:
  Desktop Entry:
    Name: Off Grid AI Desktop
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: off-grid-ai
    StartupWMClass: off-grid-ai
    X-AppImage-Version: 0.0.61
    Comment: Off Grid AI — a private, local-first AI that runs open models (text, vision,
      image, voice) entirely on your device. No cloud, no accounts. Anonymous usage
      data and crash reports only if you turn them on.
    MimeType: x-scheme-handler/offgrid
    Categories: Utility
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

electron: {"name":"off-grid-ai","productName":"Off Grid AI Desktop","desktopName":"off-grid-ai.desktop","version":"0.0.61","description":"Off Grid AI — a private, local-first AI that runs open models (text, vision, image, voice) entirely on your device. No cloud, no accounts. Anonymous usage data and crash reports only if you turn them on.","license":"AGPL-3.0-only","main":"./out/main/index.js","author":"Off Grid AI <hello@getoffgridai.co>","homepage":"https://getoffgridai.co","engines":{"node":">=22 <23"},"//overrides":"ONE sharp for the whole tree. sharp ships libvips as `libvips-42.dll`, and Windows resolves a DLL by NAME across the process: whichever copy loads first wins for every later binding. The embedding runtime can load sharp before our own sharp 0.35; two libvips versions in one Windows process then fail with ERR_DLOPEN_FAILED. Every file attachment failed on Windows and only there because macOS binds by path. Proven by load order: sharp alone loads; transformers-then-sharp does not. Deduping to one version is the fix, not load-order juggling.","overrides":{"kokoro-js":{"@huggingface/transformers":"$@huggingface/transformers"},"sharp":"^0.35.2","tar":"^7.5.22"},"dependencies":{"@codemirror/autocomplete":"^6.20.4","@codemirror/commands":"^6.11.1","@codemirror/lang-markdown":"^6.5.2","@codemirror/language":"^6.13.1","@codemirror/search":"^6.7.2","@codemirror/state":"^6.7.6","@codemirror/view":"^6.43.15","@electron-toolkit/utils":"^4.0.0","@gutenye/ocr-node":"^1.4.9","@huggingface/transformers":"4.3.2","@langchain/core":"^1.2.9","@langchain/langgraph":"^1.4.12","@lezer/highlight":"^1.2.5","@modelcontextprotocol/sdk":"^1.29.0","@offgrid/automation":"file:../shared/packages/automation","@offgrid/clipboard":"file:./packages/clipboard","@offgrid/design":"file:../shared/packages/design","@offgrid/failures":"file:../shared/packages/failures","@offgrid/features":"file:../shared/packages/features","@offgrid/i18n":"file:../shared/packages/i18n","@offgrid/models":"file:../shared/packages/models","@offgrid/notes":"file:../shared/packages/notes","@offgrid/notes-editor":"file:../shared/packages/notes-editor","@offgrid/rag":"file:../shared/packages/rag","@offgrid/speech":"file:../shared/packages/speech","@offgrid/sync":"file:../shared/packages/sync","@offgrid/ui":"file:../shared/packages/ui","@offgrid/use":"file:../shared/packages/use","@offgrid/writing":"file:../shared/packages/writing","@playwright/mcp":"^0.0.83","@tiptap/core":"^3.32.2","@tiptap/extension-image":"^3.32.2","@tiptap/extension-list":"^3.32.2","@tiptap/extension-table":"^3.32.2","@tiptap/extensions":"^3.32.2","@tiptap/markdown":"^3.32.2","@tiptap/pm":"^3.32.2","@tiptap/starter-kit":"^3.32.2","async-mutex":"^0.5.0","better-sqlite3-multiple-ciphers":"^12.11.1","bonjour-service":"^1.4.3","d3-force":"^3.0.0","electron-context-menu":"5.1.0","electron-updater":"^6.8.9","get-windows":"^9.3.0","hash-wasm":"^4.12.0","imapflow":"2.10.2","js-sha512":"^0.9.0","jsqr":"^1.4.0","jszip":"^3.10.1","kdbxweb":"^2.1.1","kokoro-js":"1.2.1","mailparser":"3.14.2","mammoth":"^1.8.0","marked":"17.0.6","media-chrome":"4.19.3","node-machine-id":"^1.1.12","ollama":"^0.6.3","onnxruntime-node":"1.30.0","pdfjs-dist":"4.8.69","posthog-node":"5.55.0","sharp":"^0.35.2","tldts":"^7.4.7","tweetnacl":"^1.0.3","tweetnacl-util":"^0.15.1","ws":"^8.18.3"},"optionalDependencies":{"@nut-tree-fork/nut-js":"^4.2.6"}}
---
