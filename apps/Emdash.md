---
layout: app

permalink: /Emdash/
description: "A cross-platform Electron app that orchestrates multiple coding agents in parallel"
license: "Apache-2.0"

icons:
  - Emdash/icons/1024x1024/Emdash.png

screenshots:
  - Emdash/screenshot.png

authors:
  - name: "generalaction"
    url: "https://github.com/generalaction"

links:
  - type: GitHub
    url: generalaction/emdash
  - type: Download
    url: https://github.com/generalaction/emdash/releases

desktop:
  Desktop Entry:
    Name: Emdash
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: Emdash
    StartupWMClass: Emdash
    X-AppImage-Version: 1.2.19
    Comment: A cross-platform Electron app that orchestrates multiple coding agents
      in parallel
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
    X-AppImage-Payload-License: Apache-2.0

electron: {"name":"@emdash/emdash-desktop","version":"1.2.19","description":"A cross-platform Electron app that orchestrates multiple coding agents in parallel","homepage":"https://emdash.sh","license":"Apache-2.0","author":{"name":"Emdash Contributors","email":"support@emdash.sh"},"type":"module","main":"./out/main/index.js","dependencies":{"@agentclientprotocol/sdk":"^1.9.0","@emdash/chat-ui":"workspace:*","@emdash/core":"workspace:*","@emdash/plugins":"workspace:*","@emdash/shared":"workspace:*","@emdash/theme":"workspace:*","@emdash/ui":"workspace:*","@emdash/wire":"workspace:*","@fontsource-variable/inter":"^5.2.8","@fontsource-variable/jetbrains-mono":"5.2.8","@gitbeaker/rest":"^43.8.0","@linear/sdk":"^77.0.0","@llamaduck/forgejo-ts":"^17.0.2","@octokit/rest":"^22.0.1","@parcel/watcher":"^2.5.6","@team-plain/graphql":"^1.0.1","better-sqlite3":"^13.2.0","croner":"^10.0.1","cronstrue":"^3.14.0","drizzle-orm":"^0.45.4","electron-updater":"^6.8.11","human-id":"^4.1.2","ignore":"^5.3.1","jsonc-parser":"^3.3.1","nbranch":"^0.1.1","node-pty":"1.1.0","pidusage":"^4.0.1","pyright":"1.1.414","smol-toml":"^1.9.1","ssh2":"^1.17.0","tinykeys":"^4.0.0","ts-pattern":"^5.9.0","typescript":"6.0.3","typescript-language-server":"6.0.1","zod":"^4.6.7"},"engines":{"node":">=24.0.0","pnpm":">=10.28.0"},"nx":{"targets":{"build":{"inputs":["production","^production",{"fileset":"{projectRoot}/.env","includeIgnored":true},{"fileset":"{projectRoot}/.env.local","includeIgnored":true},{"fileset":"{projectRoot}/.env.production","includeIgnored":true},{"fileset":"{projectRoot}/.env.production.local","includeIgnored":true},{"env":"VITE_POSTHOG_KEY"},{"env":"VITE_POSTHOG_HOST"},{"env":"VITE_BUILD"},{"env":"VITE_FEEDBACK_RELAY_URL"},{"env":"VITE_WAITLIST_API_URL"},{"env":"VITE_LOG_LEVEL"}]},"test":{"executor":"nx:run-commands","options":{"command":"pnpm exec vitest run --project \"!fixtures\"","cwd":"apps/emdash-desktop"}},"test-migrations":{"executor":"nx:run-commands","dependsOn":["^build"],"cache":false,"options":{"command":"pnpm exec vitest run --project migrations","cwd":"apps/emdash-desktop"}},"test-workspace-server-remote":{"executor":"nx:run-commands","dependsOn":["^build"],"cache":false,"options":{"command":"pnpm exec vitest run --project node src/main/gateway/workspace-server.remote.test.ts","cwd":"apps/emdash-desktop","env":{"EMDASH_TEST_REMOTE_WSS":"1"}}}}},"desktopName":"Emdash.desktop"}
---
