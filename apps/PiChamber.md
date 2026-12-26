---
layout: app

permalink: /PiChamber/
description: "Run Pi Coding Agent sessions from the PiChamber desktop app."
license: "MIT"

icons:
  - PiChamber/icons/128x128/pichamber.png

screenshots:
  - PiChamber/screenshot.png

authors:
  - name: "RyderAsKing"
    url: "https://github.com/RyderAsKing"

links:
  - type: GitHub
    url: RyderAsKing/PiChamber
  - type: Download
    url: https://github.com/RyderAsKing/PiChamber/releases

desktop:
  Desktop Entry:
    Name: PiChamber
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: pichamber
    StartupWMClass: pichamber
    X-AppImage-Version: 1.1.3
    Comment: Run Pi Coding Agent sessions from the PiChamber desktop app.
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
    X-AppImage-Glibc-Required: GLIBC_2.34
    X-AppImage-Payload-License: MIT

electron: {"name":"@pichamber/electron","version":"1.1.3","private":true,"description":"PiChamber desktop application for Pi Coding Agent","author":{"name":"PiChamber","email":"RyderAsKing@users.noreply.github.com"},"homepage":"https://github.com/RyderAsKing/PiChamber","type":"module","main":"./dist-bundle/main.mjs","dependencies":{"@pi-chamber/web":"workspace:*","electron-context-menu":"^4.1.2","electron-log":"^5.4.4","electron-updater":"^6.8.12"},"trustedDependencies":["electron"],"desktopPrerequisites":["Electron runtime dependencies installed via bun install","Bun available for sidecar compilation","macOS: Xcode + build tools for notarized packaging","Windows: NSIS installed for installer creation","Linux: native x64 or arm64 host (no cross-arch packaging); AppImages need FUSE/libfuse2 or APPIMAGE_EXTRACT_AND_RUN=1, while .deb/.rpm/pacman packages are recommended; pacman packages need bsdtar (libarchive-tools) for installed desktop use"]}
---
