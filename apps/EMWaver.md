---
layout: app

permalink: /EMWaver/
description: "Standalone desktop workbench for EMWaver with built-in Web Serial, WebUSB, and Web MIDI hardware access."
license: "MIT"

icons:
  - EMWaver/icons/512x512/emwaver-desktop.png

screenshots:
  - EMWaver/screenshot.png

authors:
  - name: "luispl77"
    url: "https://github.com/luispl77"

links:
  - type: GitHub
    url: luispl77/emwaver
  - type: Download
    url: https://github.com/luispl77/emwaver/releases

desktop:
  Desktop Entry:
    Name: EMWaver
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: emwaver-desktop
    StartupWMClass: EMWaver
    X-AppImage-Version: 0.1.1
    Comment: Standalone desktop workbench for EMWaver with built-in Web Serial, WebUSB,
      and Web MIDI hardware access.
    MimeType: x-scheme-handler/emwaver-desktop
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

electron: {"name":"emwaver-desktop","productName":"EMWaver","version":"0.1.1","description":"Standalone desktop workbench for EMWaver with built-in Web Serial, WebUSB, and Web MIDI hardware access.","main":"main.js","license":"MIT","author":{"name":"EMWaver","email":"support@emwaver.ai"},"homepage":"https://emwaver.ai","repository":{"type":"git","url":"https://github.com/luispl77/emwaver.git"}}
---
