---
layout: app

permalink: /Tokai/
description: "Your AI coding token usage and plan limits, live"
license: "MIT"

icons:
  - Tokai/icons/128x128/tokai.png
screenshots:
- https://rsaz.github.io/tokai/img/panel.png

authors:
  - name: "rsaz"
    url: "https://github.com/rsaz"

links:
  - type: GitHub
    url: rsaz/tokai
  - type: Download
    url: https://github.com/rsaz/tokai/releases

desktop:
  Desktop Entry:
    Categories: Development
    Comment: Local-first monitor for Claude Code, Codex and Cursor usage limits
    Exec: tokai
    StartupWMClass: tokai
    Icon: tokai
    Name: Tokai
    Terminal: false
    Type: Application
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
    X-AppImage-Glibc-Required: GLIBC_2.35
    X-AppImage-Payload-License: MIT

appdata:
  Type: desktop-application
  ID: io.github.rsaz.tokai
  Name:
    C: Tokai
  Summary:
    C: Your AI coding token usage and plan limits, live
  Description:
    C: >-
      <p>Coding tools sell you a plan with limits: a 5-hour session, a weekly cap, per-model pools,
            credits. Tokai keeps all of them in one small panel, for Claude Code, Codex, Cursor, OpenCode
            and Antigravity, so you can use what you pay for without hitting a wall mid-task.</p>
      <ul>
        <li>See every limit at a glance: how much is used, when it resets, and whether you are ahead of an even pace.</li>
        <li>Know which tool to use now: the one with room left whose limit resets soonest.</li>
        <li>Know where your tokens go: tokens by day, model and tool, read from each tool&apos;s own records.</li>
        <li>Watch the burn live: your rate against the sustainable pace, and which sessions and subagents are using it.</li>
        <li>Find what wastes tokens: Checkup compares your Claude Code and Codex settings with sensible targets.</li>
      </ul>
  
      <p>Tokai finds the tools you have signed in and shows only those. It is read-only and local:
            nothing is uploaded, and it sends no usage data.</p>
  ProjectLicense: MIT
  Categories:
  - Development
  Keywords:
    C:
    - Claude Code
    - Codex
    - Cursor
    - tokens
    - usage
    - limits
  Url:
    homepage: https://rsaz.github.io/tokai/
    bugtracker: https://github.com/rsaz/tokai/issues
    help: https://rsaz.github.io/tokai/docs/
  Launchable:
    desktop-id:
    - Tokai.desktop
  Provides:
    binaries:
    - tokai
  Screenshots:
  - default: true
    caption:
      C: 'The quick panel: every limit, when it resets, and the tool to use now'
    thumbnails: []
    source-image:
      url: https://rsaz.github.io/tokai/img/panel.png
      lang: C
  - caption:
      C: 'Analytics: tokens by day, model and tool'
    thumbnails: []
    source-image:
      url: https://rsaz.github.io/tokai/img/analytics.png
      lang: C
  - caption:
      C: 'Live: the burn rate against the sustainable pace, and the active sessions'
    thumbnails: []
    source-image:
      url: https://rsaz.github.io/tokai/img/live.png
      lang: C
  - caption:
      C: 'Checkup: settings that waste tokens, and the habits that cost the most'
    thumbnails: []
    source-image:
      url: https://rsaz.github.io/tokai/img/checkup.png
      lang: C
  ContentRating:
    oars-1.1: {}
---
