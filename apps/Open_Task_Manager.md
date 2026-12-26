---
layout: app

permalink: /Open_Task_Manager/
description: "See what your computer is actually doing"
license: "MIT"

icons:
  - Open_Task_Manager/icons/128x128/open-task-manager.png
screenshots:
- https://raw.githubusercontent.com/sabaoongfx/Open-Task-Manager/main/docs/screenshot-processes.png

authors:
  - name: "sabaoongfx"
    url: "https://github.com/sabaoongfx"

links:
  - type: GitHub
    url: sabaoongfx/Open-Task-Manager
  - type: Download
    url: https://github.com/sabaoongfx/Open-Task-Manager/releases

desktop:
  Desktop Entry:
    Categories: Utility
    Comment: A fast, open-source process and performance monitor
    Exec: open-task-manager
    StartupWMClass: open-task-manager
    Icon: open-task-manager
    Name: Open Task Manager
    Keywords: task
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
  ID: io.github.sabaoongfx.OpenTaskManager
  Name:
    C: Open Task Manager
  Summary:
    C: See what your computer is actually doing
  Description:
    C: >-
      <p>Open Task Manager is a free, open-source process and performance monitor with the
            Windows 11 Task Manager layout, rebuilt with Tauri and Rust instead of Electron.</p>
      <ul>
        <li>Processes grouped by app, searchable and sortable, with heat-mapped CPU and disk usage</li>
        <li>End any task from a right-click menu</li>
        <li>Live CPU, memory, disk and network graphs with a 60-second history</li>
        <li>App history, startup apps, users, per-process details and systemd services</li>
        <li>A disk usage view in the style of WinDirStat: folder tree, space per file type and a treemap</li>
        <li>A terminal version, otm, with the same eight tabs for SSH sessions and servers</li>
      </ul>
  
      <p>No telemetry and no background service: it only reads your system while it is open.</p>
  ProjectLicense: MIT
  Categories:
  - System
  - Monitor
  Keywords:
    C:
    - task manager
    - process
    - system monitor
    - cpu
    - memory
  Url:
    homepage: https://otm.sabaoon.dev/
    bugtracker: https://github.com/sabaoongfx/Open-Task-Manager/issues
  Launchable:
    desktop-id:
    - open-task-manager.desktop
  Provides:
    binaries:
    - open-task-manager
    - otm
  Screenshots:
  - default: true
    caption:
      C: Processes grouped by app, sorted by CPU
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/sabaoongfx/Open-Task-Manager/main/docs/screenshot-processes.png
      lang: C
  - caption:
      C: Live CPU, memory, disk and network graphs
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/sabaoongfx/Open-Task-Manager/main/docs/screenshot-performance.png
      lang: C
  - caption:
      C: otm, the terminal version
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/sabaoongfx/Open-Task-Manager/main/docs/screenshot-terminal.png
      lang: C
  Releases:
  - version: 0.6.0
    unix-timestamp: 1797120000
    description:
      C: >-
        <p>One search box, a graph for every processor, and much more on Windows.</p>
  
        <ul>
          <li>Search processes by name or PID, and on Windows by publisher</li>
          <li>One CPU history graph per logical processor</li>
          <li>Windows: the Services and Startup apps pages now list real entries (view only)</li>
          <li>Windows: the window appears sooner</li>
          <li>New square app icon</li>
          <li>End task can no longer reach a process that the search is hiding</li>
        </ul>
  - version: 0.5.1
    unix-timestamp: 1795737600
    description:
      C: >-
        <p>Maintenance release. Nothing in the interface changes on purpose.</p>
  
        <ul>
          <li>Updated the system information library to sysinfo 0.40</li>
          <li>Fixed the AUR publishing step in the Linux release workflow</li>
        </ul>
  - version: 0.5.0
    unix-timestamp: 1795651200
    description:
      C: >-
        <p>Linux: see failed services at a glance, and per-core CPU and disk read/write in Performance.</p>
  
        <ul>
          <li>Services lists failed system and user units first, with a scope column and a failed count</li>
          <li>Performance shows a bar for each processor, and splits disk throughput into read and write</li>
          <li>otm shows the same per-core load and service scope</li>
        </ul>
  - version: 0.4.2
    unix-timestamp: 1790467200
    description:
      C: >-
        <p>Clearer process list: full names, CPU like Windows, and many more app icons.</p>
  
        <ul>
          <li>Process CPU is now a share of the whole processor, so the rows add up to the total</li>
          <li>Linux: long process names are no longer cut off at 15 characters</li>
          <li>About 80 more app icons, and the app&apos;s own logo</li>
          <li>Bigger toolbar icons</li>
        </ul>
  - version: 0.4.1
    unix-timestamp: 1790467200
    description:
      C: >-
        <p>A lighter app: about half the CPU while open, and next to none while minimized.</p>
  
        <ul>
          <li>Stops refreshing while the window is minimized or hidden</li>
          <li>Linux: threads are no longer listed as separate processes, which also fixes inflated memory totals</li>
          <li>The publisher is now shown as Sabaoon</li>
        </ul>
  - version: 0.4.0
    unix-timestamp: 1790467200
    description:
      C: >-
        <p>Adds a disk usage view in the style of WinDirStat.</p>
  
        <ul>
          <li>New Disk usage tab: folder tree, space per file type and a treemap of every file</li>
          <li>otm gets the same tab, scanning the folder it was started in</li>
          <li>AppStream metadata in every Linux package</li>
        </ul>
  - version: 0.3.0
    unix-timestamp: 1790208000
    description:
      C: >-
        <p>Adds otm, a terminal version of the app, and Linux packages.</p>
  
        <ul>
          <li>New terminal UI (otm) with the same seven tabs</li>
          <li>Signed apt and pacman repositories; every Linux package installs both apps</li>
          <li>The package is now named open-task-manager</li>
        </ul>
  - version: 0.2.0
    unix-timestamp: 1789430400
  ContentRating:
    oars-1.1: {}
---
