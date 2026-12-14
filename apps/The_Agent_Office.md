---
layout: app

permalink: /The_Agent_Office/
description: "The Agent Office as a desktop app for macOS and Linux."

icons:
  - The_Agent_Office/icons/1024x1024/the-agent-office.png

screenshots:
  - The_Agent_Office/screenshot.png

authors:
  - name: "theagentoffice"
    url: "https://github.com/theagentoffice"

links:
  - type: GitHub
    url: theagentoffice/the-agent-office
  - type: Download
    url: https://github.com/theagentoffice/the-agent-office/releases

desktop:
  Desktop Entry:
    Name: The Agent Office
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: the-agent-office
    StartupWMClass: The Agent Office
    X-AppImage-Version: 0.23.0
    Comment: The Agent Office as a desktop app for macOS and Linux.
    MimeType: x-scheme-handler/agent-office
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
    X-AppImage-Glibc-Required: GLIBC_2.38
---
