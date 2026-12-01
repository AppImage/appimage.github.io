---
layout: app

permalink: /linxira-zeta/
description: "Zeta desktop shell: Electron 45 hosting the Work Studio and Stats UI from the standalone Zeta kernel, with SSH execution targets (no system browser)"

icons:
  - linxira-zeta/icons/512x512/zeta-desktop.png

screenshots:
  - linxira-zeta/screenshot.png

authors:
  - name: "Linxira-OS"
    url: "https://github.com/Linxira-OS"

links:
  - type: GitHub
    url: Linxira-OS/linxira-zeta
  - type: Download
    url: https://github.com/Linxira-OS/linxira-zeta/releases

desktop:
  Desktop Entry:
    Name: Zeta
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: zeta-desktop
    StartupWMClass: Zeta
    X-AppImage-Version: 1.5.14
    Comment: 'Zeta desktop shell: Electron 45 hosting the Work Studio and Stats UI from
      the standalone Zeta kernel, with SSH execution targets (no system browser)'
    MimeType: x-scheme-handler/zeta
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

electron: {"name":"zeta-desktop","version":"1.5.14","private":true,"packageManager":"npm@12.0.1","author":"Zeta Contributors","description":"Zeta desktop shell: Electron 45 hosting the Work Studio and Stats UI from the standalone Zeta kernel, with SSH execution targets (no system browser)","homepage":"https://linxira-os.github.io/zeta/","main":"dist/main.js","allowScripts":{"electron@45.3.0":true,"electron-winstaller@5.4.0":true},"workspaces":[]}
---
