---
layout: app

permalink: /File-Lens-Open-Anything/
license: "MIT"

icons:
  - File-Lens-Open-Anything/icons/1024x1024/filelens.png

screenshots:
  - File-Lens-Open-Anything/screenshot.png

authors:
  - name: "Amishgangsta"
    url: "https://github.com/Amishgangsta"

links:
  - type: GitHub
    url: Amishgangsta/File-Lens-Open-Anything
  - type: Download
    url: https://github.com/Amishgangsta/File-Lens-Open-Anything/releases

desktop:
  Desktop Entry:
    Name: File Lens
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: filelens
    StartupWMClass: File Lens
    X-AppImage-Version: 0.2.1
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
    X-AppImage-Payload-License: MIT

electron: {"name":"filelens","version":"0.2.1","private":true,"type":"module","main":"dist-electron/main.js","dependencies":{"@alexaltea/capstone-js":"^5.0.9","@fontsource/ibm-plex-mono":"^5.3.0","@fontsource/ibm-plex-sans-condensed":"^5.3.0","@fontsource/instrument-serif":"^5.3.0","acorn":"^8.16.0","iced-x86":"^1.22.0","jszip":"^3.10.1","pako":"^1.0.11","react":"^19.2.0","react-dom":"^19.2.0"},"bin":{"filelens":"dist-agent/filelens.mjs"},"license":"MIT","author":"Randy Vickers","repository":{"type":"git","url":"https://github.com/Amishgangsta/File-Lens-Open-Anything.git"}}
---
