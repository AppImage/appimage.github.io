---
layout: app

permalink: /LocalFlow/
description: "LocalFlow for Windows and Linux: free, open-source dictation, based on OpenWhispr"
license: "MIT"

icons:
  - LocalFlow/icons/256x256/localflow.png

screenshots:
  - LocalFlow/screenshot.png

authors:
  - name: "AnuragTummapudi"
    url: "https://github.com/AnuragTummapudi"

links:
  - type: GitHub
    url: AnuragTummapudi/Localflow
  - type: Download
    url: https://github.com/AnuragTummapudi/Localflow/releases

desktop:
  Desktop Entry:
    Name: LocalFlow
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: localflow
    StartupWMClass: LocalFlow
    X-AppImage-Version: 1.12.2
    Comment: 'LocalFlow for Windows and Linux: free, open-source dictation, based on
      OpenWhispr'
    MimeType: x-scheme-handler/localflow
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
    X-AppImage-Glibc-Required: GLIBC_2.43
    X-AppImage-Payload-License: MIT

electron: {"name":"localflow","version":"1.12.2","description":"LocalFlow for Windows and Linux: free, open-source dictation, based on OpenWhispr","main":"main.js","private":true,"engines":{"node":">=24"},"author":{"name":"Anurag Tummapudi","email":"tummapudianurag@gmail.com"},"license":"MIT","dependencies":{"@ai-sdk/amazon-bedrock":"^4.0.129","@ai-sdk/anthropic":"^3.0.58","@ai-sdk/azure":"^3.0.53","@ai-sdk/google":"^3.0.146","@ai-sdk/google-vertex":"^4.0.108","@ai-sdk/groq":"^3.0.29","@ai-sdk/openai":"^3.0.41","@ai-sdk/provider":"^3.0.14","@aws-sdk/client-bedrock":"^3.1090.0","@aws-sdk/credential-providers":"^3.1152.0","@better-auth/sso":"1.7.14","@fontsource-variable/caveat":"^5.3.0","@fontsource-variable/inter":"^5.3.0","@homebridge/dbus-native":"^0.7.9","@napi-rs/keyring":"^1.3.0","@qdrant/js-client-rest":"^1.12.0","@radix-ui/react-accordion":"^1.1.2","@radix-ui/react-dialog":"^1.1.14","@radix-ui/react-direction":"1.1.2","@radix-ui/react-dropdown-menu":"^2.1.15","@radix-ui/react-label":"^2.1.7","@radix-ui/react-popover":"^1.1.15","@radix-ui/react-progress":"^1.2.1","@radix-ui/react-select":"^2.2.5","@radix-ui/react-slot":"^1.2.3","@radix-ui/react-tabs":"^1.2.1","@tanstack/react-virtual":"^3.13.2","@tiptap/core":"3.31.3","@tiptap/extension-bubble-menu":"3.31.3","@tiptap/extension-code-block":"3.31.3","@tiptap/extension-code-block-lowlight":"3.31.3","@tiptap/extension-collaboration":"3.31.3","@tiptap/extension-details":"3.31.3","@tiptap/extension-drag-handle":"3.31.3","@tiptap/extension-drag-handle-react":"3.31.3","@tiptap/extension-emoji":"3.31.3","@tiptap/extension-find-and-replace":"3.31.3","@tiptap/extension-floating-menu":"3.31.3","@tiptap/extension-heading":"3.31.3","@tiptap/extension-highlight":"3.31.3","@tiptap/extension-horizontal-rule":"3.31.3","@tiptap/extension-invisible-characters":"3.31.3","@tiptap/extension-mathematics":"3.31.3","@tiptap/extension-mention":"3.31.3","@tiptap/extension-node-range":"3.31.3","@tiptap/extension-paragraph":"3.31.3","@tiptap/extension-placeholder":"3.31.3","@tiptap/extension-ruby-text":"3.31.3","@tiptap/extension-subscript":"3.31.3","@tiptap/extension-superscript":"3.31.3","@tiptap/extension-table":"3.31.3","@tiptap/extension-task-item":"3.31.3","@tiptap/extension-task-list":"3.31.3","@tiptap/extension-text-align":"3.31.3","@tiptap/extension-text-style":"3.31.3","@tiptap/extension-typography":"3.31.3","@tiptap/pm":"3.31.3","@tiptap/react":"3.31.3","@tiptap/starter-kit":"3.31.3","@tiptap/suggestion":"3.31.3","agent-base":"^7.1.4","ai":"^6.0.116","better-auth":"1.7.14","better-sqlite3":"12.11.1","builder-util-runtime":"^9.7.0","canvas-confetti":"^1.9.4","class-variance-authority":"^0.7.1","clsx":"^2.1.1","dotenv":"^17.4.1","electron-updater":"^6.6.2","ffmpeg-static":"^5.2.0","flatted":"^3.4.4","highlight.js":"11.12.0","https-proxy-agent":"^7.0.6","i18next":"^26.3.6","js-yaml":"^5.5.0","katex":"0.18.11","kysely":"^0.28.17","lowlight":"3.3.0","object-assign":"^4.1.1","onnxruntime-node":"^1.21.0","opencc-js":"^1.4.1","ps-list":"^9.0.0","react":"^19.1.0","react-dom":"^19.1.0","react-i18next":"^17.0.10","react-markdown":"^10.1.0","remark-gfm":"^4.0.1","shadcn-ui":"^0.9.5","tailwind-merge":"^3.3.1","tar":"^7.5.22","tinfoil":"^1.1.8","tiptap-markdown":"^0.9.0","tw-animate-css":"^1.3.4","unbzip2-stream":"^1.4.3","unzipper":"^0.12.3","ws":"8.21.0","zod":"^4.6.7","zustand":"^5.0.11"},"overrides":{"adm-zip":"^0.6.1","@tiptap/extension-blockquote":"3.31.3","@tiptap/extension-bold":"3.31.3","@tiptap/extension-bubble-menu":"3.31.3","@tiptap/extension-bullet-list":"3.31.3","@tiptap/extension-code":"3.31.3","@tiptap/extension-code-block":"3.31.3","@tiptap/extension-document":"3.31.3","@tiptap/extension-dropcursor":"3.31.3","@tiptap/extension-floating-menu":"3.31.3","@tiptap/extension-gapcursor":"3.31.3","@tiptap/extension-hard-break":"3.31.3","@tiptap/extension-heading":"3.31.3","@tiptap/extension-horizontal-rule":"3.31.3","@tiptap/extension-italic":"3.31.3","@tiptap/extension-link":"3.31.3","@tiptap/extension-list":"3.31.3","@tiptap/extension-list-item":"3.31.3","@tiptap/extension-list-keymap":"3.31.3","@tiptap/extension-ordered-list":"3.31.3","@tiptap/extension-paragraph":"3.31.3","@tiptap/extension-strike":"3.31.3","@tiptap/extension-text":"3.31.3","@tiptap/extension-underline":"3.31.3","@tiptap/extensions":"3.31.3","@tiptap/pm":"3.31.3","@xmldom/xmldom@^0.8.0":"0.8.15","fast-xml-builder":"1.2.0","ip-address":"10.2.0","markdown-it":"14.3.3","shell-quote":"1.12.0","tmp":"0.2.7","tinfoil":{"ehbp":"0.2.5"}},"windowsTrayIdentity":true}
---
