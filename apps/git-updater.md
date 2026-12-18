---
layout: app

permalink: /git-updater/
description: "Desktop GUI that installs and updates apps from their own sources: GitHub, GitLab and Codeberg releases, WinGet and Homebrew listings, and vendor download folders (portable & installed). Windows, macOS and Linux. Electron front-end, no localhost server, no shell. Quiet by default; optional start at login and tray."
license: "MIT"

icons:
  - git-updater/icons/1254x1254/git-updater.png

screenshots:
  - git-updater/screenshot.png

authors:
  - name: "TeeJS"
    url: "https://github.com/TeeJS"

links:
  - type: GitHub
    url: TeeJS/git-updater
  - type: Download
    url: https://github.com/TeeJS/git-updater/releases

desktop:
  Desktop Entry:
    Name: git-updater
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: git-updater
    StartupWMClass: git-updater
    X-AppImage-Version: 0.3.1
    Comment: 'Desktop GUI that installs and updates apps from their own sources: GitHub,
      GitLab and Codeberg releases, WinGet and Homebrew listings, and vendor download
      folders (portable & installed). Windows, macOS and Linux. Electron front-end,
      no localhost server, no shell. Quiet by default'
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
    X-AppImage-Glibc-Required: GLIBC_2.25
    X-AppImage-Payload-License: MIT

electron: {"name":"git-updater","version":"0.3.1","description":"Desktop GUI that installs and updates apps from their own sources: GitHub, GitLab and Codeberg releases, WinGet and Homebrew listings, and vendor download folders (portable & installed). Windows, macOS and Linux. Electron front-end, no localhost server, no shell. Quiet by default; optional start at login and tray.","bin":{"git-updater":"bin/watch.js"},"main":"electron/main.js","engines":{"node":">=22"},"license":"MIT","dependencies":{"7z-wasm":"^1.2.0","adm-zip":"^0.6.1","electron-updater":"^6.8.9","js-yaml":"^4.3.2"}}
---
