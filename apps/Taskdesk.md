---
layout: app

permalink: /Taskdesk/
description: "Background Claude Code agents that work until they are done or need you"
license: "MIT"

icons:
  - Taskdesk/icons/512x512/taskdesk.png

screenshots:
  - Taskdesk/screenshot.png

authors:
  - name: "linedesk"
    url: "https://github.com/linedesk"

links:
  - type: GitHub
    url: linedesk/taskdesk
  - type: Download
    url: https://github.com/linedesk/taskdesk/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Taskdesk
    GenericName: Background agents
    Comment: Background Claude Code agents that work until they are done or need you
    Exec: taskdesk %U
    Icon: taskdesk
    Terminal: false
    Categories: Development
    StartupWMClass: taskdesk
    MimeType: x-scheme-handler/taskdesk
    StartupNotify: true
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
    X-AppImage-Glibc-Required: GLIBC_2.25
    X-AppImage-Payload-License: MIT
---
