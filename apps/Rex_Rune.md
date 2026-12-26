---
layout: app

permalink: /Rex_Rune/
description: "Connect to Rex sessions in a native Linux workspace"
license: "MIT"

icons:
  - Rex_Rune/icons/128x128/dev.shuv.rex-rune.png

screenshots:
  - Rex_Rune/screenshot.png

authors:
  - name: "shuv1337"
    url: "https://github.com/shuv1337"

links:
  - type: GitHub
    url: shuv1337/rex-rune
  - type: Download
    url: https://github.com/shuv1337/rex-rune/releases

desktop:
  Desktop Entry:
    X-AppImage-Version: 0.22.2
    Version: 1.0
    Type: Application
    Name: Rex Rune
    GenericName: Terminal Workspace
    Comment: Connect to Rex sessions in a native Linux workspace
    Exec: rex-rune %u
    Icon: dev.shuv.rex-rune
    Terminal: false
    Categories: System
    MimeType: x-scheme-handler/rex
    Keywords: Rex
    StartupWMClass: dev.shuv.rex-rune
    X-TerminalArgExec: "-e"
    X-TerminalArgAppId: "--app-id="
    X-TerminalArgTitle: "--title="
    X-TerminalArgDir: "--dir="
    X-TerminalArgHold: "--hold"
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
    X-AppImage-Glibc-Required: GLIBC_2.35
    X-AppImage-Payload-License: MIT
---
