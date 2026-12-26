---
layout: app

permalink: /Inbox/
description: "A local desk that sorts your GitHub review load into boards and a priority queue."
license: "MIT"

icons:
  - Inbox/icons/1024x1024/inbox.png

screenshots:
  - Inbox/screenshot.png

authors:
  - name: "gricha"
    url: "https://github.com/gricha"

links:
  - type: GitHub
    url: gricha/inbox
  - type: Download
    url: https://github.com/gricha/inbox/releases

desktop:
  Desktop Entry:
    Name: Inbox
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: inbox
    StartupWMClass: inbox
    X-AppImage-Version: 0.2.132
    Comment: A local desk that sorts your GitHub review load into boards and a priority
      queue.
    MimeType: x-scheme-handler/inbox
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

electron: {"name":"@gricha/inbox","productName":"Inbox","version":"0.2.132","description":"A local desk that sorts your GitHub review load into boards and a priority queue.","license":"MIT","repository":{"type":"git","url":"git+https://github.com/gricha/inbox.git"},"publishConfig":{"access":"public","registry":"https://registry.npmjs.org/"},"files":["bin","lib","skills","web/dist","web/src/styles.css","web/src/doc.css","web/src/fonts"],"type":"module","main":"electron/main.ts","desktopName":"inbox.desktop","bin":{"inbox":"bin/inbox"},"engines":{"node":">=22.18"},"dependencies":{"@hono/node-server":"^2.1.5","@modelcontextprotocol/sdk":"^1.32.2","effect":"^4.1.2","electron-updater":"^6.8.11","elkjs":"^0.12.1","hono":"^4.13.14","lucide-react":"^1.77.0","simple-icons":"^16.38.1","smol-toml":"^1.9.1","zod":"^4.6.7"},"simple-git-hooks":{"pre-commit":"npx lint-staged","pre-push":"npm run check"},"lint-staged":{"*.{ts,tsx,cjs,js,json,md,css,html,yml}":"prettier --write","*.{ts,tsx}":"oxlint --type-aware --deny-warnings","*.css":"stylelint --fix"}}
---
