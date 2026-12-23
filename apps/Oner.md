---
layout: app

permalink: /Oner/
description: "Projects and tasks for people and their agents, on your computer or shared through Oner Cloud."
license: "MIT"

icons:
  - Oner/icons/1024x1024/oner.png

screenshots:
  - Oner/screenshot.png

authors:
  - name: "nk-o"
    url: "https://github.com/nk-o"

links:
  - type: GitHub
    url: nk-o/oner
  - type: Download
    url: https://github.com/nk-o/oner/releases

desktop:
  Desktop Entry:
    Name: Oner
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: oner
    StartupWMClass: Oner
    X-AppImage-Version: 0.19.0
    Comment: Projects and tasks for people and their agents, on your computer or shared
      through Oner Cloud.
    MimeType: x-scheme-handler/oner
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
    X-AppImage-Payload-License: MIT
---
