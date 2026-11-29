---
layout: app

permalink: /AgentKib/
description: "Desktop app for discovering, diagnosing, and synchronizing coding agent configuration."
license: "Apache-2.0"

icons:
  - AgentKib/icons/512x512/AgentKib.png

screenshots:
  - AgentKib/screenshot.png

authors:
  - name: "starroyhq"
    url: "https://github.com/starroyhq"

links:
  - type: GitHub
    url: starroyhq/agentkib
  - type: Download
    url: https://github.com/starroyhq/agentkib/releases

desktop:
  Desktop Entry:
    Name: AgentKib
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: AgentKib
    StartupWMClass: AgentKib
    X-AppImage-Version: 0.37.1
    Comment: Desktop app for discovering, diagnosing, and synchronizing coding agent
      configuration.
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
    X-AppImage-Glibc-Required: GLIBC_2.25
    X-AppImage-Payload-License: Apache-2.0

electron: {"name":"@agentkib/desktop","license":"Apache-2.0","private":true,"version":"0.37.1","description":"Desktop app for discovering, diagnosing, and synchronizing coding agent configuration.","homepage":"https://github.com/starroyhq/agentkib","author":"AgentKib contributors","type":"module","main":"dist-electron/main.cjs","dependencies":{"@agentkib/agent-identity":"workspace:*","@agentkib/backend":"workspace:*","@agentkib/conversation-state":"workspace:*","@agentkib/runtime-protocol":"workspace:*","@agentkib/session-catalog":"workspace:*","@agentkib/session-ui":"workspace:*","@agentkib/ui":"workspace:*","@agentkib/web-client":"workspace:*","@base-ui/react":"^1.9.0","@fontsource-variable/geist":"^5.3.0","@tanstack/markdown":"^1.0.0","@tanstack/react-query":"^5.104.5","@tanstack/react-router":"^1.170.45","class-variance-authority":"^0.7.1","clsx":"^2.1.1","cn":"^0.5.0","cross-spawn":"^7.0.6","d3-hierarchy":"^3.1.2","electron-updater":"^6.8.9","i18next":"^26.5.3","koffi":"^3.3.3","lucide-react":"^1.59.0","qrcode":"^1.5.4","react":"^19.3.1","react-dom":"^19.3.1","react-i18next":"^17.1.0","react-resizable-panels":"^4.14.7","sonner":"^2.0.8","tailwind-merge":"^3.7.0","tailwindcss":"^4.1.18","tw-animate-css":"^1.4.0","ws":"^8.22.0","zod":"^4.6.7","zustand":"^5.0.15"}}
---
