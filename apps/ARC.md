---
layout: app

permalink: /ARC/
description: "Electron shell that runs the Agent Remote Control server as a child process and shows the web app in a window."
license: "MIT"

icons:
  - ARC/icons/1024x1024/arc-desktop.png

screenshots:
  - ARC/screenshot.png

authors:
  - name: "douglasjunior"
    url: "https://github.com/douglasjunior"

links:
  - type: GitHub
    url: douglasjunior/agent-remote-control
  - type: Download
    url: https://github.com/douglasjunior/agent-remote-control/releases

desktop:
  Desktop Entry:
    Name: ARC
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: arc-desktop
    StartupWMClass: ARC
    X-AppImage-Version: 0.25.0
    Comment: Electron shell that runs the Agent Remote Control server as a child process
      and shows the web app in a window.
    Categories: Development
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|douglasjunior|agent-remote-control|latest|ARC-x86_64.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.30
    X-AppImage-Payload-License: MIT

electron: {"name":"arc-desktop","version":"0.25.0","private":true,"description":"Electron shell that runs the Agent Remote Control server as a child process and shows the web app in a window.","author":{"name":"Douglas Nassif","url":"https://github.com/douglasjunior"},"license":"MIT","type":"module","main":"dist/main.js","dependencies":{"@agent-remote-control/protocol":"workspace:*","electron-updater":"^6.8.11","i18next":"^27.2.11","zod":"^4.6.5"},"productName":"ARC","arcRelease":true}
---
