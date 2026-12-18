---
layout: app

permalink: /stemify-audio-splitter/
description: "Stemify - The Audio Splitter (Desktop App)"
license: "MIT"

icons:
  - stemify-audio-splitter/icons/512x512/stemify-desktop.png

screenshots:
  - stemify-audio-splitter/screenshot.png

authors:
  - name: "huchukato"
    url: "https://github.com/huchukato"

links:
  - type: GitHub
    url: huchukato/stemify-audio-splitter
  - type: Download
    url: https://github.com/huchukato/stemify-audio-splitter/releases

desktop:
  Desktop Entry:
    Name: Stemify
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: stemify-desktop
    StartupWMClass: Stemify
    X-AppImage-Version: 1.5.3
    Comment: Stemify - The Audio Splitter (Desktop App)
    Categories: Audio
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

electron: {"name":"stemify-desktop","version":"1.5.3","description":"Stemify - The Audio Splitter (Desktop App)","author":"huchukato","main":"electron/main.js","homepage":"./","dependencies":{"@vitejs/plugin-react":"^5.1.3","lucide-react":"^1.83.0","react":"^19.2.4","react-dom":"^19.3.1","typescript":"^5.9.3","vite":"^8.0.16"},"allowScripts":{"electron@41.10.7":true,"electron-winstaller@5.4.0":true,"fsevents@2.3.3":true},"overrides":{"tar":"8.0.2","cross-spawn":"8.0.0","minimatch":"11.0.8"}}
---
