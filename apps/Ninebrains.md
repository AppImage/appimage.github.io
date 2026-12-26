---
layout: app

permalink: /Ninebrains/
description: "Ninebrains: a desktop workbench for parallel coding agents (a fork of Emdash)"
license: "Apache-2.0"

icons:
  - Ninebrains/icons/1024x1024/Ninebrains.png

screenshots:
  - Ninebrains/screenshot.png

authors:
  - name: "Advance-Labs"
    url: "https://github.com/Advance-Labs"

links:
  - type: GitHub
    url: Advance-Labs/ninebrains
  - type: Download
    url: https://github.com/Advance-Labs/ninebrains/releases

desktop:
  Desktop Entry:
    Name: Ninebrains
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: Ninebrains
    StartupWMClass: Ninebrains
    X-AppImage-Version: 0.3.1
    Comment: 'Ninebrains: a desktop workbench for parallel coding agents (a fork of
      Emdash)'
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

electron: {"name":"@emdash/emdash-desktop","version":"0.3.1","description":"Ninebrains: a desktop workbench for parallel coding agents (a fork of Emdash)","homepage":"https://github.com/Advance-Labs/ninebrains","license":"Apache-2.0","author":{"name":"Advance Labs Inc.","email":"lucas@advancelabs.dev"},"type":"module","main":"./out/main/index.js","dependencies":{"@agentclientprotocol/sdk":"^1.1.0","@emdash/chat-ui":"workspace:*","@emdash/citations":"workspace:*","@emdash/core":"workspace:*","@emdash/gates-core":"workspace:*","@emdash/plugins":"workspace:*","@emdash/shared":"workspace:*","@emdash/theme":"workspace:*","@emdash/ui":"workspace:*","@emdash/wire":"workspace:*","@fontsource-variable/atkinson-hyperlegible-mono":"5.3.0","@fontsource-variable/inter":"^5.2.8","@fontsource-variable/jetbrains-mono":"5.2.8","@gitbeaker/rest":"^43.8.0","@linear/sdk":"^77.0.0","@llamaduck/forgejo-ts":"^14.0.3","@ninebrains/brain-core":"workspace:*","@octokit/auth-oauth-device":"^8.0.3","@octokit/rest":"^22.0.1","@parcel/watcher":"^2.5.6","@team-plain/graphql":"^1.0.1","@typescript/native-preview":"7.0.0-dev.20260609.1","@xterm/addon-webgl":"^0.19.0","@xyflow/react":"^12.11.6","better-sqlite3":"^12.6.0","croner":"^10.0.1","cronstrue":"^3.14.0","drizzle-orm":"^0.32.1","human-id":"^4.1.2","ignore":"^5.3.1","jsonc-parser":"^3.3.1","nbranch":"^0.1.1","node-pty":"1.1.0","pidusage":"^4.0.1","smol-toml":"^1.6.0","ssh2":"^1.17.0","tinykeys":"^4.0.0","ts-pattern":"^5.9.0","zod":"^4.3.6"},"engines":{"node":">=24.0.0","pnpm":">=10.28.0"},"nx":{"implicitDependencies":["@ninebrains/brain-mcp"],"targets":{"test":{"dependsOn":["^build",{"projects":["@emdash/workspace-server"],"target":"build"}],"inputs":["default",{"dependentTasksOutputFiles":"**/*"},{"env":"CI"},{"env":"EMDASH_TEST_SKIP_BROWSER"},{"env":"EMDASH_TEST_BROWSER"},{"env":"EMDASH_TEST_REQUIRE_SHARED_HOST"},{"env":"EMDASH_TEST_OLDER_WORKSPACE_SERVER"},{"env":"EMDASH_TEST_SSHD"},{"env":"EMDASH_TEST_AWAY_MS"},{"env":"EMDASH_TEST_REMOTE_WSS"},{"env":"EMDASH_TEST_REMOTE_WSS_INSTALL_BASE_URL"},{"env":"EMDASH_TEST_REMOTE_WSS_POINTER_URL"}]}}}}
---
