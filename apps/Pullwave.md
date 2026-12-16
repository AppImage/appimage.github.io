---
layout: app

permalink: /Pullwave/
description: "Desktop video downloader (yt-dlp), anime library & player (ani-cli), and manga reader (Mihon/Tachiyomi) for Linux and Windows."
license: "MIT"

icons:
  - Pullwave/icons/512x512/pullwave.png

screenshots:
  - Pullwave/screenshot.png

authors:
  - name: "monothread"
    url: "https://github.com/monothread"

links:
  - type: GitHub
    url: monothread/pullwave
  - type: Download
    url: https://github.com/monothread/pullwave/releases

desktop:
  Desktop Entry:
    Name: Pullwave
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: pullwave
    StartupWMClass: pullwave
    X-AppImage-Version: 0.35.2
    Comment: Desktop video downloader (yt-dlp), anime library & player (ani-cli), and
      manga reader (Mihon/Tachiyomi) for Linux and Windows.
    Categories: Network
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

electron: {"name":"pullwave","version":"0.35.2","description":"Desktop video downloader (yt-dlp), anime library & player (ani-cli), and manga reader (Mihon/Tachiyomi) for Linux and Windows.","main":"out/main/index.js","author":{"name":"monothread","email":"realrukasu@proton.me"},"license":"MIT","private":true,"type":"commonjs","engines":{"node":">=26"},"desktopName":"pullwave.desktop","dependencies":{"electron-updater":"^6.8.11","hls.js":"^1.7.4","openpgp":"^6.3.2","react":"^19.3.1","react-dom":"^19.3.1","tar":"^8.1.4","yauzl":"^3.4.0","yazl":"^3.3.1","zustand":"^5.1.0"},"homepage":"https://github.com/monothread/pullwave","repository":{"type":"git","url":"https://github.com/monothread/pullwave.git"},"overrides":{"@electron/get":"^5.1.0","glob":"^14.0.6","minimatch":"^11.0.4","tar":"$tar","app-builder-lib":{"semver":"^7.8.6"},"electron-updater":{"semver":"^7.8.6"}}}
---
