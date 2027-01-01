---
layout: app

permalink: /MDZip_Studio/
description: "MDZip Studio is the reference desktop application for the MDZip ecosystem: an editor and validator for .mdz archives (Markdown plus images and metadata in a single portable file)."
license: "Apache-2.0"

icons:
  - MDZip_Studio/icons/128x128/mdzip-studio.png

screenshots:
  - MDZip_Studio/screenshot.png

authors:
  - name: "mdzip-project"
    url: "https://github.com/mdzip-project"

links:
  - type: GitHub
    url: mdzip-project/mdzip-studio
  - type: Download
    url: https://github.com/mdzip-project/mdzip-studio/releases

desktop:
  Desktop Entry:
    Name: MDZip Studio
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: mdzip-studio
    StartupWMClass: MDZip Studio
    X-AppImage-Version: 1.10.0
    Comment: 'MDZip Studio is the reference desktop application for the MDZip ecosystem:
      an editor and validator for .mdz archives (Markdown plus images and metadata in
      a single portable file).'
    MimeType: application/vnd.mdzip
    Categories: Office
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
    X-AppImage-Payload-License: Apache-2.0

electron: {"name":"mdzip-studio","version":"1.10.0","description":"Reference desktop application for the MDZip ecosystem with CommonMark/GFM Markdown support","author":"MDZip Project","license":"Apache-2.0","main":"electron/main.js","homepage":"https://mdzip.org","desktopName":"mdzip-studio.desktop","dependencies":{"@codemirror/commands":"^6.11.1","@codemirror/lang-markdown":"^6.5.2","@codemirror/language":"^6.12.4","@codemirror/merge":"^6.12.2","@codemirror/search":"^6.7.2","@lezer/highlight":"^1.2.3","electron-updater":"^6.3.9","highlight.js":"^11.12.0","js-yaml":"^4.3.2","lucide":"^1.47.0","marked":"^15.0.12"}}
---
