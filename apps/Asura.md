---
layout: app

permalink: /Asura/
description: "Terminal workspace with an AI agent, browser, and developer tools"
license: "MIT"

icons:
  - Asura/icons/128x128/sh.asura.png
screenshots:
- https://raw.githubusercontent.com/terion-labs/asura/main/assets/linux/screenshots/workspace-agent.png

authors:
  - name: "terion-labs"
    url: "https://github.com/terion-labs"

links:
  - type: GitHub
    url: terion-labs/asura
  - type: Download
    url: https://github.com/terion-labs/asura/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Asura
    GenericName: Terminal workspace
    X-AppImage-Version: 0.1.115
    Comment: Terminal workspace with an AI agent, browser, and developer tools
    Icon: sh.asura
    Exec: Asura
    Terminal: false
    Categories: Development
    Keywords: terminal
    StartupNotify: true
    StartupWMClass: Asura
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
  ID: sh.asura.Asura
  Name:
    C: Asura
  Summary:
    C: Terminal workspace with an AI agent, browser, and developer tools
  Description:
    C: >-
      <p>Asura is a native desktop terminal workspace with an integrated AI
            agent, embedded browser, and developer tools. One window holds your
            terminals, remote servers, Docker containers, Kubernetes clusters,
            databases, Redis instances, files, Git repositories, and system monitors.</p>
      <p>The agent runs in-process inside the desktop app with no remote server
            footprint, connecting over standard SSH. Every mutation it proposes needs
            your approval, pressing any key takes the terminal back immediately, and
            credentials stay in your encrypted vault.</p>
      <ul>
        <li>Native Ghostty-powered terminals (libghostty-vt) over local PTY, SSH, and Docker with Kitty graphics and tmux/screen
      session persistence</li>
        <li>Embedded Chromium browser that routes through SSH tunnels to open remote localhost and private subnet dashboards
      directly</li>
        <li>Approval-gated AI agent with instant manual override, bring-your-own model providers (Anthropic, OpenAI, xAI, DeepSeek,
      OpenRouter, Ollama, and custom endpoints), and MCP support</li>
        <li>Database and Redis tools with a table browser, inline row editor, and SQL editor for PostgreSQL, MySQL, MariaDB,
      SQLite, SQL Server, ClickHouse, DuckDB, Oracle, Firebird, CockroachDB, and Redshift</li>
        <li>Docker and Kubernetes panels for containers, logs, interactive shells, workloads, port forwards, Helm releases,
      and cluster metrics</li>
        <li>File manager for local disks, SFTP, FTP, S3, WebDAV, and SMB alongside live local and remote process and system
      monitors</li>
      </ul>
  ProjectLicense: MIT
  Categories:
  - Development
  - TerminalEmulator
  Url:
    homepage: https://asura.sh
    bugtracker: https://github.com/terion-labs/asura/issues
  Launchable:
    desktop-id:
    - sh.asura.desktop
  Provides:
    binaries:
    - Asura
  Screenshots:
  - default: true
    caption:
      C: SSH terminal, tunnel-routed browser, and approval-gated AI agent in one workspace
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/terion-labs/asura/main/assets/linux/screenshots/workspace-agent.png
      width: 1760
      height: 1100
      lang: C
  - caption:
      C: Multi-pane local, SSH, and Docker terminals with persistent layouts
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/terion-labs/asura/main/assets/linux/screenshots/workspace-terminals.png
      width: 1760
      height: 1100
      lang: C
  - caption:
      C: Kubernetes cluster browser for pods, workloads, logs, Helm releases, and metrics
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/terion-labs/asura/main/assets/linux/screenshots/workspace-kubernetes.png
      width: 1760
      height: 1100
      lang: C
  - caption:
      C: SQL table browser, inline row editor, and schema-aware query runner
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/terion-labs/asura/main/assets/linux/screenshots/workspace-database.png
      width: 1760
      height: 1100
      lang: C
  Releases:
  - version: 0.1.115
    unix-timestamp: 1796169600
  ContentRating:
    oars-1.1: {}
---
